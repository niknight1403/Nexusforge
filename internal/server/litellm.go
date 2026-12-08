package server

import (
	"bufio"
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	gatewayTimeout       = 50 * time.Second
	gatewayRequestBytes  = 128 << 10
	gatewayResponseBytes = 8 << 20
)

type liteGateway struct {
	provider Provider
	client   *http.Client
}

func liteAlias(s string) bool {
	switch s {
	case "fast-free", "coder-default", "reasoning-default", "local-fallback":
		return true
	default:
		return false
	}
}

func configuredLiteGateway(raw, key, alias string, allowRemote bool) *liteGateway {
	// No config value is logged or echoed back to an HTTP caller.
	if key == "" || strings.IndexFunc(key, func(r rune) bool { return r < 33 || r > 126 }) >= 0 || !liteAlias(alias) ||
		strings.ContainsAny(raw, "%?#\\\t\r\n ") {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Path != "/v1" && u.Path != "/v1/") {
		return nil
	}
	host := u.Hostname()
	internal := isLoopback(host) || strings.EqualFold(u.Host, "litellm:4000")
	if (u.Scheme != "https" && u.Scheme != "http") || (!internal && (u.Scheme != "https" || !allowRemote)) {
		return nil
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if internal {
		transport.Proxy = nil
	}
	u.Path = "/v1/chat/completions"
	return &liteGateway{provider: Provider{Name: "LiteLLM", Model: alias, Endpoint: u.String(), Key: key},
		client: &http.Client{Transport: transport, Timeout: gatewayTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func gatewayError(w http.ResponseWriter, status int, message, kind string) {
	reply(w, status, map[string]any{"error": map[string]string{"message": message, "type": kind}})
}

func (a *API) gatewayChat(w http.ResponseWriter, r *http.Request) {
	// The OpenAI-shaped endpoint supports the SDK's bearer header and the
	// app's own auth header. Never accept anonymous requests, or allow one
	// presented credential to override another.
	appKey := r.Header.Get("X-NexusForge-Token")
	if auth := r.Header.Get("Authorization"); auth != "" {
		scheme, bearer, ok := strings.Cut(auth, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || bearer == "" ||
			(appKey != "" && subtle.ConstantTimeCompare([]byte(appKey), []byte(bearer)) != 1) {
			appKey = ""
		} else {
			appKey = bearer
		}
	}
	if a.Token == "" || subtle.ConstantTimeCompare([]byte(appKey), []byte(a.Token)) != 1 {
		w.Header().Set("WWW-Authenticate", "Bearer")
		gatewayError(w, http.StatusUnauthorized, "Invalid server access token", "authentication_error")
		return
	}
	if a.gateway == nil {
		gatewayError(w, http.StatusServiceUnavailable, "Model gateway unavailable", "service_unavailable")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, gatewayRequestBytes)
	defer r.Body.Close()
	var fields map[string]json.RawMessage
	dec := json.NewDecoder(r.Body)
	if dec.Decode(&fields) != nil || fields == nil || dec.Decode(new(any)) != io.EOF {
		gatewayError(w, http.StatusBadRequest, "Invalid chat request", "invalid_request_error")
		return
	}
	for field := range fields {
		switch field {
		case "model", "messages", "tools", "tool_choice", "parallel_tool_calls", "response_format", "stream", "stream_options", "max_tokens", "temperature", "top_p", "stop", "seed":
		default:
			gatewayError(w, http.StatusBadRequest, "Unsupported chat field", "invalid_request_error")
			return
		}
	}
	var model string
	if raw, ok := fields["model"]; ok {
		if json.Unmarshal(raw, &model) != nil || !liteAlias(model) {
			gatewayError(w, http.StatusBadRequest, "Unknown model alias", "invalid_request_error")
			return
		}
	} else {
		fields["model"], _ = json.Marshal(a.gateway.provider.Model)
	}
	var messages []map[string]json.RawMessage
	if json.Unmarshal(fields["messages"], &messages) != nil || len(messages) == 0 || len(messages) > 30 {
		gatewayError(w, http.StatusBadRequest, "Invalid messages", "invalid_request_error")
		return
	}
	for _, m := range messages {
		var role string
		if json.Unmarshal(m["role"], &role) != nil || (role != "user" && role != "assistant" && role != "system" && role != "developer" && role != "tool") {
			gatewayError(w, http.StatusBadRequest, "Invalid message role", "invalid_request_error")
			return
		}
		// Multimodal URLs can trigger provider-side downloads; this endpoint is for text and function calls.
		if raw, ok := m["content"]; ok && !bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			var plain string
			if json.Unmarshal(raw, &plain) != nil {
				gatewayError(w, http.StatusBadRequest, "Only text content is supported", "invalid_request_error")
				return
			}
		}
		for field := range m {
			switch field {
			case "role", "content", "name", "tool_calls", "tool_call_id":
			default:
				gatewayError(w, http.StatusBadRequest, "Unsupported message field", "invalid_request_error")
				return
			}
		}
	}
	// Only client-side function schemas are passed through. Provider-managed
	// search, remote MCP servers and other executable tool types are not exposed.
	if raw, ok := fields["tools"]; ok {
		var tools []map[string]json.RawMessage
		if json.Unmarshal(raw, &tools) != nil || len(tools) == 0 || len(tools) > 32 {
			gatewayError(w, http.StatusBadRequest, "Invalid tools", "invalid_request_error")
			return
		}
		for _, tool := range tools {
			var kind string
			var fn map[string]json.RawMessage
			if len(tool) != 2 || json.Unmarshal(tool["type"], &kind) != nil || kind != "function" ||
				json.Unmarshal(tool["function"], &fn) != nil || fn == nil {
				gatewayError(w, http.StatusBadRequest, "Only function tools are supported", "invalid_request_error")
				return
			}
			for field := range fn {
				switch field {
				case "name", "description", "parameters", "strict":
				default:
					gatewayError(w, http.StatusBadRequest, "Unsupported function tool field", "invalid_request_error")
					return
				}
			}
		}
	}
	var stream bool
	if raw, ok := fields["stream"]; ok && (json.Unmarshal(raw, &stream) != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null"))) {
		gatewayError(w, http.StatusBadRequest, "Invalid streaming option", "invalid_request_error")
		return
	}
	// Default and cap output length to avoid a caller choosing an unbounded upstream request.
	if raw, ok := fields["max_tokens"]; ok {
		var limit int
		if json.Unmarshal(raw, &limit) != nil || limit < 1 || limit > 4096 {
			gatewayError(w, http.StatusBadRequest, "Invalid output limit", "invalid_request_error")
			return
		}
	} else {
		fields["max_tokens"] = json.RawMessage("1024")
	}

	body, _ := json.Marshal(fields)
	ctx, cancel := context.WithTimeout(r.Context(), gatewayTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.gateway.provider.Endpoint, bytes.NewReader(body))
	if err != nil {
		gatewayError(w, http.StatusServiceUnavailable, "Model gateway unavailable", "service_unavailable")
		return
	}
	req.Header.Set("Authorization", "Bearer "+a.gateway.provider.Key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.gateway.client.Do(req)
	if err != nil {
		gatewayError(w, http.StatusServiceUnavailable, "Model gateway unavailable", "service_unavailable")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		switch resp.StatusCode {
		case http.StatusBadRequest, http.StatusUnprocessableEntity:
			gatewayError(w, http.StatusBadRequest, "Model rejected the chat request", "invalid_request_error")
		case http.StatusTooManyRequests:
			gatewayError(w, http.StatusTooManyRequests, "Model routes are rate limited", "rate_limit_error")
		default:
			gatewayError(w, http.StatusServiceUnavailable, "Model gateway unavailable", "service_unavailable")
		}
		return
	}

	media, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if stream {
		if media != "text/event-stream" {
			gatewayError(w, http.StatusBadGateway, "Invalid stream from model gateway", "invalid_upstream_response")
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)
		// Stop a stalled downstream writer as well as a stalled upstream reader.
		controller := http.NewResponseController(w)
		_ = controller.SetWriteDeadline(time.Now().Add(gatewayTimeout))
		defer controller.SetWriteDeadline(time.Time{})
		_ = controller.Flush()
		writeLiteStream(liteStreamWriter{w, controller}, resp.Body)
		return
	}
	result, err := io.ReadAll(io.LimitReader(resp.Body, gatewayResponseBytes+1))
	if media != "application/json" || err != nil || len(result) > gatewayResponseBytes || !validLiteCompletion(result) {
		gatewayError(w, http.StatusBadGateway, "Invalid response from model gateway", "invalid_upstream_response")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(result)
}

type liteStreamWriter struct {
	w          http.ResponseWriter
	controller *http.ResponseController
}

func (s liteStreamWriter) Write(p []byte) (int, error) {
	n, err := s.w.Write(p)
	if err == nil {
		err = s.controller.Flush()
	}
	return n, err
}

func validLiteCompletion(data []byte) bool {
	var response struct {
		Error   json.RawMessage   `json:"error"`
		Choices []json.RawMessage `json:"choices"`
	}
	return json.Unmarshal(data, &response) == nil && len(response.Error) == 0 && response.Choices != nil
}

// OpenAI chat streams consist of discrete JSON "data:" frames followed by
// [DONE]. Gate each frame before forwarding it, so upstream error text never
// enters the client's stream and truncated streams do not look successful.
func writeLiteStream(w io.Writer, body io.Reader) {
	const frameLimit = 1 << 20
	scanner := bufio.NewScanner(io.LimitReader(body, gatewayResponseBytes))
	scanner.Buffer(make([]byte, 8192), frameLimit)
	var frame []byte
	incomplete := []byte("event: error\ndata: {\"error\":{\"message\":\"Model stream interrupted\",\"type\":\"invalid_upstream_response\"}}\n\n")
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			if len(frame) == 0 {
				continue
			}
			done := bytes.Equal(frame, []byte("[DONE]"))
			if !done && !validLiteCompletion(frame) {
				break
			}
			payload := append([]byte("data: "), frame...)
			payload = append(payload, '\n', '\n')
			if _, err := w.Write(payload); err != nil || done {
				return
			}
			frame = frame[:0]
			continue
		}
		if line[0] == ':' {
			continue // Comments are not part of the OpenAI payload.
		}
		if !bytes.HasPrefix(line, []byte("data:")) {
			break
		}
		payload := bytes.TrimSpace(line[len("data:"):])
		if len(frame)+len(payload)+1 > frameLimit {
			break
		}
		if len(frame) != 0 {
			frame = append(frame, ' ')
		}
		frame = append(frame, payload...)
	}
	_, _ = w.Write(incomplete)
}
