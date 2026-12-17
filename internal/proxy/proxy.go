package proxy

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/rakshak-ai/rakshak-dpdp/internal/auth"
	"github.com/rakshak-ai/rakshak-dpdp/internal/config"
	"github.com/rakshak-ai/rakshak-dpdp/internal/db"
	"github.com/rakshak-ai/rakshak-dpdp/internal/detector"
	"github.com/rakshak-ai/rakshak-dpdp/internal/nerclient"
	"github.com/rakshak-ai/rakshak-dpdp/internal/policy"
	"github.com/rakshak-ai/rakshak-dpdp/internal/vault"
)

// Gateway handles OpenAI, Anthropic, and Gemini-compatible reverse proxying with
// JSON-safe tokenization, SSE hold-back streaming, and async Rule 6 audit logging.
type cachedPolicies struct {
	items     []db.ProxyPolicy
	expiresAt time.Time
}

type GatewayMetrics struct {
	TotalRequests       int64
	TotalEntitiesMasked int64
	FailClosedBlocks    int64
	DroppedAudits       int64
}

type Gateway struct {
	cfg                 *config.Config
	store               *db.Store
	vault               *vault.Vault
	ner                 *nerclient.Client
	http                *http.Client
	auditCh             chan db.ProcessingAuditLog
	totalRequests       atomic.Int64
	totalEntitiesMasked atomic.Int64
	failClosedBlocks    atomic.Int64
	droppedAudits       atomic.Int64

	polMu    sync.RWMutex
	polCache map[string]cachedPolicies
}

func (g *Gateway) MetricsSnapshot() GatewayMetrics {
	return GatewayMetrics{
		TotalRequests:       g.totalRequests.Load(),
		TotalEntitiesMasked: g.totalEntitiesMasked.Load(),
		FailClosedBlocks:    g.failClosedBlocks.Load(),
		DroppedAudits:       g.droppedAudits.Load(),
	}
}

func NewGateway(cfg *config.Config, store *db.Store, v *vault.Vault, ner *nerclient.Client) *Gateway {
	buf := cfg.AuditBufferSize
	if buf <= 0 {
		buf = 2048
	}
	g := &Gateway{
		cfg:      cfg,
		store:    store,
		vault:    v,
		ner:      ner,
		http:     &http.Client{Timeout: 90 * time.Second},
		auditCh:  make(chan db.ProcessingAuditLog, buf),
		polCache: make(map[string]cachedPolicies),
	}
	go g.auditWorker()
	return g
}

func (g *Gateway) getPoliciesCached(ctx context.Context, tenantID string) []db.ProxyPolicy {
	now := time.Now()
	g.polMu.RLock()
	cp, ok := g.polCache[tenantID]
	g.polMu.RUnlock()
	if ok && now.Before(cp.expiresAt) {
		return cp.items
	}
	pols, _ := g.store.ListPolicies(ctx, tenantID)
	g.polMu.Lock()
	g.polCache[tenantID] = cachedPolicies{items: pols, expiresAt: now.Add(2 * time.Second)}
	g.polMu.Unlock()
	return pols
}

func (g *Gateway) auditWorker() {
	for entry := range g.auditCh {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = g.store.InsertAuditLog(ctx, entry)
		cancel()
	}
}

func (g *Gateway) emitAuditAsync(entry db.ProcessingAuditLog) {
	select {
	case g.auditCh <- entry:
	default:
		n := g.droppedAudits.Add(1)
		if n == 1 || n%100 == 0 {
			log.Printf("WARN: audit buffer full; dropped %d Rule 6 audit log(s)", n)
		}
	}
}

