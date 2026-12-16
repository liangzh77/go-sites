// Package arkimage calls the Volcengine Ark image generation API
// (POST /api/v3/images/generations) for the Seedream 5.x model family.
package arkimage

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the Ark cn-beijing data plane endpoint.
const DefaultBaseURL = "https://ark.cn-beijing.volces.com/api/v3"

// ModelOption is one selectable Seedream model.
type ModelOption struct {
	// Key is the short, stable identifier used by apps, config and UI.
	Key string `json:"key"`
	// ID is the Ark Model ID.
	ID string `json:"id"`
	// Label is the display name.
	Label string `json:"label"`
	// Note is a short pricing / capability hint.
	Note string `json:"note,omitempty"`
}

// catalog lists every Seedream model this deployment may use.
var catalog = []ModelOption{
	{Key: "seedream-5.0-flash", ID: "doubao-seedream-5-0-flash-260915", Label: "Seedream-5.0-flash", Note: "快速出图 · ¥0.12/张"},
	{Key: "seedream-5.0-pro", ID: "doubao-seedream-5-0-pro-260628", Label: "Seedream-5.0-pro", Note: "精细编辑 · ¥0.30–0.60/张"},
	{Key: "seedream-5.5", ID: "doubao-seedream-5-5-261028", Label: "Seedream-5.5", Note: "最新旗舰 · ¥0.13–0.52/张"},
}

// DefaultModelKey is used when no model is configured.
const DefaultModelKey = "seedream-5.5"

// Options returns a copy of the full model catalog.
func Options() []ModelOption {
	out := make([]ModelOption, len(catalog))
	copy(out, catalog)
	return out
}

// Find resolves a logical key or raw Ark Model ID to a catalog entry.
func Find(keyOrID string) (ModelOption, bool) {
	v := strings.ToLower(strings.TrimSpace(keyOrID))
	if v == "" {
		return ModelOption{}, false
	}
	for _, m := range catalog {
		if strings.ToLower(m.Key) == v || strings.ToLower(m.ID) == v {
			return m, true
		}
	}
	return ModelOption{}, false
}

// NormalizeKey returns the logical key for a key or Model ID.
func NormalizeKey(keyOrID string) (string, bool) {
	m, ok := Find(keyOrID)
	if !ok {
		return "", false
	}
	return m.Key, true
}

// SizeForAspect maps an aspect ratio such as "16:9", "4:3" or "183:120" to a
// Seedream pixel size within the 5.x limits (total pixels 921,600–4,624,220,
// ratio between 1/16 and 16). It keeps the long side at 2048 px (~2K).
func SizeForAspect(aspect string) string {
	w, h := ratioOf(aspect)
	if w <= 0 || h <= 0 {
		w, h = 4, 3
	}
	ratio := min(16., max(1./16., float64(w)/float64(h)))
	width := min(2048., 2048.*ratio)
	height := width / ratio
	scale := max(1., math.Sqrt(921600./(width*height)))
	pw, ph := int(math.Ceil(width*scale/8))*8, int(math.Ceil(height*scale/8))*8
	return fmt.Sprintf("%dx%d", pw, ph)
}

func ratioOf(aspect string) (int, int) {
	v := strings.TrimSpace(aspect)
	v = strings.ReplaceAll(v, "：", ":")
	v = strings.ReplaceAll(v, "x", ":")
	v = strings.ReplaceAll(v, "X", ":")
	parts := strings.Split(v, ":")
	if len(parts) != 2 {
		return 0, 0
	}
	a, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	b, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || a <= 0 || b <= 0 {
		return 0, 0
	}
	return a, b
}

// Config configures an Ark image client.
type Config struct {
	APIKey  string
	BaseURL string
	// HTTPClient is optional; defaults to a 240s-timeout client.
	HTTPClient *http.Client
}

// Client calls Ark image generation.
type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

// New builds a client. A blank BaseURL uses DefaultBaseURL.
func New(cfg Config) *Client {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		base = DefaultBaseURL
	}
	base = strings.TrimSuffix(base, "/images/generations")
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 4 * time.Minute}
	}
	return &Client{apiKey: strings.TrimSpace(cfg.APIKey), baseURL: base, http: hc}
}

// Configured reports whether an API key is present.
func (c *Client) Configured() bool { return c != nil && c.apiKey != "" }

// GenerateRequest describes one image generation or image-to-image edit.
type GenerateRequest struct {
	Model          string // logical key or Ark Model ID; empty = DefaultModelKey
	Prompt         string
	Size           string // optional WxH; empty = 2K tier "2K"
	Image          string // optional reference image: URL or data URL
	OutputFormat   string // png (default) | jpeg
	ResponseFormat string // url (default) | b64_json
	Watermark      *bool  // nil -> false
}

// GenerateResult is the downloaded image plus metadata.
type GenerateResult struct {
	ImageBytes []byte
	MIME       string
	Size       string // actual pixel size reported by Ark, e.g. "2048x1152"
	Model      string // Ark Model ID echoed by the response
	Usage      json.RawMessage
}

