package httpapi

import (
	"fmt"
	"strings"
	"testing"

	"github.com/trae/runninghub2api/internal/provider/runninghub"
)

func testImageModel() runninghub.QCImageModel {
	return runninghub.QCImageModel{
		ID:          "seedream-v5.5-text-to-image",
		Name:        "Seedream 5.5-文生图",
		BindingID:   "b1",
		SkuID:       "s1",
		SupportsT2I: true,
		Fields: []runninghub.QCField{
			{Key: "prompt", Type: "STRING", Required: true},
			{Key: "aspectRatio", Type: "LIST", Required: true, Default: "1:1", Options: []runninghub.QCFieldOption{
				{Value: "1:1"}, {Value: "2:3"}, {Value: "16:9"}, {Value: "9:16"},
			}},
			{Key: "resolution", Type: "LIST", Required: true, Default: "1k", Options: []runninghub.QCFieldOption{
				{Value: "1k"}, {Value: "2k"}, {Value: "4k"},
			}},
			{Key: "outputFormat", Type: "LIST", Default: "png", Options: []runninghub.QCFieldOption{
				{Value: "png"}, {Value: "jpeg"},
			}},
			{Key: "watermark", Type: "LIST", Default: "false", Options: []runninghub.QCFieldOption{
				{Value: "false"}, {Value: "true"},
			}},
			{Key: "width", Type: "INT", Default: "2048"},
			{Key: "safetyIdentifier", Type: "STRING"},
		},
	}
}

func testImageToImageModel() runninghub.QCImageModel {
	m := testImageModel()
	m.ID = "seedream-v5.5-image-to-image"
	m.SupportsT2I = false
	m.SupportsI2I = true
	m.Fields = append([]runninghub.QCField{
		{Key: "imageUrls", Type: "IMAGE", MaxUploadCount: 9},
	}, m.Fields...)
	return m
}

func TestBuildQCImageParamsDefaults(t *testing.T) {
	params, keys, err := buildQCImageParams(testImageModel(), "一只猫", map[string]any{}, false)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if params["prompt"] != "一只猫" {
		t.Fatalf("prompt missing: %+v", params)
	}
	for k, want := range map[string]any{"aspectRatio": "1:1", "resolution": "1k", "outputFormat": "png", "watermark": "false", "width": 2048} {
		if params[k] != want {
			t.Fatalf("%s=%v want %v (all=%+v)", k, params[k], want, params)
		}
	}
	if len(keys) != 0 {
		t.Fatalf("text-to-image should have no image keys: %v", keys)
	}
}

func TestBuildQCImageParamsAliasesAndCoercion(t *testing.T) {
	params, _, err := buildQCImageParams(testImageModel(), "猫", map[string]any{
		"aspect_ratio":  "9:16",
		"resolution":    "2K",
		"output_format": "JPEG",
		"watermark":     "true",
		"width":         "1536",
		"end_user_id":   "user-1",
	}, false)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if params["aspectRatio"] != "9:16" || params["resolution"] != "2k" || params["outputFormat"] != "jpeg" ||
		params["watermark"] != "true" || params["width"] != 1536 || params["safetyIdentifier"] != "user-1" {
		t.Fatalf("bad params: %+v", params)
	}
}

func TestBuildQCImageParamsSizeToRatio(t *testing.T) {
	params, _, err := buildQCImageParams(testImageModel(), "猫", map[string]any{"size": "1024x1536"}, false)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if params["aspectRatio"] != "2:3" {
		t.Fatalf("size should map to 2:3, got %+v", params["aspectRatio"])
	}
}

func TestBuildQCImageParamsRejectsUnknownAndInvalid(t *testing.T) {
	if _, _, err := buildQCImageParams(testImageModel(), "猫", map[string]any{"style": "anime"}, false); err == nil ||
		!strings.Contains(err.Error(), "不支持参数") {
		t.Fatalf("want unknown-param error, got %v", err)
	}
	_, _, err := buildQCImageParams(testImageModel(), "猫", map[string]any{"aspect_ratio": "5:7"}, false)
	if err == nil || !strings.Contains(err.Error(), "可选") {
		t.Fatalf("want invalid-option error, got %v", err)
	}
	if _, _, err := buildQCImageParams(testImageModel(), "猫", map[string]any{"resolution": "8k"}, false); err == nil {
		t.Fatal("want invalid resolution error")
	}
}