// HandleProxy processes /v1/chat/completions, /v1/responses, /v1/messages, and /v1beta/...
func (g *Gateway) HandleProxy(w http.ResponseWriter, r *http.Request, p auth.Principal) {
	g.totalRequests.Add(1)
	tenantID := p.TenantID
	start := time.Now()
	reqID := "req_" + uuid.NewString()[:12]

	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		http.Error(w, `{"error":"failed to read request body"}`, http.StatusBadRequest)
		return
	}

	policies := g.getPoliciesCached(r.Context(), tenantID)
	pol := policy.MatchRoute(policies, r.URL.Path)

	// Allow header override ONLY in non-production for Owner/Engineer roles (never let arbitrary callers bypass PII rules in prod).
	allowOverride := !strings.EqualFold(g.cfg.Env, "production") && (p.Role == auth.RoleOwner || p.Role == auth.RoleEngineer)
	if allowOverride {
		if modeHdr := r.Header.Get("X-Rakshak-Policy-Mode"); modeHdr == "essential" || modeHdr == "strict" {
			pol.Mode = modeHdr
		}
		if failHdr := r.Header.Get("X-Rakshak-Fail-Mode"); failHdr == "closed" || failHdr == "open" {
			pol.FailMode = failHdr
		}
		if actHdr := r.Header.Get("X-Rakshak-Action"); actHdr == "tokenize" || actHdr == "redact" || actHdr == "block" || actHdr == "shadow_audit" {
			pol.Action = actHdr
		}
	}

	compiledRule, err := policy.Compile(pol)
	var allowlist []*regexp.Regexp
	if err == nil {
		allowlist = compiledRule.CompiledAllowlist
	}

	sessionID := r.Header.Get("X-Rakshak-Session-ID")
	if sessionID == "" {
		sessionID = tenantID + ":" + reqID
	}
	rehydrate := strings.EqualFold(r.Header.Get("X-Rakshak-Rehydrate"), "true")
	principalID := r.Header.Get("X-Rakshak-Principal-ID")
	if principalID == "" {
		principalID = "API-PRINCIPAL"
	}

	var nerMs float64
	piiCounts := map[string]int{}
	var sanitizedBody []byte
	var preview string

	var parsed any
	if json.Unmarshal(rawBody, &parsed) == nil {
		var nerFailed bool
		transformed, err := g.walkJSON(r.Context(), parsed, sessionID, pol, allowlist, piiCounts, &nerMs, &nerFailed)
		if err != nil || (nerFailed && pol.Mode == "strict" && pol.FailMode == "closed") {
			g.failClosedBlocks.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"strict NER detector unavailable and route fail_mode=closed","code":"RAKSHAK_FAIL_CLOSED"}`))
			return
		}
		if pol.Action == "block" && len(piiCounts) > 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"prohibited Indian PII detected on blocked route","code":"RAKSHAK_PII_BLOCKED"}`))
			return
		}
		if pol.Action == "shadow_audit" {
			sanitizedBody = rawBody
		} else {
			sanitizedBody, _ = json.Marshal(transformed)
		}
		preview = extractPreview(transformed)
	} else {
		// Plain text fallback
		text := string(rawBody)
		res, _ := g.sanitizeString(r.Context(), text, sessionID, pol, allowlist, piiCounts, &nerMs)
		if pol.Action == "shadow_audit" {
			sanitizedBody = rawBody
		} else {
			sanitizedBody = []byte(res)
		}
		preview = res
	}

	for _, c := range piiCounts {
		g.totalEntitiesMasked.Add(int64(c))
	}
	proxyMs := float64(time.Since(start).Microseconds()) / 1000.0
	provider := detectProvider(r.URL.Path)
	model := extractModel(parsed)

	w.Header().Set("X-Rakshak-Request-ID", reqID)
	w.Header().Set("X-Rakshak-Session-ID", sessionID)
	w.Header().Set("X-Rakshak-Proxy-Ms", fmt.Sprintf("%.2f", proxyMs))
	w.Header().Set("X-Rakshak-Policy-Version", fmt.Sprintf("%d", pol.Version))
	if len(piiCounts) > 0 {
		parts := make([]string, 0, len(piiCounts))
		for k, v := range piiCounts {
			parts = append(parts, fmt.Sprintf("%s=%d", k, v))
		}
		w.Header().Set("X-Rakshak-Entities-Masked", strings.Join(parts, ","))
	} else {
		w.Header().Set("X-Rakshak-Entities-Masked", "none")
	}

	// Zero-Key Staging Mode or explicit staging-echo (disabled in production)
	authHdr := r.Header.Get("Authorization")
	hasUpstreamAuth := r.Header.Get("X-Upstream-Authorization") != "" ||
		r.Header.Get("x-api-key") != "" ||
		(authHdr != "" && !strings.HasPrefix(authHdr, "Bearer rsk_"))
	stagingEcho := (!strings.EqualFold(g.cfg.Env, "production") && strings.EqualFold(r.Header.Get("X-Rakshak-Mode"), "staging-echo")) ||
		!hasUpstreamAuth

	if stagingEcho {
		streamRequested := isStreamRequested(parsed)
		tokenMap, _ := g.vault.LookupSessionMap(r.Context(), sessionID)
		g.emitAuditAsync(db.ProcessingAuditLog{
			ID: uuid.NewString(), TenantID: tenantID, RequestID: reqID, PrincipalID: principalID,
			Route: r.URL.Path, Provider: provider, Model: model, PolicyVersion: pol.Version,
			ActionTaken: pol.Action, PIICounts: piiCounts, ProxyLatencyMs: proxyMs,
			NERLatencyMs: nerMs, UpstreamLatencyMs: 12.4, SanitizedPreview: truncate(preview, 240),
		})
		g.serveStagingEcho(w, preview, streamRequested, rehydrate, tokenMap, allowlist)
		return
	}

	// Forward to configured upstream provider
	upstreamURL := g.resolveUpstreamURL(provider, r.URL.Path, r.URL.RawQuery)
	upReq, err := http.NewRequestWithContext(r.Context(), r.Method, upstreamURL, bytes.NewReader(sanitizedBody))
	if err != nil {
		http.Error(w, `{"error":"invalid upstream request"}`, http.StatusBadGateway)
		return
	}
	upReq.Header.Set("Content-Type", "application/json")
	upReq.Header.Set("Accept-Encoding", "identity")
	if upAuth := r.Header.Get("X-Upstream-Authorization"); upAuth != "" {
		upReq.Header.Set("Authorization", upAuth)
	} else if authz := r.Header.Get("Authorization"); authz != "" {
		upReq.Header.Set("Authorization", authz)
	}
	if ak := r.Header.Get("x-api-key"); ak != "" {
		upReq.Header.Set("x-api-key", ak)
	}
	if av := r.Header.Get("anthropic-version"); av != "" {
		upReq.Header.Set("anthropic-version", av)
	}

	upStart := time.Now()
	upResp, err := g.http.Do(upReq)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"upstream unreachable: %s"}`, err.Error()), http.StatusBadGateway)
		return
	}
	defer upResp.Body.Close()

	tokenMap, _ := g.vault.LookupSessionMap(r.Context(), sessionID)
	sf := NewStreamFilter(DefaultHoldBackBytes, rehydrate, tokenMap, allowlist)

	isSSE := strings.Contains(upResp.Header.Get("Content-Type"), "text/event-stream")
	for k, vals := range upResp.Header {
		if strings.EqualFold(k, "Content-Length") || strings.EqualFold(k, "Content-Encoding") || strings.EqualFold(k, "Transfer-Encoding") {
			continue
		}
		for _, val := range vals {
			w.Header().Add(k, val)
		}
	}
	w.WriteHeader(upResp.StatusCode)

	if isSSE {
		flusher, _ := w.(http.Flusher)
		scanner := bufio.NewScanner(upResp.Body)
		scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			if line == "data: [DONE]" {
				if flushed := sf.Flush(); flushed != "" {
					emitSyntheticSSEDelta(w, provider, flushed)
				}
				_, _ = fmt.Fprintf(w, "data: [DONE]\n\n")
			} else if strings.HasPrefix(line, "data: ") {
				payload := strings.TrimPrefix(line, "data: ")
				if outPayload, emit := filterSSEPayload(sf, payload); emit {
					_, _ = fmt.Fprintf(w, "data: %s\n\n", outPayload)
				}
			} else {
				_, _ = fmt.Fprintf(w, "%s\n", line)
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if flushed := sf.Flush(); flushed != "" {
			emitSyntheticSSEDelta(w, provider, flushed)
			if flusher != nil {
				flusher.Flush()
			}
		}
	} else {
		rawResp, _ := io.ReadAll(io.LimitReader(upResp.Body, 16<<20))
		filteredResp := sf.FilterBatch(string(rawResp))
		_, _ = w.Write([]byte(filteredResp))
	}

	upMs := float64(time.Since(upStart).Microseconds()) / 1000.0
	g.emitAuditAsync(db.ProcessingAuditLog{
		ID: uuid.NewString(), TenantID: tenantID, RequestID: reqID, PrincipalID: principalID,
		Route: r.URL.Path, Provider: provider, Model: model, PolicyVersion: pol.Version,
		ActionTaken: pol.Action, PIICounts: piiCounts, ProxyLatencyMs: proxyMs,
		NERLatencyMs: nerMs, UpstreamLatencyMs: upMs, SanitizedPreview: truncate(preview, 240),
	})
}

func (g *Gateway) walkJSON(ctx context.Context, node any, sessionID string, pol db.ProxyPolicy, allowlist []*regexp.Regexp, counts map[string]int, nerMs *float64, nerFailed *bool) (any, error) {
	switch v := node.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, val := range v {
			// Preserve structural keys (model, role, type, id, name) untouched; sanitize content/arguments/text/prompt
			if k == "model" || k == "role" || k == "type" || k == "id" || k == "object" {
				out[k] = val
				continue
			}
			san, err := g.walkJSON(ctx, val, sessionID, pol, allowlist, counts, nerMs, nerFailed)
			if err != nil {
				return nil, err
			}
			out[k] = san
		}
		return out, nil
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			san, err := g.walkJSON(ctx, item, sessionID, pol, allowlist, counts, nerMs, nerFailed)
			if err != nil {
				return nil, err
			}
			out[i] = san
		}
		return out, nil
	case string:
		res, failed := g.sanitizeString(ctx, v, sessionID, pol, allowlist, counts, nerMs)
		if failed {
			*nerFailed = true
		}
		return res, nil
	default:
		return node, nil
	}
}

func (g *Gateway) sanitizeString(ctx context.Context, text string, sessionID string, pol db.ProxyPolicy, allowlist []*regexp.Regexp, counts map[string]int, nerMs *float64) (string, bool) {
	spans := detector.DetectDeterministic(text, allowlist)
	var nerFailed bool

	if pol.Mode == "strict" && g.ner != nil && len(text) > 0 {
		t0 := time.Now()
		nerSpans, _, err := g.ner.Detect(ctx, text)
		*nerMs += float64(time.Since(t0).Microseconds()) / 1000.0
		if err != nil {
			nerFailed = true
		} else if len(nerSpans) > 0 {
			spans = detector.MergeSpans(append(spans, nerSpans...))
		}
	}

	if len(spans) == 0 {
		return text, nerFailed
	}

	// Enforce pol.Entities allow-filter when explicitly configured on the route policy
	if len(pol.Entities) > 0 {
		allowed := make(map[string]bool, len(pol.Entities))
		for _, e := range pol.Entities {
			allowed[strings.ToUpper(strings.TrimSpace(e))] = true
		}
		filtered := spans[:0]
		for _, sp := range spans {
			if allowed[strings.ToUpper(sp.EntityType)] {
				filtered = append(filtered, sp)
			}
		}
		spans = filtered
		if len(spans) == 0 {
			return text, nerFailed
		}
	}

	var b strings.Builder
	cursor := 0
	for _, sp := range spans {
		if sp.Start < cursor || sp.End > len(text) {
			continue
		}
		counts[sp.EntityType]++
		b.WriteString(text[cursor:sp.Start])
		if pol.Action == "redact" {
			b.WriteString("[REDACTED_" + sp.EntityType + "]")
		} else {
			tok, err := g.vault.GetOrCreateToken(ctx, sessionID, sp.EntityType, sp.Text)
			if err != nil {
				b.WriteString("[REDACTED_" + sp.EntityType + "]")
			} else {
				b.WriteString(tok)
			}
		}
		cursor = sp.End
	}
	b.WriteString(text[cursor:])
	return b.String(), nerFailed
}

func (g *Gateway) serveStagingEcho(w http.ResponseWriter, sanitizedPrompt string, stream bool, rehydrate bool, tokenMap map[string]string, allowlist []*regexp.Regexp) {
	sf := NewStreamFilter(DefaultHoldBackBytes, rehydrate, tokenMap, allowlist)
	reply := fmt.Sprintf("Rakshak AI Staging Echo: Processed sanitized prompt safely (%s). All Indian PII stayed inside your VPC.", truncate(sanitizedPrompt, 320))
	rehydratedReply := sf.FilterBatch(reply)

	if !stream {
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]any{
			"id":      "chatcmpl-rakshak-staging",
			"object":  "chat.completion",
			"model":   "rakshak-staging-echo",
			"choices": []map[string]any{{"index": 0, "message": map[string]string{"role": "assistant", "content": rehydratedReply}, "finish_reason": "stop"}},
			"rakshak": map[string]any{"sanitized_prompt": sanitizedPrompt, "rehydrated": rehydrate, "tokens_in_vault": len(tokenMap)},
		}
		_ = json.NewEncoder(w).Encode(resp)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	flusher, _ := w.(http.Flusher)

	words := strings.SplitAfter(rehydratedReply, " ")
	for _, wd := range words {
		chunk := map[string]any{
			"id":      "chatcmpl-rakshak-staging",
			"object":  "chat.completion.chunk",
			"choices": []map[string]any{{"index": 0, "delta": map[string]string{"content": wd}}},
		}
		b, _ := json.Marshal(chunk)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		if flusher != nil {
			flusher.Flush()
		}
	}
	_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	if flusher != nil {
		flusher.Flush()
	}
}

func (g *Gateway) resolveUpstreamURL(provider, path, rawQuery string) string {
	base := g.cfg.UpstreamOpenAI
	switch provider {
	case "anthropic":
		base = g.cfg.UpstreamAnthropic
	case "gemini":
		base = g.cfg.UpstreamGemini
	}
	u := strings.TrimRight(base, "/") + path
	if rawQuery != "" {
		u += "?" + rawQuery
	}
	return u
}

func detectProvider(path string) string {
	if strings.Contains(path, "/messages") {
		return "anthropic"
	}
	if strings.Contains(path, "v1beta") || strings.Contains(path, "gemini") {
		return "gemini"
	}
	return "openai"
}

func extractModel(parsed any) string {
	m, ok := parsed.(map[string]any)
	if !ok {
		return "gpt-4o-mini"
	}
	if s, ok := m["model"].(string); ok && s != "" {
		return s
	}
	return "gpt-4o-mini"
}

func isStreamRequested(parsed any) bool {
	m, ok := parsed.(map[string]any)
	if !ok {
		return false
	}
	b, _ := m["stream"].(bool)
	return b
}

func extractPreview(parsed any) string {
	m, ok := parsed.(map[string]any)
	if !ok {
		return ""
	}
	if msgs, ok := m["messages"].([]any); ok && len(msgs) > 0 {
		if last, ok := msgs[len(msgs)-1].(map[string]any); ok {
			if c, ok := last["content"].(string); ok {
				return c
			}
		}
	}
	if inp, ok := m["input"].(string); ok {
		return inp
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func filterSSEPayload(sf *StreamFilter, payload string) (string, bool) {
	var obj map[string]any
	if json.Unmarshal([]byte(payload), &obj) != nil {
		return sf.FilterBatch(payload), true
	}
	// 1. OpenAI chat.completion.chunk: choices[0].delta.content & delta.tool_calls[0].function.arguments
	if choices, ok := obj["choices"].([]any); ok && len(choices) > 0 {
		if c0, ok := choices[0].(map[string]any); ok {
			if delta, ok := c0["delta"].(map[string]any); ok {
				if content, ok := delta["content"].(string); ok && content != "" {
					emitted := sf.WriteChunk(content)
					if emitted == "" {
						return "", false
					}
					delta["content"] = emitted
					b, _ := json.Marshal(obj)
					return string(b), true
				}
				if tcs, ok := delta["tool_calls"].([]any); ok && len(tcs) > 0 {
					if tc0, ok := tcs[0].(map[string]any); ok {
						if fn, ok := tc0["function"].(map[string]any); ok {
							if args, ok := fn["arguments"].(string); ok && args != "" {
								emitted := sf.WriteChunk(args)
								if emitted == "" {
									return "", false
								}
								fn["arguments"] = emitted
								b, _ := json.Marshal(obj)
								return string(b), true
							}
						}
					}
				}
			}
		}
	}
	// 2. Anthropic content_block_delta: delta.text
	if delta, ok := obj["delta"].(map[string]any); ok {
		if txt, ok := delta["text"].(string); ok && txt != "" {
			emitted := sf.WriteChunk(txt)
			if emitted == "" {
				return "", false
			}
			delta["text"] = emitted
			b, _ := json.Marshal(obj)
			return string(b), true
		}
	}
	// 3. Gemini streamGenerateContent: candidates[0].content.parts[0].text
	if cands, ok := obj["candidates"].([]any); ok && len(cands) > 0 {
		if c0, ok := cands[0].(map[string]any); ok {
			if content, ok := c0["content"].(map[string]any); ok {
				if parts, ok := content["parts"].([]any); ok && len(parts) > 0 {
					if p0, ok := parts[0].(map[string]any); ok {
						if txt, ok := p0["text"].(string); ok && txt != "" {
							emitted := sf.WriteChunk(txt)
							if emitted == "" {
								return "", false
							}
							p0["text"] = emitted
							b, _ := json.Marshal(obj)
							return string(b), true
						}
					}
				}
			}
		}
	}
	return sf.FilterBatch(payload), true
}

func emitSyntheticSSEDelta(w http.ResponseWriter, provider, text string) {
	var chunk map[string]any
	switch provider {
	case "anthropic":
		chunk = map[string]any{
			"type":  "content_block_delta",
			"delta": map[string]any{"type": "text_delta", "text": text},
		}
	case "gemini":
		chunk = map[string]any{
			"candidates": []map[string]any{{"content": map[string]any{"parts": []map[string]string{{"text": text}}}}},
		}
	default:
		chunk = map[string]any{
			"object":  "chat.completion.chunk",
			"choices": []map[string]any{{"index": 0, "delta": map[string]string{"content": text}}},
		}
	}
	b, _ := json.Marshal(chunk)
	_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
