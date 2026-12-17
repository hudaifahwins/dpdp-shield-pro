package nerclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/rakshak-ai/rakshak-dpdp/internal/detector"
)

// Client communicates with the optional Python 3.12 ONNX NER & PDF Redaction sidecar
// over localhost HTTP or Unix Domain Socket.
type Client struct {
	baseURL        string
	internalSecret string
	http           *http.Client
}

type detectReq struct {
	Text string `json:"text"`
}

type detectResp struct {
	Spans             []detector.Span `json:"spans"`
	PromptInjection   bool            `json:"prompt_injection"`
	InjectionScore    float64         `json:"injection_score"`
	Engine            string          `json:"engine"`
}

// New creates a NER/OCR sidecar client supporting http://... or unix:///path/to.sock.
func New(endpoint string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 1500 * time.Millisecond
	}
	tr := &http.Transport{}
	base := strings.TrimRight(endpoint, "/")
	if strings.HasPrefix(base, "unix://") {
		sockPath := strings.TrimPrefix(base, "unix://")
		tr.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", sockPath)
		}
		base = "http://unix"
	}
	return &Client{
		baseURL:        base,
		internalSecret: strings.TrimSpace(os.Getenv("RAKSHAK_SIDECAR_SECRET")),
		http: &http.Client{
			Transport: tr,
			Timeout:   timeout,
		},
	}
}

// Detect calls /v1/ner/detect on the Python sidecar for strict-route contextual NER.
func (c *Client) Detect(ctx context.Context, text string) ([]detector.Span, bool, error) {
	if c == nil || c.baseURL == "" {
		return nil, false, fmt.Errorf("ner sidecar not configured")
	}
	body, _ := json.Marshal(detectReq{Text: text})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/ner/detect", bytes.NewReader(body))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.internalSecret != "" {
		req.Header.Set("X-Rakshak-Internal-Key", c.internalSecret)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, false, fmt.Errorf("ner sidecar status %d", resp.StatusCode)
	}
	var out detectResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, false, err
	}
	for i := range out.Spans {
		out.Spans[i].Source = "ner"
	}
	return out.Spans, out.PromptInjection, nil
}

// ForwardRaw forwards multipart/form-data (e.g. /v1/documents/redact) to the Python sidecar.
func (c *Client) ForwardRaw(ctx context.Context, path, contentType string, body io.Reader) (*http.Response, error) {
	if c == nil || c.baseURL == "" {
		return nil, fmt.Errorf("ner sidecar not configured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.internalSecret != "" {
		req.Header.Set("X-Rakshak-Internal-Key", c.internalSecret)
	}
	return c.http.Do(req)
}
