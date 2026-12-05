package httpapi

// 全量图像模型参数审计：用两个站点的真实目录逐模型跑一遍参数构建，
// 确保每个模型只接受它自己 schema 里的参数，且必填项都能被补齐。
// 源数据：logs/qc-image-models-cn.json / logs/qc-image-models-ai.json
// 运行：go test ./internal/httpapi -run TestImageCatalogAudit -v

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/trae/runninghub2api/internal/provider/runninghub"
)

func loadAuditCatalog(t *testing.T, path string) ([]runninghub.QCImageModel, bool) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("解析 %s 失败: %v", path, err)
	}
	return runninghub.ParseQCImageCatalog(doc), true
}

func needsRefs(m runninghub.QCImageModel) bool {
	if len(m.ImageFields()) > 0 && !m.SupportsT2I {
		return true // 纯图生图模型
	}
	for _, f := range m.ImageFields() {
		if f.Required && strings.TrimSpace(f.Default) == "" {
			return true
		}
	}
	return false
}

// sampleValue 为字段造一个该模型自己的合法取值。
func sampleValue(f runninghub.QCField) any {
	if strings.TrimSpace(f.Default) != "" {
		return f.Default
	}
	switch strings.ToUpper(f.Type) {
	case "LIST":
		if opts := f.OptionValues(); len(opts) > 0 {
			return opts[0]
		}
		return ""
	case "INT":
		return 1
	case "BOOLEAN", "BOOL":
		return true
	case "COMPLEX":
		return map[string]any{}
	default:
		return "sample"
	}
}

func assertKeysBelongToModel(t *testing.T, m runninghub.QCImageModel, params map[string]any) {
	t.Helper()
	for k := range params {
		if _, ok := m.Field(k); !ok {
			t.Fatalf("模型 %s 产出了 schema 之外的参数 %q", m.ID, k)
		}
	}
}

func TestImageCatalogAudit(t *testing.T) {
	files := []string{
		"../../logs/qc-image-models-cn.json",
		"../../logs/qc-image-models-ai.json",
	}
	total, ran := 0, 0
	for _, file := range files {
		models, ok := loadAuditCatalog(t, file)
		if !ok {
			t.Logf("跳过 %s（文件不存在）", file)
			continue
		}
		ran++
		site := strings.TrimSuffix(strings.TrimPrefix(file, "../../logs/qc-image-models-"), ".json")
		t.Logf("=== 站点 %s：%d 个图像模型 ===", site, len(models))
		for _, m := range models {
			total++
			refs := needsRefs(m)

			// 1) 最小调用：只给 prompt（图生图模型给参考图）
			if _, _, err := buildQCImageParams(m, "audit prompt", nil, refs); err != nil {
				t.Errorf("[%s] %s 最小调用失败: %v", site, m.ID, err)
			}

			// 2) 全参数：按该模型自己的字段各取一个合法值
			in := map[string]any{}
			for _, f := range m.Fields {
				if f.IsImage() || strings.EqualFold(f.Key, "prompt") {
					continue
				}
				v := sampleValue(f)
				if v == "" || v == nil {
					continue
				}
				in[f.Key] = v
			}
			params, _, err := buildQCImageParams(m, "audit prompt", in, refs)
			if err != nil {
				t.Errorf("[%s] %s 全参数调用失败: %v", site, m.ID, err)
				continue
			}
			assertKeysBelongToModel(t, m, params)
			for _, f := range m.Fields {
				if !f.Required || f.IsImage() {
					continue
				}
				if v, has := params[f.Key]; !has || strings.TrimSpace(toString(v)) == "" {
					t.Errorf("[%s] %s 必填参数 %q 未被补齐", site, m.ID, f.Key)
				}
			}
		}
	}
	if ran == 0 {
		t.Skip("没有可用的目录快照，跳过审计")
	}
	t.Logf("审计完成：%d 个模型", total)
}

// 通用别名（OpenAI 风格）在每个模型上要么被正确翻译，要么给出明确报错，
// 绝不能把不属于该模型的取值塞进上游。
func TestImageCatalogAuditAliases(t *testing.T) {
	models, ok := loadAuditCatalog(t, "../../logs/qc-image-models-cn.json")
	if !ok {
		t.Skip("目录快照不存在")
	}
	cases := []map[string]any{
		{"size": "9:16"},
		{"aspect_ratio": "1:1"},
		{"size": "1024x1536"},
		{"quality": "high"},
		{"output_format": "png"},
		{"watermark": true},
		{"background": "auto"},
		{"n": 1},
	}
	for _, m := range models {
		refs := needsRefs(m)
		for _, in := range cases {
			params, _, err := buildQCImageParams(m, "audit prompt", in, refs)
			if err != nil {
				// 明确拒绝是允许的，但不能是"schema 之外"以外的含糊错误
				if !strings.Contains(err.Error(), "不支持") && !strings.Contains(err.Error(), "可选") {
					t.Errorf("模型 %s 参数 %v 报错不可读: %v", m.ID, in, err)
				}
				continue
			}
			assertKeysBelongToModel(t, m, params)
			// 比例必须落到模型自己的枚举值上，不能原样透传 "9:16"
			if v, has := params["aspectRatio"]; has {
				if f, ok := m.Field("aspectRatio"); ok {
					found := false
					for _, o := range f.OptionValues() {
						if toString(v) == o {
							found = true
						}
					}
					if !found {
						t.Errorf("模型 %s 的 aspectRatio=%q 不在可选值内", m.ID, toString(v))
					}
				}
			}
			// size 字段若是 STRING（gpt-image-2.x），比例必须换算成像素
			if f, has := m.Field("size"); has && strings.EqualFold(f.Type, "STRING") {
				if v, ok := params["size"]; ok && strings.Contains(toString(v), ":") {
					t.Errorf("模型 %s 的 size 字段收到比例 %q，应为像素或 auto", m.ID, toString(v))
				}
			}
		}
	}
}

func toString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	b, _ := json.Marshal(v)
	return string(b)
}
