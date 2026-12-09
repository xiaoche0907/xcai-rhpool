package httpapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/trae/runninghub2api/internal/provider/runninghub"
	"github.com/trae/runninghub2api/internal/store"
)

// 应用模板当作图片模型用：模板里有 IMAGE 输入节点的，都可以用 model=<模板ID> 直接调
// /v1/images/generations 或 /v1/images/edits（PS 插件走这个），图片进 IMAGE 节点，
// 其余节点保留模板默认值，也能按 fieldName / nodeId 覆盖。

// templateSlug 生成给客户端用的模型 ID，只保留 [a-z0-9-]。
// 起因：PS 插件的模型下拉会把 id 里带下划线的条目过滤掉（内置 27 个模型 id 全是连字符），
// tpl_xxxx 这种形式因此一直不显示。
func templateSlug(t store.WebappTemplate) string {
	name := strings.TrimSpace(t.Name)
	if cut := strings.IndexAny(name, "：，,|"); cut > 0 {
		name = strings.TrimSpace(name[:cut])
	}
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		slug = "webapp-" + strings.ToLower(t.WebappID)
	}
	return slug
}

func (s *Server) findImageTemplate(ref string) (store.WebappTemplate, bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return store.WebappTemplate{}, false
	}
	list, err := s.store.ListWebappTemplates()
	if err != nil {
		return store.WebappTemplate{}, false
	}
	for _, t := range list {
		if !strings.EqualFold(t.ID, ref) &&
			!strings.EqualFold(t.WebappID, ref) &&
			!strings.EqualFold(templateSlug(t), ref) &&
			!("tpl_"+strings.ToLower(t.WebappID) == strings.ToLower(ref)) {
			continue
		}
		if templateHasImageInput(t) {
			return t, true
		}
	}
	return store.WebappTemplate{}, false
}

// templateImageNodes 解析模板节点；IMAGE 节点标记为待上传。
func templateImageNodes(t store.WebappTemplate, params map[string]any) ([]runninghub.NodeInput, bool, error) {
	var nodes []runninghub.NodeInput
	if len(t.NodeInfoList) > 0 {
		if err := json.Unmarshal(t.NodeInfoList, &nodes); err != nil {
			return nil, false, fmt.Errorf("模板节点信息损坏: %v", err)
		}
	}
	hasImage := false
	for i := range nodes {
		if strings.EqualFold(strings.TrimSpace(nodes[i].FieldType), "IMAGE") {
			nodes[i].FieldValue = "__upload__"
			hasImage = true
			continue
		}
		// 参数覆盖：字段名或节点 ID 都认（例如 strength_model / 40 / select）
		if v, ok := params[nodes[i].FieldName]; ok {
			nodes[i].FieldValue = v
		} else if v, ok := params[nodes[i].NodeID]; ok {
			nodes[i].FieldValue = v
		}
	}
	return nodes, hasImage, nil
}

func templateHasImageInput(t store.WebappTemplate) bool {
	nodes, hasImage, err := templateImageNodes(t, nil)
	_ = nodes
	return err == nil && hasImage
}

func (s *Server) handleTemplateImageGenerations(w http.ResponseWriter, r *http.Request, req *imageGenRequest, tpl store.WebappTemplate) {
	nodes, hasImage, err := templateImageNodes(tpl, req.Params)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]any{"message": err.Error(), "type": "invalid_request_error"},
		})
		return
	}
	if !hasImage {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]any{"message": "这个应用模板没有 IMAGE 输入节点，不能当图片模型用", "type": "invalid_request_error"},
		})
		return
	}

	body := map[string]any{
		"webapp_id":      tpl.WebappID,
		"template_id":    tpl.ID,
		"node_info_list": nodes,
	}
	if p := strings.TrimSpace(req.Prompt); p != "" {
		body["prompt"] = p
	}
	if p := strings.TrimSpace(tpl.AccessPassword); p != "" {
		body["access_password"] = p
	}
	switch {
	case len(req.Files) > 0:
		body["image_base64"] = base64.StdEncoding.EncodeToString(req.Files[0].data)
	case len(req.URLs) > 0:
		body["image_urls"] = req.URLs[:1]
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]any{
				"message": "这个模型需要一张输入图：用 multipart 传 image，或传 image_base64 / image_url",
				"type":    "invalid_request_error",
			},
		})
		return
	}

	payload, err := json.Marshal(body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	req2 := r.Clone(r.Context())
	q := r.URL.Query()
	q.Del("sync")
	q.Del("async")
	req2.URL.RawQuery = q.Encode()
	req2.Body = io.NopCloser(bytes.NewReader(payload))
	req2.ContentLength = int64(len(payload))
	req2.Header = r.Header.Clone()
	req2.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	s.handleVideos(rec, req2)
	status, out, _ := decodeRecorder(rec)
	id := strings.TrimSpace(fmt.Sprint(out["id"]))
	if id == "" || id == "<nil>" || status >= 400 {
		writeJSON(w, status, out)
		return
	}
	s.writeImageResult(w, r, id, req.Model, req.Sync)
}

// templateImageModelEntries 把可用模板也暴露到 /v1/models，PS 插件的模型下拉才能选到。
func (s *Server) templateImageModelEntries() []openAIModel {
	list, err := s.store.ListWebappTemplates()
	if err != nil {
		return nil
	}
	out := make([]openAIModel, 0, len(list))
	for _, t := range list {
		if !templateHasImageInput(t) {
			continue
		}
		name := strings.TrimSpace(t.Name)
		if cut := strings.IndexAny(name, "：，,|"); cut > 0 {
			name = strings.TrimSpace(name[:cut])
		}
		if name == "" {
			name = t.WebappID
		}
		slug := templateSlug(t)
		out = append(out, openAIModel{
			ID:          slug,
			Object:      "model",
			Created:     1762700000,
			OwnedBy:     "runninghub",
			Kind:        "image",
			DisplayName: name,
			DefaultSync: true,
			MaxRefs:     1,
			// group / schema_url 跟内置图片模型保持同形，插件里按下拉分组展示时才不会被丢。
			Group:       name,
			// 部分客户端（PS 插件）只列出 supports_t2i 的条目，这里跟着置 true；
			// 真正的「必须带图」校验在 handleTemplateImageGenerations 里，缺图会明确报错。
			SupportsT2I: true,
			SupportsI2I: true,
			SchemaURL:   "/v1/models/" + slug,
		})
	}
	return out
}