package runninghub

import (
	"fmt"
	"strings"
)

// QCFieldOption is one allowed value of a LIST field.
type QCFieldOption struct {
	Value string `json:"value"`
	Label string `json:"label,omitempty"`
}

// QCField is one parameter of a quick-creation (QC) model, as published by
// /qc-service/api/qc/v2/models -> categories.IMAGE[].fields[].
type QCField struct {
	Key            string          `json:"key"` // fieldKey == upstream params key
	Type           string          `json:"type"`
	Label          string          `json:"label,omitempty"`
	Required       bool            `json:"required,omitempty"`
	Default        string          `json:"default,omitempty"`
	Options        []QCFieldOption `json:"options,omitempty"`
	MaxUploadCount int             `json:"max_upload_count,omitempty"`
	MaxUploadSize  int             `json:"max_upload_size,omitempty"`
	MultipleInputs bool            `json:"multiple_inputs,omitempty"`
}

// IsImage reports whether this field carries reference image(s).
func (f QCField) IsImage() bool { return strings.EqualFold(f.Type, "IMAGE") }

// OptionValues returns the raw allowed values.
func (f QCField) OptionValues() []string {
	out := make([]string, 0, len(f.Options))
	for _, o := range f.Options {
		out = append(out, o.Value)
	}
	return out
}

// QCImageModel is one image model binding from the quick-creation catalog,
// together with the full parameter schema it accepts.
type QCImageModel struct {
	ID            string    `json:"id"` // public model id (stable slug of skuNameEn)
	Name          string    `json:"name"`
	NameEn        string    `json:"name_en,omitempty"`
	Group         string    `json:"group,omitempty"`
	BindingID     string    `json:"binding_id"`
	SkuID         string    `json:"sku_id"`
	SupportsT2I   bool      `json:"supports_t2i"`
	SupportsI2I   bool      `json:"supports_i2i"`
	IsFree        bool      `json:"is_free"`
	FreeRemaining int       `json:"free_remaining"`
	Fields        []QCField `json:"fields"`
}

// Field returns the field whose key matches (case-insensitive).
func (m QCImageModel) Field(key string) (QCField, bool) {
	key = strings.TrimSpace(key)
	for _, f := range m.Fields {
		if strings.EqualFold(f.Key, key) {
			return f, true
		}
	}
	return QCField{}, false
}

// ImageFields returns all IMAGE fields of the model.
func (m QCImageModel) ImageFields() []QCField {
	out := make([]QCField, 0, 2)
	for _, f := range m.Fields {
		if f.IsImage() {
			out = append(out, f)
		}
	}
	return out
}

// ParameterKeys returns the accepted upstream param keys.
func (m QCImageModel) ParameterKeys() []string {
	out := make([]string, 0, len(m.Fields))
	for _, f := range m.Fields {
		out = append(out, f.Key)
	}
	return out
}

// ParseQCImageCatalog flattens categories.IMAGE (groups may nest) into models.
func ParseQCImageCatalog(raw map[string]any) []QCImageModel {
	cats, _ := nested(raw, "data", "categories").(map[string]any)
	if cats == nil {
		cats, _ = raw["categories"].(map[string]any)
	}
	nodes, _ := cats["IMAGE"].([]any)
	out := make([]QCImageModel, 0, len(nodes))
	seen := map[string]int{}
	walkQCImageNodes(nodes, "", seen, &out)
	return out
}

