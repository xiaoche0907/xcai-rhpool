package httpapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/trae/runninghub2api/internal/provider/runninghub"
)

// imageCatalogTTL is how long the quick-creation IMAGE catalog is reused.
const imageCatalogTTL = 10 * time.Minute

// imageCatalogCache holds the live quick-creation (QC) image model catalog.
// /qc-service/api/qc/v2/models is a public endpoint, so no account is needed.
type imageCatalogCache struct {
	mu      sync.Mutex
	models  []runninghub.QCImageModel
	groups  []runninghub.QCImageGroup
	expires time.Time
	err     string
}

// imageCatalog returns the flat variant list plus the grouped rows that mirror
// the 快捷创作 picker.
func (s *Server) loadImageCatalog() ([]runninghub.QCImageModel, []runninghub.QCImageGroup) {
	c := &s.imageCatalog
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.models) > 0 && time.Now().Before(c.expires) {
		return c.models, c.groups
	}
	client := runninghub.NewClient(s.cfg.BaseURL)
	models, groups, err := client.FetchQCImageCatalog()
	if err != nil {
		c.err = err.Error()
		if len(c.models) > 0 {
			c.expires = time.Now().Add(2 * time.Minute) // stale-while-error
			return c.models, c.groups
		}
		return nil, nil
	}
	c.models = models
	c.groups = groups
	c.err = ""
	c.expires = time.Now().Add(imageCatalogTTL)
	return c.models, c.groups
}

func (s *Server) imageModels() []runninghub.QCImageModel {
	models, _ := s.loadImageCatalog()
	return models
}

// imageGroups is what /v1/models exposes: one row per 快捷创作 model family.
func (s *Server) imageGroups() []runninghub.QCImageGroup {
	_, groups := s.loadImageCatalog()
	return groups
}

func (s *Server) findImageModel(ref string) (runninghub.QCImageModel, bool) {
	return runninghub.FindQCImageModel(s.imageModels(), ref)
}

// findImageGroup resolves a caller-supplied id to a picker row.
func (s *Server) findImageGroup(ref string) (runninghub.QCImageGroup, bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return runninghub.QCImageGroup{}, false
	}
	slug := slugRef(ref)
	for _, g := range s.imageGroups() {
		if strings.EqualFold(g.ID, ref) || strings.EqualFold(g.Name, ref) || (g.GroupKey != "" && strings.EqualFold(g.GroupKey, ref)) {
			return g, true
		}
		if slug != "" && g.ID == slug {
			return g, true
		}
	}
	return runninghub.QCImageGroup{}, false
}

