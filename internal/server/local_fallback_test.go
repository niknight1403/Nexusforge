package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestChatFallsBackFromBlankProviderResponse(t *testing.T) {
	var firstCalls, localCalls atomic.Int32
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		firstCalls.Add(1)
		if r.Header.Get("Authorization") != "Bearer fixture-primary" {
			t.Error("test primary did not receive its own test credential")
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"\t \n"}}]}`))
	}))
	defer first.Close()
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		localCalls.Add(1)
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" ||
			r.Header.Get("Authorization") != "" || r.Header.Get("X-NexusForge-Token") != "" {
			t.Error("wrong local route or unexpected credentials")
		}
		var request struct {
			Model    string
			Messages []Message
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil ||
			request.Model != "loopback-fixture" || len(request.Messages) != 1 ||
			request.Messages[0] != (Message{Role: "user", Content: "Test der Ausweichroute"}) {
			t.Error("configured model or chat payload did not reach the local service")
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Antwort vom lokalen Testdienst"}}]}`))
	}))
	defer local.Close()
	api := &API{Token: "fixture-client", Router: Router{
		Providers: []Provider{
			{Name: "Primary fixture", Model: "primary-fixture", Endpoint: first.URL, Key: "fixture-primary"},
			{Name: "Ollama", Model: "loopback-fixture", Endpoint: local.URL + "/v1/chat/completions"},
		},
		Client: &http.Client{Timeout: 2 * time.Second},
	}}
	request := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(`{"messages":[{"role":"user","content":"Test der Ausweichroute"}]}`))
	request.Header.Set("X-NexusForge-Token", "fixture-client")
	response := httptest.NewRecorder()
	api.Handler().ServeHTTP(response, request)
	var result ChatResponse
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &result) != nil ||
		result != (ChatResponse{Provider: "Ollama", Model: "loopback-fixture", Content: "Antwort vom lokalen Testdienst"}) ||
		firstCalls.Load() != 1 || localCalls.Load() != 1 {
		t.Fatalf("local fallback did not answer exactly once (%d, %d/%d calls)", response.Code, firstCalls.Load(), localCalls.Load())
	}
}

func TestLocalFallbackRejectsOversizeProviderResponse(t *testing.T) {
	const reply = `{"choices":[{"message":{"content":"first response"}}]}`
	for _, tc := range []struct {
		name     string
		size     int
		provider string
	}{
		{name: "exact limit", size: 1 << 20, provider: "first"},
		{name: "one byte too many", size: (1 << 20) + 1, provider: "local"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var localCalls atomic.Int32
			first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, reply+strings.Repeat(" ", tc.size-len(reply)))
			}))
			defer first.Close()
			local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				localCalls.Add(1)
				_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"local response"}}]}`)
			}))
			defer local.Close()
			router := Router{Providers: []Provider{{Name: "first", Endpoint: first.URL}, {Name: "local", Endpoint: local.URL}}, Client: &http.Client{Timeout: 2 * time.Second}}
			got, err := router.Chat(context.Background(), []Message{{Role: "user", Content: "bounded response"}})
			if err != nil || got.Provider != tc.provider {
				t.Fatalf("expected %s, got route %s, error %v", tc.provider, got.Provider, err)
			}
			wantCalls := int32(0)
			if tc.provider == "local" {
				wantCalls = 1
			}
			if localCalls.Load() != wantCalls {
				t.Fatalf("unexpected local request count: %d", localCalls.Load())
			}
		})
	}
}

func TestCancellationPreventsAnotherProviderCall(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	visits := 0
	client := &http.Client{Transport: roadmapTransport(func(r *http.Request) (*http.Response, error) {
		visits++
		if visits == 1 {
			cancel()
		}
		return nil, r.Context().Err()
	})}
	router := Router{Client: client, Providers: []Provider{
		{Name: "first", Endpoint: "http://127.0.0.1:1"},
		{Name: "must not run", Endpoint: "http://127.0.0.1:2"},
	}}
	_, err := router.Chat(ctx, []Message{{Role: "user", Content: "cancellation test"}})
	if !errors.Is(err, context.Canceled) || visits != 1 {
		t.Fatalf("expected one attempt and cancellation; got %d attempts, error %v", visits, err)
	}
}

func TestChatRequiresOneFullDocumentBeforeProviderCall(t *testing.T) {
	const valid = `{"messages":[{"role":"user","content":"one document"}]}`
	for _, tc := range []struct {
		name, suffix    string
		code, wantCalls int
	}{
		{name: "trailing whitespace", suffix: " \r\n\t", code: 200, wantCalls: 1},
		{name: "second JSON value", suffix: " {}", code: 400},
		{name: "non JSON suffix", suffix: " broken", code: 400},
		{name: "body larger than limit", suffix: strings.Repeat(" ", 64<<10), code: 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			transport := roadmapTransport(func(*http.Request) (*http.Response, error) {
				calls++
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"accepted"}}]}`))}, nil
			})
			api := &API{Token: "fixture-header", Router: Router{Client: &http.Client{Transport: transport}, Providers: []Provider{{Name: "fixture", Endpoint: "http://127.0.0.1:1"}}}}
			req := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(valid+tc.suffix))
			req.Header.Set("X-NexusForge-Token", "fixture-header")
			out := httptest.NewRecorder()
			api.Handler().ServeHTTP(out, req)
			if out.Code != tc.code || calls != tc.wantCalls {
				t.Fatalf("unexpected status/route count: %d / %d", out.Code, calls)
			}
		})
	}
}

func TestProtectedResponsesAreNotCacheable(t *testing.T) {
	api := &API{Token: "fixture-header"}
	for _, tc := range []struct {
		path, method, token string
		status              int
	}{
		{"/api/providers", http.MethodGet, "fixture-header", http.StatusOK},
		{"/api/providers", http.MethodGet, "", http.StatusUnauthorized},
		{"/api/chat", http.MethodPost, "fixture-header", http.StatusBadRequest},
		{"/api/chat", http.MethodPost, "", http.StatusUnauthorized},
		{"/api/ecosystem/roadmap", http.MethodGet, "", http.StatusUnauthorized},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Header.Set("X-NexusForge-Token", tc.token)
		w := httptest.NewRecorder()
		api.Handler().ServeHTTP(w, r)
		if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s %s: got status %d, cache policy %q", tc.method, tc.path, w.Code, w.Header().Get("Cache-Control"))
		}
	}
}