func walkQCImageNodes(nodes []any, group string, seen map[string]int, out *[]QCImageModel) {
	for _, it := range nodes {
		n, _ := it.(map[string]any)
		if n == nil {
			continue
		}
		if strings.EqualFold(asString(n["type"]), "group") {
			g := firstNonEmpty(asString(n["groupName"]), asString(n["groupKey"]), group)
			children, _ := n["children"].([]any)
			walkQCImageNodes(children, g, seen, out)
			continue
		}
		bindingID := strings.TrimSpace(asString(n["bindingId"]))
		if bindingID == "" {
			children, _ := n["children"].([]any)
			if len(children) > 0 {
				walkQCImageNodes(children, group, seen, out)
			}
			continue
		}
		nameEn := firstNonEmpty(asString(n["skuNameEn"]), asString(n["name"]))
		id := uniqueModelSlug(nameEn, seen)
		pricing, _ := n["pricing"].(map[string]any)
		*out = append(*out, QCImageModel{
			ID:            id,
			Name:          firstNonEmpty(asString(n["skuNameCn"]), asString(n["name"]), nameEn),
			NameEn:        nameEn,
			Group:         group,
			BindingID:     bindingID,
			SkuID:         strings.TrimSpace(asString(n["skuId"])),
			SupportsT2I:   asBool(n["supportsT2i"]),
			SupportsI2I:   asBool(n["supportsI2i"]),
			IsFree:        asBool(pricing["isFree"]),
			FreeRemaining: asInt(pricing["freeRemaining"]),
			Fields:        parseQCFields(n["fields"]),
		})
	}
}

func parseQCFields(raw any) []QCField {
	arr, _ := raw.([]any)
	out := make([]QCField, 0, len(arr))
	for _, it := range arr {
		f, _ := it.(map[string]any)
		if f == nil {
			continue
		}
		key := firstNonEmpty(asString(f["mappedApiParamKey"]), asString(f["fieldKey"]))
		if key == "" {
			continue
		}
		field := QCField{
			Key:            key,
			Type:           strings.ToUpper(asString(f["fieldType"])),
			Label:          asString(f["label"]),
			Required:       asBool(f["required"]),
			Default:        firstNonEmpty(asString(f["defaultValue"]), asString(f["defaultValueEn"])),
			MaxUploadCount: asInt(f["maxUploadCount"]),
			MaxUploadSize:  asInt(f["maxUploadSize"]),
			MultipleInputs: asBool(f["multipleInputs"]),
		}
		if opts, ok := f["options"].([]any); ok {
			for _, o := range opts {
				om, _ := o.(map[string]any)
				if om == nil {
					continue
				}
				v := asString(om["value"])
				if v == "" {
					continue
				}
				field.Options = append(field.Options, QCFieldOption{Value: v, Label: asString(om["label"])})
			}
		}
		out = append(out, field)
	}
	return out
}

// uniqueModelSlug turns an upstream model path into a stable public id.
// "seedream-v5.5/text-to-image" -> "seedream-v5.5-text-to-image".
func uniqueModelSlug(nameEn string, seen map[string]int) string {
	base := slugifyModelID(nameEn)
	if base == "" {
		base = "image-model"
	}
	n := seen[base]
	seen[base] = n + 1
	if n == 0 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, n+1)
}

func slugifyModelID(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '.':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-.")
}

// FindQCImageModel resolves a caller-supplied id to a catalog model.
// Accepted: public slug, skuNameEn, skuNameCn, bindingId, skuId.
func FindQCImageModel(models []QCImageModel, ref string) (QCImageModel, bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return QCImageModel{}, false
	}
	want := strings.ToLower(ref)
	for _, m := range models {
		if strings.EqualFold(m.ID, ref) || strings.EqualFold(m.NameEn, ref) || strings.EqualFold(m.Name, ref) {
			return m, true
		}
	}
	for _, m := range models {
		if strings.EqualFold(m.ID, want) {
			return m, true
		}
	}
	for _, m := range models {
		if m.BindingID == ref || m.SkuID == ref {
			return m, true
		}
	}
	// Last resort: slug of the upstream path ("seedream-v5.5/image-to-image").
	refSlug := slugifyModelID(ref)
	for _, m := range models {
		if m.ID == refSlug {
			return m, true
		}
	}
	return QCImageModel{}, false
}

// QCImageGroup is one row of the quick-creation picker: either a group node
// holding a family's variants (e.g. 全能图片G-2.5-高质量-官方版 → 文生图/图生图),
// or a standalone model like 可灵 4.0 图片.
type QCImageGroup struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	GroupKey string         `json:"group_key,omitempty"`
	Models   []QCImageModel `json:"models"`
}

// T2I / I2I pick the variants by capability.
func (g QCImageGroup) T2I() (QCImageModel, bool) {
	for _, m := range g.Models {
		if m.SupportsT2I {
			return m, true
		}
	}
	return QCImageModel{}, false
}