// slugRef is the same normalization the catalog uses for public ids.
func slugRef(s string) string {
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

// imageParamAliases maps downstream-friendly names to upstream field keys,
// first match wins. raw fieldKey itself always works.
var imageParamAliases = map[string][]string{
	"aspect_ratio":         {"aspectRatio", "ratio"},
	"resolution":           {"resolution"},
	"quality":              {"quality"},
	"output_format":        {"outputFormat"},
	"format":               {"outputFormat"},
	"watermark":            {"watermark"},
	"background":           {"background"},
	"prompt_optimize":      {"optimizePromptMode", "promptOptimize"},
	"prompt_optimize_mode": {"optimizePromptMode", "promptOptimize"},
	"n":                    {"n", "numImages"},
	"num_images":           {"numImages", "n"},
	"width":                {"width"},
	"height":               {"height"},
	"seed":                 {"seed"},
	"negative_prompt":      {"negativePrompt"},
	"end_user_id":          {"safetyIdentifier", "endUserId"},
	"safety_identifier":    {"safetyIdentifier"},
	// Model-specific knobs; each resolves only when that model declares it.
	"scale":             {"scale"},
	"force_single":      {"forceSingle"},
	"sequential":        {"sequentialImageGeneration"},
	"max_images":        {"maxImages"},
	"skills":            {"skill"},
	"skill":             {"skill"},
	"tools_type":        {"toolsType"},
	"nsfw_check":        {"nsfwCheck"},
	"complexity":        {"complexity"},
	"moderation":        {"moderation"},
	"thinking_level":    {"thinkingLevel"},
	"svg_model":         {"svgModel"},
	"svg_reasoning":     {"svgReasoningEffort"},
	"compression":       {"outputCompression"},
	"frame_count":       {"frameCount"},
	"frame_duration_ms": {"frameDurationMs"},
	"length":            {"length"},
	"mask_url":          {"maskUrl"},
	"markup_url":        {"markupUrl"},
	"min_ratio":         {"minRatio"},
	"max_ratio":         {"maxRatio"},
	"image_roles":       {"imageWithRoles"},
}

// buildQCImageParams validates caller params against the model schema and
// returns upstream "params" plus the IMAGE keys that should receive refs.
func buildQCImageParams(m runninghub.QCImageModel, prompt string, in map[string]any, hasRefs bool) (map[string]any, []string, error) {
	params := map[string]any{}

	// 只有 width/height 表达画布的模型（Seedream 5.x / 即梦 4.6），一旦调用方指定了
	// 画布尺寸，就绝不能再下发 resolution：上游会按 resolution 自带的比例出图，
	// 把 width/height 直接丢掉（实测 Seedream 5.5 传 aspect_ratio=1:1 得到 16:9）。
	canvasDrivesSize := false
	if _, ok := m.Field("aspectRatio"); !ok {
		if _, ok := m.Field("ratio"); !ok {
			sf, hasSize := m.Field("size")
			_, okW := m.Field("width")
			_, okH := m.Field("height")
			// 像素串 size（gpt-image-2.6 这类）同样由画布驱动：分辨率要折进像素值，
			// 否则 1k / 2k 会拿到同一个尺寸。
			sizeIsPixels := hasSize && strings.EqualFold(sf.Type, "STRING")
			if sizeIsPixels || (okW && okH && !hasSize) {
				canvasDrivesSize = true
			}
		}
	}
	canvasAsked := false
	if canvasDrivesSize {
		for _, k := range []string{"size", "aspect_ratio", "width", "height"} {
			if v, ok := in[k]; ok && v != nil && strings.TrimSpace(strAny(v)) != "" {
				canvasAsked = true
				break
			}
		}
	}
	basePixels := 0
	if canvasAsked {
		if v, ok := in["resolution"]; ok {
			basePixels = resolutionBasePixels(strAny(v))
		}
		if basePixels == 0 {
			if f, ok := m.Field("resolution"); ok {
				basePixels = resolutionBasePixels(f.Default)
			}
		}
		if basePixels == 0 {
			basePixels = 1024
		}
	}
	// 只传 width/height + resolution 时，按分辨率档位重算像素。
	scaledW, scaledH := 0, 0
	if basePixels > 0 {
		if _, hasRes := in["resolution"]; hasRes {
			_, hasSize := in["size"]
			_, hasAR := in["aspect_ratio"]
			if !hasSize && !hasAR {
				w, _ := strconv.Atoi(strings.TrimSpace(strAny(in["width"])))
				h, _ := strconv.Atoi(strings.TrimSpace(strAny(in["height"])))
				if w > 0 && h > 0 {
					scaledW, scaledH = ratioToPixels(float64(w), float64(h), basePixels*basePixels)
				}
			}
		}
	}

	for _, f := range m.Fields {
		if f.IsImage() || strings.TrimSpace(f.Default) == "" {
			continue
		}
		// prompt 永远由调用方给，不套用官方示例文案。
		if strings.EqualFold(f.Key, "prompt") {
			continue
		}
		if canvasAsked && strings.EqualFold(f.Key, "resolution") {
			continue // 只当像素预算，见上
		}
		if v, err := coerceFieldValue(f, f.Default, f.Key); err == nil {
			params[f.Key] = v
		} else {
			params[f.Key] = f.Default
		}
	}

	imageFields := m.ImageFields()
	imageKeys := make([]string, 0, len(imageFields))
	for _, f := range imageFields {
		imageKeys = append(imageKeys, f.Key)
	}

	for rawKey, rawVal := range in {
		if rawVal == nil {
			continue
		}
		key := strings.TrimSpace(rawKey)
		if key == "" {
			continue
		}
		if strings.EqualFold(key, "prompt") {
			continue // handled by the prompt argument
		}
		// "size" / "aspect_ratio" are meta params: each model expresses canvas
		// size differently (aspectRatio / ratio / size / width+height).
		if strings.EqualFold(key, "size") || strings.EqualFold(key, "aspect_ratio") {
			handled, err := applyCanvasSize(m, params, key, strAny(rawVal), basePixels)
			if err != nil {
				return nil, nil, err
			}
			if handled {
				continue
			}
			// 模型没有画布尺寸字段（如长图模型只认 length）→ 用模型默认画布，不报错。
			continue
		}
		if canvasAsked && strings.EqualFold(key, "resolution") {
			continue // 已折算进 width/height
		}
		field, ok := m.Field(key)
		if !ok {
			field, ok = resolveAliasField(m, key)
		}
		if !ok {
			// quality has no dedicated field on some models: map the tier onto
			// that model's own resolution options (low→first … high→last).
			if strings.EqualFold(key, "quality") {
				if f, hasRes := m.Field("resolution"); hasRes {
					val, err := qualityToResolution(f, strAny(rawVal))
					if err != nil {
						return nil, nil, err
					}
					params[f.Key] = val
					continue
				}
			}
			if strings.EqualFold(key, "resolution") {
				// 模型没有分辨率档位（只认 aspectRatio / size）→ 忽略，用默认清晰度。
				continue
			}
			// OpenAI 通用参数：模型 schema 里没有对应字段时忽略，
			// 否则一句 "n": 1 就会把整次出图打成 400。
			switch strings.ToLower(strings.ReplaceAll(key, "-", "_")) {
			case "n", "num_images", "response_format", "style", "user", "stream", "moderation":
				continue
			}
			return nil, nil, fmt.Errorf("模型 %s 不支持参数 %q，可用参数：%s", m.ID, key, strings.Join(m.ParameterKeys(), ", "))
		}
		if field.IsImage() {
			continue // reference images go through image_keys
		}
		// 调用方直接给 width/height 又指定了分辨率档位时，按档位重算画布，
		// 避免"要 2k 却出 1024"。
		if scaledW > 0 && (strings.EqualFold(field.Key, "width") || strings.EqualFold(field.Key, "height")) {
			if strings.EqualFold(field.Key, "width") {
				params[field.Key] = scaledW
			} else {
				params[field.Key] = scaledH
			}
			continue
		}
		// A STRING "size" field (gpt-image-2.x) expects pixels or "auto".
		if strings.EqualFold(field.Key, "size") && strings.EqualFold(field.Type, "STRING") {
			v := strings.TrimSpace(strAny(rawVal))
			if strings.EqualFold(v, "auto") {
				params[field.Key] = v
				continue
			}
			if looksLikeRatio(v) {
				r, _ := ratioOf(v)
				area := 1024 * 1024
				if basePixels > 0 {
					area = basePixels * basePixels
				}
				w, h := ratioToPixels(r, 1, area)
				params[field.Key] = fmt.Sprintf("%dx%d", w, h)
				continue
			}
		}
		val, err := coerceFieldValue(field, rawVal, key)
		if err != nil {
			// 分辨率档位不支持时就近取（如要 1k 但模型只有 2k|4k）。
			if strings.EqualFold(field.Key, "resolution") {
				if near, ok2 := nearestResolutionOption(field, strAny(rawVal)); ok2 {
					params[field.Key] = near
					continue
				}
			}
			return nil, nil, err
		}
		params[field.Key] = val
	}

	if prompt != "" {
		if _, ok := m.Field("prompt"); ok {
			params["prompt"] = prompt
		} else {
			return nil, nil, fmt.Errorf("模型 %s 没有 prompt 字段", m.ID)
		}
	}
	if _, ok := m.Field("prompt"); ok && strings.TrimSpace(fmt.Sprint(params["prompt"])) == "" {
		return nil, nil, fmt.Errorf("模型 %s 缺少必填参数 \"prompt\"", m.ID)
	}

	for _, f := range m.Fields {
		if !f.Required || f.IsImage() {
			continue
		}
		if v, ok := params[f.Key]; ok && strings.TrimSpace(fmt.Sprint(v)) != "" {
			continue
		}
		return nil, nil, fmt.Errorf("模型 %s 缺少必填参数 %q", m.ID, f.Key)
	}

	// 帧数是 gif 专用参数：输出格式不是 gif 时必须去掉，
	// 否则上游会以 "frame_count requires output format gif" 拒绝整次请求。
	if of, ok := m.Field("outputFormat"); ok {
		if v, has := params[of.Key]; has {
			format := strings.ToLower(strings.TrimSpace(fmt.Sprint(v)))
			if format != "gif" {
				for _, k := range []string{"frameCount", "frameDurationMs"} {
					if fk, ok := m.Field(k); ok {
						delete(params, fk.Key)
					}
				}
			}
			if format != "svg" {
				for _, k := range []string{"svgModel", "svgReasoningEffort"} {
					if fk, ok := m.Field(k); ok {
						delete(params, fk.Key)
					}
				}
			}
		}
	}

	if hasRefs {
		if len(imageKeys) == 0 {
			return nil, nil, fmt.Errorf("模型 %s 不接受参考图，请改用对应的图生图模型", m.ID)
		}
		if !m.SupportsI2I && !m.SupportsT2I {
			return nil, nil, fmt.Errorf("模型 %s 不支持参考图", m.ID)
		}
	} else if len(imageKeys) > 0 && !m.SupportsT2I {
		return nil, nil, fmt.Errorf("模型 %s 需要参考图（图生图），请传 image / image_base64 / image_urls", m.ID)
	}
	return params, imageKeys, nil
}

func resolveAliasField(m runninghub.QCImageModel, key string) (runninghub.QCField, bool) {
	cands, ok := imageParamAliases[strings.ToLower(key)]
	if !ok {
		return runninghub.QCField{}, false
	}
	for _, c := range cands {
		if f, hit := m.Field(c); hit {
			return f, true
		}
	}
	return runninghub.QCField{}, false
}

func coerceFieldValue(f runninghub.QCField, raw any, callerKey string) (any, error) {
	switch strings.ToUpper(f.Type) {
	case "LIST":
		s := strings.TrimSpace(fmt.Sprint(raw))
		if s == "" {
			return nil, fmt.Errorf("参数 %q 不能为空", callerKey)
		}
		if v, ok := matchOption(f, s); ok {
			return v, nil
		}
		// OpenAI-ish "1024x1536" size → aspect ratio.
		if strings.EqualFold(f.Key, "aspectRatio") || strings.EqualFold(f.Key, "ratio") {
			if r, ok := ratioFromSize(s); ok {
				if v, hit := matchOption(f, r); hit {
					return v, nil
				}
			}
		}
		return nil, fmt.Errorf("参数 %q 不支持取值 %q，可选：%s", f.Key, s, strings.Join(f.OptionValues(), ", "))
	case "INT":
		if n, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(raw))); err == nil {
			return n, nil
		}
		if fl, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(raw)), 64); err == nil {
			return int(fl), nil
		}
		return nil, fmt.Errorf("参数 %q 需要整数，收到 %v", f.Key, raw)
	case "BOOLEAN", "BOOL":
		switch strings.ToLower(strings.TrimSpace(fmt.Sprint(raw))) {
		case "true", "1", "yes", "on":
			return true, nil
		case "false", "0", "no", "off":
			return false, nil
		}
		return nil, fmt.Errorf("参数 %q 需要 true/false，收到 %v", f.Key, raw)
	case "COMPLEX":
		return raw, nil
	default: // STRING and anything unknown
		switch v := raw.(type) {
		case string:
			return strings.TrimSpace(v), nil
		case float64:
			if v == float64(int64(v)) {
				return strconv.FormatInt(int64(v), 10), nil
			}
			return strconv.FormatFloat(v, 'f', -1, 64), nil
		default:
			return fmt.Sprint(raw), nil
		}
	}
}

