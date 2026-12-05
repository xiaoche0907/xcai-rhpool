package runninghub

import (
	"encoding/json"
	"testing"
)

const imageCatalogFixture = `{
  "code": 0,
  "data": {
    "categories": {
      "IMAGE": [
        {
          "type": "group",
          "groupName": "Seedream 5.5",
          "children": [
            {
              "type": "model", "bindingId": "b1", "skuId": "s1",
              "name": "Seedream 5.5", "skuNameCn": "Seedream 5.5-文生图", "skuNameEn": "seedream-v5.5/text-to-image",
              "supportsT2i": true, "supportsI2i": false,
              "pricing": {"isFree": false, "freeRemaining": 0},
              "fields": [
                {"fieldKey": "prompt", "mappedApiParamKey": "prompt", "fieldType": "STRING", "required": true, "defaultValue": ""},
                {"fieldKey": "aspectRatio", "fieldType": "LIST", "required": true, "defaultValue": "1:1",
                 "options": [{"value": "1:1", "label": "1:1"}, {"value": "16:9", "label": "16:9"}, {"value": "2:3", "label": "2:3"}]},
                {"fieldKey": "resolution", "fieldType": "LIST", "required": true, "defaultValue": "1k",
                 "options": [{"value": "1k"}, {"value": "2k"}]}
              ]
            },
            {
              "type": "model", "bindingId": "b2", "skuId": "s2",
              "name": "Seedream 5.5", "skuNameCn": "Seedream 5.5-图生图", "skuNameEn": "seedream-v5.5/image-to-image",
              "supportsT2i": false, "supportsI2i": true,
              "pricing": {"isFree": false, "freeRemaining": 0},
              "fields": [
                {"fieldKey": "imageUrls", "fieldType": "IMAGE", "maxUploadCount": 9},
                {"fieldKey": "prompt", "fieldType": "STRING", "required": true}
              ]
            }
          ]
        },
        {
          "type": "model", "bindingId": "b3", "skuId": "s3",
          "name": "可灵 4.0 图片", "skuNameEn": "kling-v4/image",
          "supportsT2i": true, "supportsI2i": true,
          "fields": [{"fieldKey": "prompt", "fieldType": "STRING", "required": true}]
        }
      ]
    }
  }
}`

func parseFixture(t *testing.T) []QCImageModel {
	t.Helper()
	var raw map[string]any
	if err := json.Unmarshal([]byte(imageCatalogFixture), &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return ParseQCImageCatalog(raw)
}

func TestParseQCImageCatalog(t *testing.T) {
	models := parseFixture(t)
	if len(models) != 3 {
		t.Fatalf("want 3 models, got %d: %+v", len(models), models)
	}
	byID := map[string]QCImageModel{}
	for _, m := range models {
		byID[m.ID] = m
	}
	t2i, ok := byID["seedream-v5.5-text-to-image"]
	if !ok {
		t.Fatalf("missing slug, ids=%v", keysOf(byID))
	}
	if t2i.Group != "Seedream 5.5" || t2i.BindingID != "b1" || t2i.SkuID != "s1" || !t2i.SupportsT2I {
		t.Fatalf("bad t2i model: %+v", t2i)
	}
	if len(t2i.Fields) != 3 || t2i.Fields[1].Key != "aspectRatio" || len(t2i.Fields[1].Options) != 3 {
		t.Fatalf("bad fields: %+v", t2i.Fields)
	}
	i2i := byID["seedream-v5.5-image-to-image"]
	if len(i2i.ImageFields()) != 1 || i2i.ImageFields()[0].MaxUploadCount != 9 {
		t.Fatalf("bad image fields: %+v", i2i.ImageFields())
	}
	if _, ok := byID["kling-v4-image"]; !ok {
		t.Fatalf("missing kling slug: %v", keysOf(byID))
	}
}

func TestFindQCImageModel(t *testing.T) {
	models := parseFixture(t)
	cases := []string{
		"seedream-v5.5/text-to-image", // upstream skuNameEn
		"SEEDREAM-V5.5/TEXT-TO-IMAGE",
		"b1",                          // binding
		"s2",                          // sku
		"Seedream 5.5-文生图",            // Chinese name
		"seedream_v5.5_text_to_image", // slug-ish
	}
	for _, c := range cases {
		if _, ok := FindQCImageModel(models, c); !ok {
			t.Fatalf("not resolved: %q", c)
		}
	}
	if _, ok := FindQCImageModel(models, "nope"); ok {
		t.Fatal("unexpected hit")
	}
}

func TestSlugifyModelID(t *testing.T) {
	cases := map[string]string{
		"seedream-v5.5/text-to-image":          "seedream-v5.5-text-to-image",
		"xai/grok-imagine-image/edit/stable":   "xai-grok-imagine-image-edit-stable",
		"gpt-image-2/text-to-image/stable":     "gpt-image-2-text-to-image-stable",
		"nano-banana-2/image-to-image/economy": "nano-banana-2-image-to-image-economy",
	}
	for in, want := range cases {
		if got := slugifyModelID(in); got != want {
			t.Fatalf("slugify(%q)=%q want %q", in, got, want)
		}
	}
}

func TestInjectQCNamedImageParams(t *testing.T) {
	params := map[string]any{}
	injectQCNamedImageParams(params, []string{"imageUrls"}, []string{"u1", "u2"})
	if got, ok := params["imageUrls"].([]string); !ok || len(got) != 2 {
		t.Fatalf("plural key should get all urls: %+v", params)
	}
	params = map[string]any{}
	injectQCNamedImageParams(params, []string{"image"}, []string{"u1", "u2"})
	if params["image"] != "u1" {
		t.Fatalf("single key should get first url: %+v", params)
	}
	params = map[string]any{"imageUrls": []string{"keep"}}
	injectQCNamedImageParams(params, []string{"imageUrls"}, []string{"u1"})
	if got := params["imageUrls"].([]string); len(got) != 1 || got[0] != "keep" {
		t.Fatalf("existing param must not be overwritten: %+v", params)
	}
}

func keysOf(m map[string]QCImageModel) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
