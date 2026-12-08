package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestLiteGatewayConfig(t *testing.T) {
	for _, tc := range []struct {
		url             string
		remote, allowed bool
	}{
		{"http://litellm:4000/v1", false, true},
		{"http://127.0.0.1:8081/v1/", false, true},
		{"http://[::1]:4000/v1", false, true},
		{"https://models.example.com/v1", true, true},
		{"https://models.example.com/v1", false, false},
		{"http://models.example.com/v1", true, false},
		{"http://litellm:4001/v1", false, false},
		{"http://litellm:4000.evil/v1", true, false},
		{"http://litellm:4000@outside.test/v1", true, false},
		{"http://localhost:4000/a/../v1", true, false},
		{"http://localhost:4000/v1?", true, false},
		{"http://localhost:4000/v1#", true, false},
		{"http://localhost:4000/%76%31", true, false},
	} {
		got := configuredLiteGateway(tc.url, "test-gateway-secret", "fast-free", tc.remote)
		if (got != nil) != tc.allowed {
			t.Errorf("%s configured=%t want %t", tc.url, got != nil, tc.allowed)
		}
		if got != nil && !strings.HasSuffix(got.provider.Endpoint, "/v1/chat/completions") {
			t.Error("wrong endpoint")
		}
	}
	if configuredLiteGateway("http://litellm:4000/v1", "", "fast-free", false) != nil ||
		configuredLiteGateway("http://litellm:4000/v1", "test-gateway-secret", "unlisted", false) != nil {
		t.Fatal("unconfigured credentials or unknown alias accepted")
	}
}

func TestLiteGatewayFailsClosed(t *testing.T) {
	for _, k := range []string{"LITELLM_BASE_URL", "LITELLM_MASTER_KEY", "LITELLM_MODEL_ALIAS", "OLLAMA_BASE_URL", "NEXUSFORGE_ALLOW_REMOTE_LLM"} {
		t.Setenv(k, "")
	}
	var legacyHits atomic.Int32
	legacy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		legacyHits.Add(1)
		fmt.Fprint(w, `{"choices":[{"message":{"content":"legacy"}}]}`)
	}))
	defer legacy.Close()
	t.Setenv("OLLAMA_BASE_URL", legacy.URL)
	send := func(h http.Handler) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(`{"messages":[{"role":"user","content":"hello"}]}`))
		req.Header.Set("X-NexusForge-Token", "test-app-token")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	t.Setenv("NEXUSFORGE_ACCESS_TOKEN", "test-app-token")
	if w := send(New().Handler()); w.Code != 200 || !strings.Contains(w.Body.String(), "legacy") || legacyHits.Load() != 1 {
		t.Fatal("legacy behavior was not preserved when gateway absent")
	}
	t.Setenv("LITELLM_BASE_URL", "http://not-allowed.test/v1")
	t.Setenv("LITELLM_MASTER_KEY", "test-gateway-secret")
	if w := send(New().Handler()); w.Code != 503 || legacyHits.Load() != 1 {
		t.Fatal("invalid gateway fell back to legacy")
	}
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, legacy.URL, http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()
	t.Setenv("LITELLM_BASE_URL", redirect.URL+"/v1")
	if w := send(New().Handler()); w.Code != 503 || legacyHits.Load() != 1 {
		t.Fatal("gateway followed a redirect or fell back to legacy")
	}
}

