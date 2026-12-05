// Command imgdoc 从 RunningHub 快捷创作目录生成逐模型参数协议文档。
//
//	go run ./cmd/imgdoc -base https://www.runninghub.cn -out docs/image-models.md
//
// 拉取失败时可用 -from 指定本地目录快照 JSON。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/trae/runninghub2api/internal/provider/runninghub"
)

func main() {
	base := flag.String("base", "https://www.runninghub.cn", "RunningHub 站点根地址")
	out := flag.String("out", "docs/image-models.md", "输出 Markdown 路径")
	jsonOut := flag.String("json", "docs/image-models.json", "输出 JSON 路径（留空则不写）")
	from := flag.String("from", "", "本地目录快照 JSON（可选，优先于网络）")
	flag.Parse()

	var models []runninghub.QCImageModel
	var groups []runninghub.QCImageGroup
	if *from != "" {
		raw, err := os.ReadFile(*from)
		must(err)
		var doc map[string]any
		must(json.Unmarshal(raw, &doc))
		models = runninghub.ParseQCImageCatalog(doc)
		groups = runninghub.ParseQCImageGroups(doc)
	} else {
		models, groups, _ = runninghub.NewClient(*base).FetchQCImageCatalog()
		if len(models) == 0 {
			fmt.Fprintln(os.Stderr, "目录拉取为空，请检查网络或改用 -from 快照")
			os.Exit(1)
		}
	}

	must(os.MkdirAll(dirOf(*out), 0o755))
	must(os.WriteFile(*out, []byte(renderMarkdown(*base, models, groups)), 0o644))
	if *jsonOut != "" {
		b, err := json.MarshalIndent(models, "", "  ")
		must(err)
		must(os.MkdirAll(dirOf(*jsonOut), 0o755))
		must(os.WriteFile(*jsonOut, b, 0o644))
	}
	fmt.Printf("模型 %d 个 → %s\n", len(models), *out)
}

func dirOf(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i > 0 {
		return p[:i]
	}
	return "."
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func renderMarkdown(base string, models []runninghub.QCImageModel, groups []runninghub.QCImageGroup) string {
	var b strings.Builder
	t2i, i2i, both := 0, 0, 0
	for _, m := range models {
		switch {
		case m.SupportsT2I && m.SupportsI2I:
			both++
		case m.SupportsT2I:
			t2i++
		default:
			i2i++
		}
	}
	fmt.Fprintf(&b, "# 图像模型参数协议\n\n")
	fmt.Fprintf(&b, "> 由 `cmd/imgdoc` 从 `%s` 的快捷创作目录生成，快捷创作下拉 %d 行、展开成 %d 个变体（纯文生图 %d / 纯图生图 %d / 双向 %d）。\n", base, len(groups), len(models), t2i, i2i, both)
	fmt.Fprintf(&b, "> 调用方式见 `docs/API.md` 的「图像模型协议」章节；本表就是每个模型**真实可用的参数**，不在表里的参数会被网关拒绝。\n")
	fmt.Fprintf(&b, "> `GET /v1/models` 返回的是**家族 ID**（下表第一列）；带参考图时网关自动切到图生图变体，也可直接用变体 ID 调用。\n\n")

	fmt.Fprintf(&b, "## 快捷创作分组（`GET /v1/models` 的行）\n\n| 家族 ID | 名称 | 变体 |\n|---|---|---|\n")
	for _, g := range groups {
		var vs []string
		for _, m := range g.Models {
			tag := "文生图"
			if !m.SupportsT2I && m.SupportsI2I {
				tag = "图生图"
			}
			vs = append(vs, fmt.Sprintf("`%s`（%s）", m.ID, tag))
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", g.ID, g.Name, strings.Join(vs, "、"))
	}
	b.WriteString("\n")

	// 按分组归并
	byGroup := map[string][]runninghub.QCImageModel{}
	var order []string
	for _, m := range models {
		g := m.Group
		if g == "" {
			g = "未分组"
		}
		if _, ok := byGroup[g]; !ok {
			order = append(order, g)
		}
		byGroup[g] = append(byGroup[g], m)
	}

	fmt.Fprintf(&b, "## 变体参数索引\n\n| 变体 ID | 名称 | 能力 | 必填参数 |\n|---|---|---|---|\n")
	for _, m := range models {
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", m.ID, m.Name, capability(m), requiredList(m))
	}
	b.WriteString("\n")

	for _, g := range order {
		ms := byGroup[g]
		sort.Slice(ms, func(i, j int) bool { return ms[i].ID < ms[j].ID })
		fmt.Fprintf(&b, "## %s\n\n", g)
		for _, m := range ms {
			fmt.Fprintf(&b, "### `%s`\n\n", m.ID)
			fmt.Fprintf(&b, "- 名称：%s", m.Name)
			if m.NameEn != "" && m.NameEn != m.Name {
				fmt.Fprintf(&b, "（%s）", m.NameEn)
			}
			b.WriteString("\n")
			fmt.Fprintf(&b, "- 能力：%s\n", capability(m))
			fmt.Fprintf(&b, "- 上游：`sku %s` / `binding %s`\n", m.SkuID, m.BindingID)
			fmt.Fprintf(&b, "- 计费：%s\n\n", priceTag(m))
			fmt.Fprintf(&b, "| 参数 | 类型 | 必填 | 默认 | 可选值 |\n|---|---|---|---|---|\n")
			for _, f := range m.Fields {
				opts := "—"
				if vals := f.OptionValues(); len(vals) > 0 {
					if len(vals) > 24 {
						opts = fmt.Sprintf("%s …（%d 项）", strings.Join(vals[:24], " \\| "), len(vals))
					} else {
						opts = strings.Join(vals, " \\| ")
					}
				}
				if f.Type == "IMAGE" {
					opts = fmt.Sprintf("最多 %d 张", f.MaxUploadCount)
					if f.MultipleInputs {
						opts += "，数组"
					}
				}
				def := f.Default
				if strings.TrimSpace(def) == "" {
					def = "—"
				}
				req := ""
				if f.Required {
					req = "✔"
				}
				fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %s |\n", f.Key, f.Type, req, def, opts)
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

func capability(m runninghub.QCImageModel) string {
	switch {
	case m.SupportsT2I && m.SupportsI2I:
		return "文生图 + 图生图"
	case m.SupportsT2I:
		return "文生图"
	default:
		return "图生图"
	}
}

func priceTag(m runninghub.QCImageModel) string {
	if m.IsFree {
		return fmt.Sprintf("免费，余量 %d", m.FreeRemaining)
	}
	return "积分（需 `allow_paid=true`）"
}

func requiredList(m runninghub.QCImageModel) string {
	var out []string
	for _, f := range m.Fields {
		if f.Required && !f.IsImage() {
			out = append(out, "`"+f.Key+"`")
		}
	}
	for _, f := range m.ImageFields() {
		if f.Required {
			out = append(out, "`"+f.Key+"`")
		}
	}
	if len(out) == 0 {
		return "—"
	}
	return strings.Join(out, "、")
}