func matchOption(f runninghub.QCField, want string) (string, bool) {
	want = strings.TrimSpace(want)
	for _, o := range f.Options {
		if strings.EqualFold(strings.TrimSpace(o.Value), want) {
			return o.Value, true
		}
	}
	for _, o := range f.Options {
		if o.Label != "" && strings.EqualFold(strings.TrimSpace(o.Label), want) {
			return o.Value, true
		}
	}
	// Labels such as "1:1 (Square)" or "1K 高清" — compare the head token,
	// then fall back to numeric equality ("4" vs "4.0").
	wantHead := optionHead(want)
	for _, o := range f.Options {
		if optionHead(o.Value) == wantHead {
			return o.Value, true
		}
		if o.Label != "" && optionHead(o.Label) == wantHead {
			return o.Value, true
		}
	}
	if wf, err := strconv.ParseFloat(wantHead, 64); err == nil {
		for _, o := range f.Options {
			if of, err := strconv.ParseFloat(optionHead(o.Value), 64); err == nil && of == wf {
				return o.Value, true
			}
		}
	}
	return "", false
}

// optionHead lowercases a value and drops any parenthetical/space suffix.
func optionHead(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexAny(s, "(（"); i > 0 {
		s = s[:i]
	}
	if i := strings.Index(s, " "); i > 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// sizeToWH resolves "1024x1536" or a ratio like "9:16" into width/height for
// models that size the canvas with pixel fields (Seedream 5.x).
func sizeToWH(fw, fh runninghub.QCField, raw string) (int, int, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return 0, 0, fmt.Errorf("参数 %q 不能为空", fw.Key)
	}
	if parts := strings.SplitN(s, "x", 2); len(parts) == 2 {
		w, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		h, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err1 == nil && err2 == nil && w > 0 && h > 0 {
			return w, h, nil
		}
	}
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("参数 %q 需要比例（如 9:16）或像素尺寸（如 1024x1536），收到 %q", fw.Key, raw)
	}
	rw, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	rh, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || rw <= 0 || rh <= 0 {
		return 0, 0, fmt.Errorf("参数 %q 比例非法：%q", fw.Key, raw)
	}
	baseW := parseIntDefault(fw.Default, 1024)
	baseH := parseIntDefault(fh.Default, 1024)
	w, h := ratioToPixels(float64(rw), float64(rh), baseW*baseH)
	return w, h, nil
}