func TestLiteGatewayProtectedJSONToolsAndSSE(t *testing.T) {
	var seen atomic.Int32
	releaseStream := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen.Add(1)
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-gateway-secret" || r.Header.Get("X-NexusForge-Token") != "" {
			t.Error("upstream request credentials or URL incorrect")
			w.WriteHeader(500)
			return
		}
		var body struct {
			Model          string
			Tools          []map[string]any
			ResponseFormat map[string]any `json:"response_format"`
			Stream         bool
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			w.WriteHeader(500)
			return
		}
		switch body.Model {
		case "fast-free":
			if len(body.Tools) != 1 || body.Tools[0]["type"] != "function" || body.ResponseFormat["type"] != "json_object" {
				t.Error("missing tool or JSON-mode contract")
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"object":"chat.completion","choices":[{"message":{"tool_calls":[{"id":"call_1","type":"function","function":{"name":"weather","arguments":"{}"}}]}}]}`)
		case "coder-default":
			if !body.Stream {
				t.Error("stream option missing")
			}
			w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"chunk\"}}]}\n\n")
			w.(http.Flusher).Flush()
			select {
			case <-releaseStream:
			case <-time.After(5 * time.Second):
				t.Error("stream was buffered")
			}
			fmt.Fprint(w, "data: [DONE]\n\n")
		case "local-fallback":
			w.Header().Set("Location", "https://unrelated.test/never")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, "private-upstream-implementation-details")
		default:
			t.Error("unrecognized model")
			w.WriteHeader(500)
		}
	}))
	defer upstream.Close()
	t.Setenv("LITELLM_BASE_URL", upstream.URL+"/v1")
	t.Setenv("LITELLM_MASTER_KEY", "test-gateway-secret")
	t.Setenv("LITELLM_MODEL_ALIAS", "fast-free")
	t.Setenv("NEXUSFORGE_ACCESS_TOKEN", "test-app-token")
	app := httptest.NewServer(New().Handler())
	defer app.Close()
	send := func(token, body string) *http.Response {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, app.URL+"/api/llm/chat/completions", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if bearer, ok := strings.CutPrefix(token, "bearer:"); ok {
			req.Header.Set("Authorization", "Bearer "+bearer)
		} else {
			req.Header.Set("X-NexusForge-Token", token)
		}
		response, err := (&http.Client{Timeout: 7 * time.Second}).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return response
	}
	messages := `{"messages":[{"role":"user","content":"hello"}]`
	cases := []struct {
		token, body string
		status      int
	}{
		{"", messages + "}", 401},
		{"test-app-token", messages + `,"api_base":"https://unrelated.test"}`, 400},
		{"test-app-token", messages + `,"extra_body":{"api_key":"other"}}`, 400},
		{"test-app-token", messages + `,"model":"any-paid-model"}`, 400},
		{"test-app-token", messages + `,"tools":[{"type":"mcp","server_url":"https://unrelated.test"}]}`, 400},
		{"test-app-token", messages + `,"max_tokens":5000}`, 400},
	}
	for _, tc := range cases {
		r := send(tc.token, tc.body)
		r.Body.Close()
		if r.StatusCode != tc.status {
			t.Fatalf("status=%d want %d", r.StatusCode, tc.status)
		}
	}
	if seen.Load() != 0 {
		t.Fatal("rejected envelopes reached gateway")
	}
	r := send("bearer:test-app-token", messages+`,"tools":[{"type":"function","function":{"name":"weather"}}],"response_format":{"type":"json_object"}}`)
	data, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil || r.StatusCode != 200 || !strings.Contains(string(data), `"tool_calls"`) {
		t.Fatalf("wrong tool result, status %d", r.StatusCode)
	}
	r = send("test-app-token", messages+`,"model":"local-fallback"}`)
	data, err = io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil || r.StatusCode != 429 || strings.Contains(string(data), "private-upstream") || r.Header.Get("Location") != "" {
		t.Fatal("upstream error was not redacted")
	}
	r = send("test-app-token", messages+`,"model":"coder-default","stream":true}`)
	defer r.Body.Close()
	if r.StatusCode != 200 || r.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatal("SSE headers not preserved")
	}
	br := bufio.NewReader(r.Body)
	line, err := br.ReadString('\n')
	close(releaseStream)
	if err != nil || !strings.Contains(line, "chunk") {
		t.Fatal("first SSE event was not delivered")
	}
	remaining, err := io.ReadAll(br)
	if err != nil || !strings.Contains(string(remaining), "data: [DONE]") {
		t.Fatal("stream incomplete")
	}
	if seen.Load() != 3 {
		t.Fatal("unexpected forwarded request count")
	}
}

func TestLiteGatewayRejectsTokenlessServer(t *testing.T) {
	a := &API{gateway: configuredLiteGateway("http://litellm:4000/v1", "test-gateway-secret", "fast-free", false)}
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/llm/chat/completions", nil))
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
}

func TestLiteStreamDropsUpstreamErrorAndDoesNotInventDone(t *testing.T) {
	for _, suffix := range []string{
		"data: {\"error\":{\"message\":\"private-upstream-implementation-details\"}}\n\n",
		"",
		"data: {\"choices\":[{\"delta\":{\"content\":\"incomplete frame\"}}]}",
	} {
		var out strings.Builder
		writeLiteStream(&out, strings.NewReader(": comment with private-upstream-implementation-details\n\ndata: {\"choices\":[]}\n\n"+suffix))
		got := out.String()
		if !strings.Contains(got, "data: {\"choices\":[]}") || !strings.Contains(got, "event: error") ||
			strings.Contains(got, "private-upstream") || strings.Contains(got, "incomplete frame") || strings.Contains(got, "[DONE]") {
			t.Fatalf("unexpected stream output: %q", got)
		}
	}
	if validLiteCompletion([]byte(`{"error":{"message":"private-upstream-implementation-details"},"choices":[]}`)) {
		t.Fatal("upstream error disguised as success accepted")
	}
}
