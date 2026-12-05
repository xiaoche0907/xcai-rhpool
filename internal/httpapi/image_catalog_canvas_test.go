package httpapi

// 画布参数映射审计：不提交任务、不消耗额度，只检查每个模型在
// 指定「比例 + 分辨率」时到底下发了什么尺寸参数。
// 运行：go test ./internal/httpapi -run TestImageCatalogCanvasMapping -v

import (
	"fmt"
	"strings"
	"testing"

	"github.com/trae/runninghub2api/internal/provider/runninghub"
)

type canvasCase struct{ size, res string }

var canvasCases = []canvasCase{
	{"16:9", "1k"},
	{"16:9", "2k"},
	{"9:16", "1k"},
	{"1:1", "2k"},
	{"4:3", "1k"},
}

// canvasFields 返回这次下发里真正决定出图尺寸的字段。
func canvasFields(m runninghub.QCImageModel, params map[string]any) string {
	var parts []string
	for _, k := range []string{"aspectRatio", "ratio", "size", "width", "height", "resolution"} {
		f, ok := m.Field(k)
		if !ok {
			continue
		}
		if v, hit := params[f.Key]; hit {
			parts = append(parts, fmt.Sprintf("%s=%v", f.Key, v))
		}
	}
	if len(parts) == 0 {
		return "(无尺寸字段)"
	}
	return strings.Join(parts, " ")
}

func TestImageCatalogCanvasMapping(t *testing.T) {
	models, ok := loadAuditCatalog(t, "../../logs/qc-image-models-cn.json")
	if !ok {
		t.Skip("缺少 logs/qc-image-models-cn.json 目录快照")
	}
	if len(models) == 0 {
		t.Skip("目录为空")
	}

	var bad []string
	for _, m := range models {
		if needsRefs(m) {
			continue
		}
		for _, c := range canvasCases {
			in := map[string]any{"prompt": "probe", "size": c.size, "resolution": c.res}
			params, _, err := buildQCImageParams(m, "probe", in, false)
			if err != nil {
				t.Logf("%-46s %-5s %-3s  ERROR: %v", m.ID, c.size, c.res, err)
				bad = append(bad, fmt.Sprintf("%s %s/%s: %v", m.ID, c.size, c.res, err))
				continue
			}
			t.Logf("%-46s %-5s %-3s  %s", m.ID, c.size, c.res, canvasFields(m, params))
		}
	}
	if len(bad) > 0 {
		t.Logf("共 %d 组按请求比例/分辨率无法下发，需要按模型能力收敛", len(bad))
	}
}

// OpenAI 通用参数（n / response_format / user）不能让模型请求 400。
func TestImageCatalogIgnoresOpenAIExtras(t *testing.T) {
	models, ok := loadAuditCatalog(t, "../../logs/qc-image-models-cn.json")
	if !ok {
		t.Skip("缺少 logs/qc-image-models-cn.json 目录快照")
	}
	extras := []map[string]any{
		{"n": 1},
		{"n": 2},
		{"response_format": "b64_json"},
		{"user": "ps-plugin"},
	}
	checked := 0
	for _, m := range models {
		if needsRefs(m) {
			continue
		}
		for _, extra := range extras {
			in := map[string]any{"prompt": "probe", "size": "16:9", "resolution": "1k"}
			for k, v := range extra {
				in[k] = v
			}
			if _, _, err := buildQCImageParams(m, "probe", in, false); err != nil {
				t.Fatalf("模型 %s 参数 %v 报错: %v", m.ID, extra, err)
			}
			checked++
		}
	}
	t.Logf("已校验 %d 组通用参数", checked)
}
func TestImageCatalogCanvasWidthHeightScaling(t *testing.T) {
	models, ok := loadAuditCatalog(t, "../../logs/qc-image-models-cn.json")
	if !ok {
		t.Skip("缺少 logs/qc-image-models-cn.json 目录快照")
	}
	checked := 0
	for _, m := range models {
		fw, okW := m.Field("width")
		fh, okH := m.Field("height")
		if !okW || !okH || needsRefs(m) {
			continue
		}
		in := map[string]any{"prompt": "probe", "width": 1024, "height": 576, "resolution": "2k"}
		params, _, err := buildQCImageParams(m, "probe", in, false)
		if err != nil {
			t.Fatalf("模型 %s 报错: %v", m.ID, err)
		}
		w, _ := params[fw.Key].(int)
		h, _ := params[fh.Key].(int)
		if w < 2000 || h < 1000 {
			t.Fatalf("模型 %s 分辨率档位未生效: %vx%v", m.ID, w, h)
		}
		got := float64(w) / float64(h)
		if got < 1.7 || got > 1.85 {
			t.Fatalf("模型 %s 比例失真: %vx%v", m.ID, w, h)
		}
		checked++
	}
	t.Logf("已校验 %d 个 width/height 模型", checked)
}