func parseIntDefault(s string, def int) int {
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil && n > 0 {
		return n
	}
	return def
}

// ratioToPixels keeps the area of the model default canvas and rounds to 16px.
// 16 而不是 8：gpt-image-2.6 这类模型会直接拒绝「宽或高不是 16 倍数」。
func ratioToPixels(rw, rh float64, area int) (int, int) {
	if area <= 0 {
		area = 1024 * 1024
	}
	w := math.Sqrt(float64(area) * rw / rh)
	h := math.Sqrt(float64(area) * rh / rw)
	round16 := func(v float64) int {
		n := int(math.Round(v/16)) * 16
		if n < 256 {
			n = 256
		}
		return n
	}
	return round16(w), round16(h)
}

// nearestRatioOption picks the model's closest supported aspect ratio.
func nearestRatioOption(f runninghub.QCField, want string) (string, bool) {
	wr, ok := ratioOf(want)
	if !ok {
		return "", false
	}
	best, bestDiff := "", 0.0
	for _, o := range f.OptionValues() {
		r, ok := ratioOf(o)
		if !ok {
			continue
		}
		d := math.Abs(math.Log(wr) - math.Log(r))
		if best == "" || d < bestDiff {
			best, bestDiff = o, d
		}
	}
	return best, best != ""
}

// nearestResolutionOption picks the closest resolution tier for models whose
// options start above the requested tier (e.g. 1k requested, 2k|4k supported).
func nearestResolutionOption(f runninghub.QCField, want string) (string, bool) {
	wp := resolutionBasePixels(want)
	if wp == 0 {
		return "", false
	}
	best, bestDiff := "", 0
	for _, o := range f.OptionValues() {
		p := resolutionBasePixels(o)
		if p == 0 {
			continue
		}
		d := p - wp
		if d < 0 {
			d = -d
		}
		if best == "" || d < bestDiff {
			best, bestDiff = o, d
		}
	}
	return best, best != ""
}