func (g QCImageGroup) I2I() (QCImageModel, bool) {
	for _, m := range g.Models {
		if m.SupportsI2I {
			return m, true
		}
	}
	return QCImageModel{}, false
}

// Pick chooses the variant to submit: reference images → i2i, else t2i.
func (g QCImageGroup) Pick(hasRefs bool) (QCImageModel, bool) {
	if hasRefs {
		if m, ok := g.I2I(); ok {
			return m, true
		}
		if len(g.Models) == 1 {
			return g.Models[0], true
		}
		return QCImageModel{}, false
	}
	if m, ok := g.T2I(); ok {
		return m, true
	}
	if len(g.Models) == 1 {
		return g.Models[0], true
	}
	return QCImageModel{}, false
}

// ParseQCImageGroups keeps the upstream grouping (same rows as 快捷创作 UI),
// instead of flattening every variant into its own model.
func ParseQCImageGroups(raw map[string]any) []QCImageGroup {
	cats, _ := nested(raw, "data", "categories").(map[string]any)
	if cats == nil {
		cats, _ = raw["categories"].(map[string]any)
	}
	nodes, _ := cats["IMAGE"].([]any)
	out := make([]QCImageGroup, 0, len(nodes))
	seen := map[string]int{}
	for _, it := range nodes {
		n, _ := it.(map[string]any)
		if n == nil {
			continue
		}
		var models []QCImageModel
		var name, key string
		if strings.EqualFold(asString(n["type"]), "group") {
			name = firstNonEmpty(asString(n["groupName"]), asString(n["name"]), asString(n["groupKey"]))
			key = asString(n["groupKey"])
			children, _ := n["children"].([]any)
			walkQCImageNodes(children, name, map[string]int{}, &models)
		} else {
			if strings.TrimSpace(asString(n["bindingId"])) == "" {
				continue
			}
			name = firstNonEmpty(asString(n["name"]), asString(n["skuNameCn"]))
			key = asString(n["modelEntryKey"])
			walkQCImageNodes([]any{it}, "", map[string]int{}, &models)
		}
		if len(models) == 0 {
			continue
		}
		id := uniqueModelSlug(groupSlugName(name, models), seen)
		out = append(out, QCImageGroup{ID: id, Name: name, GroupKey: key, Models: models})
	}
	return out
}

// groupSlugName derives a readable id from the variants' upstream names:
// seedream-v5.5/{text,image}-to-image → "seedream-v5.5";
// gpt-image-2.5/sunburst/text-to-image-official-stable-token →
// "gpt-image-2.5-sunburst-official-stable".
func groupSlugName(fallback string, models []QCImageModel) string {
	if len(models) == 0 {
		return fallback
	}
	parts := strings.Split(models[0].NameEn, "/")
	if len(parts) >= 2 {
		last := parts[len(parts)-1]
		lower := strings.ToLower(last)
		for _, prefix := range []string{"text-to-image", "image-to-image"} {
			if strings.HasPrefix(lower, prefix) {
				last = strings.TrimPrefix(last[len(prefix):], "-")
				break
			}
		}
		last = strings.TrimSuffix(last, "-token")
		parts = parts[:len(parts)-1]
		if last != "" {
			parts = append(parts, last)
		}
		if joined := strings.Join(parts, "-"); strings.TrimSpace(joined) != "" {
			return joined
		}
	}
	if len(models) == 1 {
		return models[0].ID
	}
	return fallback
}

// FetchQCImageModels pulls the live IMAGE catalog (public endpoint, no login).
func (c *Client) FetchQCImageModels() ([]QCImageModel, error) {
	models, _, err := c.FetchQCImageCatalog()
	return models, err
}

// FetchQCImageCatalog returns both the flat variant list (used for submission)
// and the grouped rows (used for model listing).
func (c *Client) FetchQCImageCatalog() ([]QCImageModel, []QCImageGroup, error) {
	raw, err := c.QCModels("IMAGE")
	if err != nil {
		return nil, nil, err
	}
	models := ParseQCImageCatalog(raw)
	if len(models) == 0 {
		return nil, nil, fmt.Errorf("qc image catalog empty")
	}
	return models, ParseQCImageGroups(raw), nil
}