type apiRequest struct {
	Model          string `json:"model"`
	Prompt         string `json:"prompt"`
	Size           string `json:"size,omitempty"`
	Image          string `json:"image,omitempty"`
	ResponseFormat string `json:"response_format,omitempty"`
	OutputFormat   string `json:"output_format,omitempty"`
	Watermark      *bool  `json:"watermark,omitempty"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Param   string `json:"param"`
	Type    string `json:"type"`
}

type apiResponse struct {
	Model   string          `json:"model"`
	Created int64           `json:"created"`
	Data    []apiImage      `json:"data"`
	Usage   json.RawMessage `json:"usage"`
	Error   *apiError       `json:"error"`
}

type apiImage struct {
	URL          string `json:"url"`
	B64JSON      string `json:"b64_json"`
	Size         string `json:"size"`
	OutputFormat string `json:"output_format"`
}

// Generate creates one image and downloads it into memory.
func (c *Client) Generate(ctx context.Context, req GenerateRequest) (*GenerateResult, error) {
	if !c.Configured() {
		return nil, errors.New("未配置火山方舟图片生成 API Key")
	}
	opt, ok := Find(req.Model)
	if !ok {
		if strings.TrimSpace(req.Model) == "" {
			opt, _ = Find(DefaultModelKey)
		} else {
			return nil, fmt.Errorf("不支持的图片生成模型: %s", req.Model)
		}
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return nil, errors.New("图片生成提示词不能为空")
	}
	outFmt := strings.ToLower(strings.TrimSpace(req.OutputFormat))
	if outFmt == "" {
		outFmt = "png"
	}
	if outFmt != "png" && outFmt != "jpeg" {
		return nil, fmt.Errorf("不支持的输出格式: %s", outFmt)
	}
	respFmt := strings.ToLower(strings.TrimSpace(req.ResponseFormat))
	if respFmt == "" {
		respFmt = "url"
	}
	size := strings.TrimSpace(req.Size)
	if size == "" {
		size = "2K"
	}
	watermark := false
	if req.Watermark != nil {
		watermark = *req.Watermark
	}
	body := apiRequest{
		Model:          opt.ID,
		Prompt:         prompt,
		Size:           size,
		Image:          strings.TrimSpace(req.Image),
		ResponseFormat: respFmt,
		OutputFormat:   outFmt,
		Watermark:      &watermark,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/images/generations", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("请求火山方舟图片生成失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, fmt.Errorf("读取图片生成响应失败: %w", err)
	}
	var parsed apiResponse
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &parsed)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		msg := parsed.Error.Message
		if parsed.Error.Code != "" {
			msg = parsed.Error.Code + ": " + msg
		}
		return nil, fmt.Errorf("火山方舟图片生成失败: %s", msg)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := strings.TrimSpace(string(raw))
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		return nil, fmt.Errorf("火山方舟图片生成失败 (HTTP %d): %s", resp.StatusCode, snippet)
	}
	if len(parsed.Data) == 0 {
		return nil, errors.New("火山方舟图片生成响应中没有图片")
	}
	item := parsed.Data[0]
	result := &GenerateResult{
		Size:  item.Size,
		Model: parsed.Model,
		Usage: parsed.Usage,
	}
	if result.Model == "" {
		result.Model = opt.ID
	}
	switch {
	case item.B64JSON != "":
		b64 := item.B64JSON
		mimeType := "image/" + outFmt
		if idx := strings.Index(b64, ","); strings.HasPrefix(b64, "data:") && idx > 0 {
			mimeType = strings.TrimPrefix(b64[:idx], "data:")
			mimeType = strings.TrimSuffix(mimeType, ";base64")
			b64 = b64[idx+1:]
		}
		data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
		if err != nil {
			return nil, fmt.Errorf("解析图片 Base64 失败: %w", err)
		}
		result.ImageBytes = data
		result.MIME = mimeType
	case item.URL != "":
		data, mimeType, err := c.download(ctx, item.URL)
		if err != nil {
			return nil, err
		}
		result.ImageBytes = data
		result.MIME = mimeType
	default:
		return nil, errors.New("火山方舟图片生成响应中缺少 url / b64_json")
	}
	if result.MIME == "" {
		result.MIME = "image/" + outFmt
	}
	if result.Size == "" {
		result.Size = size
	}
	return result, nil
}

func (c *Client) download(ctx context.Context, url string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("下载图片失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("下载图片失败 (HTTP %d)", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 128<<20))
	if err != nil {
		return nil, "", fmt.Errorf("下载图片失败: %w", err)
	}
	mimeType := resp.Header.Get("Content-Type")
	if mt, _, err := mime.ParseMediaType(mimeType); err == nil {
		mimeType = mt
	}
	if len(data) == 0 {
		return nil, "", errors.New("下载图片内容为空")
	}
	return data, mimeType, nil
}