// applyCanvasSize maps the generic canvas params (size / aspect_ratio) onto
// however this model expresses output dimensions. basePixels is the pixel
// budget derived from the resolution tier (0 = use the model's default canvas).
func applyCanvasSize(m runninghub.QCImageModel, params map[string]any, key, val string, basePixels int) (bool, error) {
	if f, ok := m.Field("aspectRatio"); ok {
		v, err := coerceFieldValue(f, val, key)
		if err != nil {
			// 该模型的比例档位未必覆盖 4:3/21:9，就近取最接近的一项。
			near, ok2 := nearestRatioOption(f, val)
			if !ok2 {
				return true, err
			}
			v = near
		}
		params[f.Key] = v
		return true, nil
	}
	if f, ok := m.Field("ratio"); ok {
		v, err := coerceFieldValue(f, val, key)
		if err != nil {
			near, ok2 := nearestRatioOption(f, val)
			if !ok2 {
				return true, err
			}
			v = near
		}
		params[f.Key] = v
		return true, nil
	}
	if f, ok := m.Field("size"); ok && strings.EqualFold(f.Type, "STRING") {
		v := strings.TrimSpace(val)
		if !strings.EqualFold(v, "auto") && looksLikeRatio(v) {
			r, _ := ratioOf(v)
			area := 1024 * 1024
			if basePixels > 0 {
				area = basePixels * basePixels
			}
			w, h := ratioToPixels(r, 1, area)
			v = fmt.Sprintf("%dx%d", w, h)
		}
		params[f.Key] = v
		return true, nil
	}
	fw, okW := m.Field("width")
	fh, okH := m.Field("height")
	if okW && okH {
		// "1:1" + resolution 档位 → 按该档位的像素预算换算，别退回模型默认画布。
		if basePixels > 0 {
			if parts := strings.SplitN(strings.ToLower(strings.TrimSpace(val)), ":", 2); len(parts) == 2 {
				a, e1 := strconv.Atoi(strings.TrimSpace(parts[0]))
				b, e2 := strconv.Atoi(strings.TrimSpace(parts[1]))
				if e1 == nil && e2 == nil && a > 0 && b > 0 {
					w, h := ratioToPixels(float64(a), float64(b), basePixels*basePixels)
					params[fw.Key] = w
					params[fh.Key] = h
					return true, nil
				}
			}
		}
		w, h, err := sizeToWH(fw, fh, val)
		if err != nil {
			return true, err
		}
		params[fw.Key] = w
		params[fh.Key] = h
		return true, nil
	}
	return false, nil
}

// resolutionBasePixels turns a resolution tier into a canvas edge length.
func resolutionBasePixels(raw string) int {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.TrimSpace(strings.TrimSuffix(s, "px"))
	switch s {
	case "1k":
		return 1024
	case "1.5k":
		return 1536
	case "2k":
		return 2048
	case "3k":
		return 3072
	case "4k":
		return 4096
	case "8k":
		return 8192
	}
	return 0
}

// qualityToResolution maps an OpenAI-ish quality tier onto the model's own
// resolution options, so "high" never produces an invalid enum for 2k|3k models.
func qualityToResolution(f runninghub.QCField, raw string) (any, error) {
	tier := strings.ToLower(strings.TrimSpace(raw))
	if v, ok := matchOption(f, tier); ok {
		return v, nil
	}
	opts := f.OptionValues()
	if len(opts) == 0 {
		return nil, fmt.Errorf("模型不支持 quality（也无 resolution 可选值）")
	}
	switch tier {
	case "auto", "":
		if strings.TrimSpace(f.Default) != "" {
			return f.Default, nil
		}
		return opts[len(opts)-1], nil
	case "low", "lowest", "draft", "standard", "sd":
		return opts[0], nil
	case "medium", "mid", "md":
		return opts[len(opts)/2], nil
	case "high", "hd", "xhigh", "max", "ultra", "best":
		return opts[len(opts)-1], nil
	}
	return nil, fmt.Errorf("参数 %q 不支持取值 %q，可选：%s（或直接传 resolution）", "quality", raw, strings.Join(opts, ", "))
}

func looksLikeRatio(s string) bool {
	_, ok := ratioOf(s)
	return ok
}

// ratioOf parses "9:16" / "9x16" into floats.
func ratioOf(s string) (float64, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	sep := ":"
	if strings.Contains(s, "x") && !strings.Contains(s, ":") {
		sep = "x"
	}
	parts := strings.SplitN(s, sep, 2)
	if len(parts) != 2 {
		return 0, false
	}
	a, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	b, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err1 != nil || err2 != nil || a <= 0 || b <= 0 {
		return 0, false
	}
	return a / b, true
}