func TestBuildQCImageParamsRequiresPrompt(t *testing.T) {
	m := testImageModel()
	m.Fields[0].Default = ""
	if _, _, err := buildQCImageParams(m, "", map[string]any{}, false); err == nil {
		t.Fatal("want missing prompt error")
	}
	// Upstream ships a demo prompt as defaultValue; it must never be used.
	m.Fields[0].Default = "官方示例提示词"
	if _, _, err := buildQCImageParams(m, "", map[string]any{}, false); err == nil ||
		!strings.Contains(err.Error(), "prompt") {
		t.Fatalf("demo prompt must not satisfy required prompt, got %v", err)
	}
}

func TestBuildQCImageParamsImageOnlyModelNeedsRefs(t *testing.T) {
	m := testImageToImageModel()
	if _, _, err := buildQCImageParams(m, "换风格", map[string]any{}, false); err == nil ||
		!strings.Contains(err.Error(), "需要参考图") {
		t.Fatalf("image-to-image without refs should fail, got %v", err)
	}
}

func TestBuildQCImageParamsRefs(t *testing.T) {
	params, keys, err := buildQCImageParams(testImageToImageModel(), "改成水彩", map[string]any{}, true)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(keys) != 1 || keys[0] != "imageUrls" {
		t.Fatalf("keys=%v", keys)
	}
	if params["prompt"] != "改成水彩" {
		t.Fatalf("params=%+v", params)
	}
	if _, _, err := buildQCImageParams(testImageModel(), "猫", map[string]any{}, true); err == nil ||
		!strings.Contains(err.Error(), "不接受参考图") {
		t.Fatalf("text-to-image + refs should fail, got %v", err)
	}
}

func TestBuildQCImageParamsRatioOnWidthHeightModel(t *testing.T) {
	m := runninghub.QCImageModel{
		ID:          "seedream-v5-pro-text-to-image",
		BindingID:   "b",
		SkuID:       "s",
		SupportsT2I: true,
		Fields: []runninghub.QCField{
			{Key: "prompt", Type: "STRING", Required: true},
			{Key: "width", Type: "STRING", Default: "1024"},
			{Key: "height", Type: "STRING", Default: "1024"},
			{Key: "resolution", Type: "LIST", Default: "2k", Options: []runninghub.QCFieldOption{{Value: "1k"}, {Value: "2k"}}},
		},
	}
	params, _, err := buildQCImageParams(m, "猫", map[string]any{"aspect_ratio": "9:16"}, false)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	w, h := fmt.Sprint(params["width"]), fmt.Sprint(params["height"])
	if w != "768" || h != "1368" {
		t.Fatalf("9:16 should keep ~1MP area and map to 768x1368, got %sx%s", w, h)
	}
	params, _, err = buildQCImageParams(m, "猫", map[string]any{"size": "1536x1024"}, false)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if fmt.Sprint(params["width"]) != "1536" || fmt.Sprint(params["height"]) != "1024" {
		t.Fatalf("explicit size lost: %+v", params)
	}
}

func TestRatioFromSize(t *testing.T) {
	cases := map[string]string{
		"1024x1024": "1:1",
		"1024x1536": "2:3",
		"1536x1024": "3:2",
		"2048x1152": "16:9",
	}
	for in, want := range cases {
		got, ok := ratioFromSize(in)
		if !ok || got != want {
			t.Fatalf("ratioFromSize(%q)=%q,%v want %q", in, got, ok, want)
		}
	}
	if _, ok := ratioFromSize("9:16"); ok {
		t.Fatal("ratio input is not a pixel size")
	}
}