// ratioFromSize turns "1024x1536" into a reduced "2:3" (best effort).
func ratioFromSize(size string) (string, bool) {
	parts := strings.SplitN(strings.ToLower(strings.TrimSpace(size)), "x", 2)
	if len(parts) != 2 {
		return "", false
	}
	w, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	h, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || w <= 0 || h <= 0 {
		return "", false
	}
	g := gcd(w, h)
	return fmt.Sprintf("%d:%d", w/g, h/g), true
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

// catalogImageModelEntries converts the live QC catalog into /v1/models entries.
func (s *Server) catalogImageModelEntries() []openAIModel {
	groups := s.imageGroups()
	out := make([]openAIModel, 0, len(groups))
	for _, g := range groups {
		t2i, hasT2I := g.T2I()
		_, hasI2I := g.I2I()
		entry := openAIModel{
			ID:          g.ID,
			Object:      "model",
			Created:     1765000000,
			OwnedBy:     "runninghub",
			Kind:        "image",
			DisplayName: g.Name,
			DefaultSync: true,
			Group:       g.Name,
			SupportsT2I: hasT2I,
			SupportsI2I: hasI2I,
			SchemaURL:   "/v1/models/" + g.ID,
		}
		maxRefs := 0
		for _, m := range g.Models {
			if m.IsFree {
				entry.Free = true
			}
			if r := imageModelMaxRefs(m); r > maxRefs {
				maxRefs = r
			}
		}
		entry.MaxRefs = maxRefs
		if hasT2I && t2i.IsFree && t2i.FreeRemaining > entry.FreeLeft {
			entry.FreeLeft = t2i.FreeRemaining
		}
		out = append(out, entry)
	}
	return out
}

// imageGroupDetail is GET /v1/models/{id} for a picker row: the default
// variant's parameters plus every variant so callers can see both schemas.
func imageGroupDetail(g runninghub.QCImageGroup) map[string]any {
	primary, ok := g.Pick(false)
	if !ok && len(g.Models) > 0 {
		primary = g.Models[0]
	}
	variants := make([]map[string]any, 0, len(g.Models))
	for _, m := range g.Models {
		variants = append(variants, map[string]any{
			"id":           m.ID,
			"name":         m.Name,
			"sku":          m.NameEn,
			"binding_id":   m.BindingID,
			"sku_id":       m.SkuID,
			"free":         m.IsFree,
			"supports_t2i": m.SupportsT2I,
			"supports_i2i": m.SupportsI2I,
			"parameters":   m.Fields,
		})
	}
	t2i, hasT2I := g.T2I()
	_, hasI2I := g.I2I()
	return map[string]any{
		"id":           g.ID,
		"object":       "model",
		"created":      1765000000,
		"owned_by":     "runninghub",
		"kind":         "image",
		"name":         g.Name,
		"display_name": g.Name,
		"group_key":    g.GroupKey,
		"supports_t2i": hasT2I,
		"supports_i2i": hasI2I,
		"default_sync": true,
		"parameters":   primary.Fields,
		"variants":     variants,
		"selection":    "带参考图（image/image_base64/image_urls）自动走图生图变体，否则走文生图变体；也可直接用 variant 的 id 调用",
		"aliases":      imageParamAliasDoc(primary),
		"usage": map[string]any{
			"endpoint":     "POST /v1/images/generations",
			"model":        g.ID,
			"ref_images":   "multipart image=@a.png / JSON image_base64 / image_urls",
			"image_fields": imageFieldKeys(t2i),
		},
	}
}

// catalogImageVariantEntries is the flat view (?flat=1): one entry per
// upstream variant (文生图 / 图生图 各自一条).
func (s *Server) catalogImageVariantEntries() []openAIModel {
	models := s.imageModels()
	out := make([]openAIModel, 0, len(models))
	for _, m := range models {
		out = append(out, openAIModel{
			ID:          m.ID,
			Object:      "model",
			Created:     1765000000,
			OwnedBy:     "runninghub",
			Kind:        "image",
			DisplayName: imageModelDisplayName(m),
			DefaultSync: true,
			Group:       m.Group,
			Free:        m.IsFree,
			FreeLeft:    m.FreeRemaining,
			SupportsT2I: m.SupportsT2I,
			SupportsI2I: m.SupportsI2I,
			SchemaURL:   "/v1/models/" + m.ID,
			MaxRefs:     imageModelMaxRefs(m),
		})
	}
	return out
}

func refWord(hasRefs bool) string {
	if hasRefs {
		return "图生图"
	}
	return "文生图"
}

func imageModelDisplayName(m runninghub.QCImageModel) string {
	if m.Group != "" && !strings.Contains(m.Name, m.Group) {
		return m.Group + " · " + m.Name
	}
	return m.Name
}

func imageModelMaxRefs(m runninghub.QCImageModel) int {
	max := 0
	for _, f := range m.ImageFields() {
		if f.MaxUploadCount > max {
			max = f.MaxUploadCount
		}
	}
	if max == 0 && len(m.ImageFields()) > 0 {
		max = 1
	}
	return max
}

// imageModelDetail is GET /v1/models/{id} for a quick-creation image model:
// the full parameter protocol of that model.
func imageModelDetail(m runninghub.QCImageModel) map[string]any {
	return map[string]any{
		"id":             m.ID,
		"object":         "model",
		"created":        1765000000,
		"owned_by":       "runninghub",
		"kind":           "image",
		"display_name":   imageModelDisplayName(m),
		"name":           m.Name,
		"name_en":        m.NameEn,
		"group":          m.Group,
		"binding_id":     m.BindingID,
		"sku_id":         m.SkuID,
		"free":           m.IsFree,
		"free_remaining": m.FreeRemaining,
		"supports_t2i":   m.SupportsT2I,
		"supports_i2i":   m.SupportsI2I,
		"default_sync":   true,
		"parameters":     m.Fields,
		"aliases":        imageParamAliasDoc(m),
		"usage": map[string]any{
			"endpoint":     "POST /v1/images/generations",
			"model":        m.ID,
			"ref_images":   "multipart image=@a.png / JSON image_base64 / image_urls",
			"image_fields": imageFieldKeys(m),
		},
	}
}

// imageParamAliasDoc lists the friendly names accepted for this model.
func imageParamAliasDoc(m runninghub.QCImageModel) map[string]string {
	out := map[string]string{}
	for alias := range imageParamAliases {
		if f, ok := resolveAliasField(m, alias); ok {
			out[alias] = f.Key
		}
	}
	return out
}

func imageFieldKeys(m runninghub.QCImageModel) []string {
	keys := make([]string, 0, 2)
	for _, f := range m.ImageFields() {
		keys = append(keys, f.Key)
	}
	return keys
}

// ---- request parsing ----

type imageGenRequest struct {
	Model     string
	Prompt    string
	Params    map[string]any
	URLs      []string
	Files     []namedFile
	AllowPaid bool
	Sync      bool
}

var imageScalarKeys = []string{
	"aspect_ratio", "size", "resolution", "quality", "output_format", "format",
	"watermark", "background", "prompt_optimize", "prompt_optimize_mode",
	"n", "num_images", "width", "height", "seed", "negative_prompt",
	"end_user_id", "safety_identifier", "scale", "force_single",
	"sequential", "max_images", "skills", "nsfw_check",
}

// imageControlKeys are request-level fields, not model parameters.
var imageControlKeys = map[string]bool{
	"model": true, "free_image_model": true, "prompt": true, "sync": true, "async": true,
	"allow_paid": true, "image_base64": true, "images_base64": true, "image_urls": true,
	"images": true, "image_url": true, "params": true, "response_format": true,
	"webapp_id": true, "submit_mode": true, "template_id": true, "node_info_list": true,
	"access_password": true, "qc_params": true, "binding_id": true, "sku_id": true,
	"category_id": true, "user": true,
}

func (s *Server) parseImageRequest(r *http.Request) (*imageGenRequest, error) {
	req := &imageGenRequest{Params: map[string]any{}, AllowPaid: true, Sync: true}
	ct := r.Header.Get("Content-Type")

	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(64 << 20); err != nil {
			return nil, err
		}
		req.Model = firstNonEmpty(r.FormValue("model"), r.FormValue("free_image_model"))
		req.Prompt = strings.TrimSpace(r.FormValue("prompt"))
		for _, k := range imageScalarKeys {
			if v := strings.TrimSpace(r.FormValue(k)); v != "" {
				req.Params[k] = v
			}
		}
		if v := strings.TrimSpace(r.FormValue("allow_paid")); v != "" {
			req.AllowPaid = parseTruthy(v)
		}
		if v := strings.TrimSpace(r.FormValue("sync")); v != "" {
			req.Sync = parseTruthy(v)
		}
		if v := strings.TrimSpace(r.FormValue("async")); v != "" {
			req.Sync = !parseTruthy(v)
		}
		if r.MultipartForm != nil {
			for k, vals := range r.MultipartForm.Value {
				if imageControlKeys[strings.ToLower(strings.TrimSpace(k))] {
					continue
				}
				if _, ok := req.Params[k]; ok || len(vals) == 0 {
					continue
				}
				if v := strings.TrimSpace(vals[0]); v != "" {
					req.Params[k] = v
				}
			}
			keys := make([]string, 0, len(r.MultipartForm.File))
			for k := range r.MultipartForm.File {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, key := range keys {
				if !isImageFileField(key) {
					continue
				}
				for _, fh := range r.MultipartForm.File[key] {
					f, err := fh.Open()
					if err != nil {
						continue
					}
					b, _ := io.ReadAll(f)
					f.Close()
					if len(b) == 0 {
						continue
					}
					req.Files = append(req.Files, namedFile{field: key, filename: fh.Filename, data: b})
				}
			}
		}
		return req, nil
	}

	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, fmt.Errorf("invalid json")
	}
	req.Model = firstNonEmpty(strAny(body["model"]), strAny(body["free_image_model"]))
	req.Prompt = strings.TrimSpace(strAny(body["prompt"]))
	for _, k := range imageScalarKeys {
		if v, ok := body[k]; ok && v != nil && strings.TrimSpace(strAny(v)) != "" {
			req.Params[k] = v
		}
	}
	if p, ok := body["params"].(map[string]any); ok {
		for k, v := range p {
			req.Params[k] = v
		}
	}
	// Anything else the caller sends is treated as a model parameter so that
	// typos / unsupported params are rejected instead of silently ignored.
	for k, v := range body {
		if imageControlKeys[strings.ToLower(strings.TrimSpace(k))] || v == nil {
			continue
		}
		if _, ok := req.Params[k]; ok {
			continue
		}
		if s, isStr := v.(string); isStr && strings.TrimSpace(s) == "" {
			continue
		}
		req.Params[k] = v
	}
	if v, ok := body["allow_paid"]; ok {
		req.AllowPaid = parseTruthy(strAny(v))
	}
	if v, ok := body["sync"]; ok {
		req.Sync = parseTruthy(strAny(v))
	}
	if v, ok := body["async"]; ok {
		req.Sync = !parseTruthy(strAny(v))
	}
	for _, k := range []string{"images", "image_urls"} {
		if arr, ok := body[k].([]any); ok {
			for _, it := range arr {
				if u := strings.TrimSpace(strAny(it)); strings.HasPrefix(u, "http") {
					req.URLs = append(req.URLs, u)
				}
			}
		}
	}
	if u := strings.TrimSpace(strAny(body["image_url"])); strings.HasPrefix(u, "http") {
		req.URLs = append(req.URLs, u)
	}
	if b64 := strings.TrimSpace(strAny(body["image_base64"])); b64 != "" {
		if dec, err := decodeMaybeBase64(b64); err == nil && len(dec) > 0 {
			req.Files = append(req.Files, namedFile{field: "image", filename: "ref.png", data: dec})
		}
	}
	if m, ok := body["images_base64"].(map[string]any); ok {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			dec, err := decodeMaybeBase64(strAny(m[k]))
			if err != nil || len(dec) == 0 {
				continue
			}
			req.Files = append(req.Files, namedFile{field: k, filename: k + ".png", data: dec})
		}
	}
	return req, nil
}

func isImageFileField(key string) bool {
	return key == "image" || key == "image[]" || key == "input_reference" ||
		key == "reference" || strings.HasPrefix(key, "image_") || strings.HasPrefix(key, "reference_")
}

func strAny(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

// handleQCImageGenerations runs a quick-creation image model end to end.
func (s *Server) handleQCImageGenerations(w http.ResponseWriter, r *http.Request, req *imageGenRequest, m runninghub.QCImageModel) {
	hasRefs := len(req.URLs) > 0 || len(req.Files) > 0
	params, imageKeys, err := buildQCImageParams(m, req.Prompt, req.Params, hasRefs)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]any{"message": err.Error(), "type": "invalid_request_error", "code": "invalid_parameter"},
		})
		return
	}
	body := map[string]any{
		"prompt":        req.Prompt,
		"submit_mode":   runninghub.SubmitModeQC,
		"category_id":   "IMAGE",
		"binding_id":    m.BindingID,
		"sku_id":        m.SkuID,
		"qc_params":     params,
		"qc_image_keys": imageKeys,
		"allow_paid":    req.AllowPaid,
	}
	if len(req.URLs) > 0 {
		body["image_urls"] = req.URLs
	}
	if len(req.Files) > 0 {
		files := map[string]any{}
		for i, f := range req.Files {
			files[fmt.Sprintf("ref_%02d", i+1)] = base64.StdEncoding.EncodeToString(f.data)
		}
		body["images_base64"] = files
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
	if id == "" || id == "<nil>" {
		writeJSON(w, status, out)
		return
	}
	s.writeImageResult(w, r, id, m.ID, req.Sync)
}

// writeImageResult shapes the create/poll result into OpenAI Images style.
func (s *Server) writeImageResult(w http.ResponseWriter, r *http.Request, id, modelID string, syncMode bool) {
	// 提交后的前几秒任务一定是 queued（worker 还没拿到上游 task id）。
	// 这里不能据此提前降级为 async：调用方（PS 插件等）只认同步返回的图片，
	// 提前返回只会得到「未返回图片」。同步请求一律等到终态或超时。
	if !syncMode {
		task, _ := s.store.GetTask(id)
		status := "queued"
		rhTaskID := any("")
		if task.ID != "" {
			status = task.Status
			rhTaskID = task.RHTaskID
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id":         id,
			"object":     "image.generation",
			"created":    time.Now().Unix(),
			"status":     status,
			"mode":       "async",
			"model":      modelID,
			"rh_task_id": rhTaskID,
			"message":    "async: poll GET /v1/images/" + id,
		})
		return
	}
	task, waitErr := s.waitTaskTerminal(r.Context(), id, syncTimeoutFrom(r))
	if waitErr != nil {
		writeJSON(w, http.StatusGatewayTimeout, map[string]any{
			"id": id, "object": "image.generation", "mode": "sync", "model": modelID,
			"status": task.Status, "error": waitErr.Error(), "url": task.FileURL,
		})
		return
	}
	if task.Status != "succeeded" {
		code := http.StatusBadGateway
		if task.Status == "cancelled" {
			code = http.StatusConflict
		}
		writeJSON(w, code, map[string]any{
			"id": id, "object": "image.generation", "mode": "sync", "model": modelID,
			"status": task.Status, "error": firstNonEmpty(task.Error, task.ProgressText), "error_code": task.ErrorCode,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"created": time.Now().Unix(),
		"data":    []map[string]any{{"url": task.FileURL}},
		"id":      id,
		"object":  "list",
		"mode":    "sync",
		"model":   modelID,
		"status":  "succeeded",
	})
}
