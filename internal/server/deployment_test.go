package server

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestOllamaLocalConfiguration(t *testing.T) {
 t.Setenv("GROQ_API_KEY","")
 t.Setenv("OPENROUTER_API_KEY","")
 t.Setenv("GEMINI_API_KEY","")
 t.Setenv("OLLAMA_BASE_URL","http://127.0.0.1:11434")
 t.Setenv("OLLAMA_MODEL","qwen2.5:3b")
 got:=configured()
 if len(got)!=1 || got[0].Name!="Ollama" || got[0].Key!="" || got[0].Model!="qwen2.5:3b" || got[0].Endpoint!="http://127.0.0.1:11434/v1/chat/completions" {t.Fatalf("invalid Ollama configuration: %+v",got)}
}
func TestOllamaRejectsInsecureRemoteEndpoint(t *testing.T) {
 t.Setenv("GROQ_API_KEY","");t.Setenv("OPENROUTER_API_KEY","");t.Setenv("GEMINI_API_KEY","")
 t.Setenv("OLLAMA_BASE_URL","http://example.org:11434")
 if got:=configured();len(got)!=0 {t.Fatalf("insecure remote endpoint unexpectedly enabled: %+v",got)}
}
func TestUnauthenticatedRemoteBindRejected(t *testing.T) {
 t.Setenv("NEXUSFORGE_ACCESS_TOKEN","")
 if err:=Listen("0.0.0.0:8099");err==nil || !strings.Contains(err.Error(),"mandatory") {t.Fatalf("expected missing-token failure, got %v",err)}
}
func TestFreeRouteHunterConfigurationFailsClosed(t *testing.T) {
 t.Setenv("GROQ_API_KEY", "direct-key")
 for _, tc := range []struct{ base, key string; valid bool }{
  {"http://127.0.0.1:8787/v1", "router-key", true},
  {"https://router.example/v1/", "router-key", true},
  {"http://router.example/v1", "router-key", false},
  {"http://127.0.0.1:8787/v1", "", false},
  {"https://user:pass@router.example/v1", "router-key", false},
  {"https://router.example/v1?query=1", "router-key", false},
  {"https://router.example/other", "router-key", false},
 } {
  t.Setenv("FREE_ROUTE_HUNTER_API_BASE", tc.base)
  t.Setenv("MASTER_ROUTER_KEY", tc.key)
  got := configured()
  if !tc.valid && len(got) != 0 { t.Fatalf("invalid config must not fall back to direct providers: %s", tc.base) }
  if tc.valid && (len(got) != 1 || got[0].Name != "Free Route Hunter" || got[0].Model != "free" || got[0].Key != tc.key) { t.Fatalf("unexpected router config: %s", tc.base) }
 }
}

func TestFreeRouteHunterChatUsesFreeOnly(t *testing.T) {
 upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer router-key" || r.Header.Get("X-Route-Hunter-Free-Only") != "1" { t.Error("incorrect router request") }
  var payload struct { Model string `json:"model"` }
  if err:=json.NewDecoder(r.Body).Decode(&payload); err!=nil || payload.Model!="free" { t.Error("router must use free model") }
  _,_ = w.Write([]byte(`{"choices":[{"message":{"content":"free works"}}]}`))
 }))
 defer upstream.Close()
 t.Setenv("FREE_ROUTE_HUNTER_API_BASE",upstream.URL+"/v1")
 t.Setenv("MASTER_ROUTER_KEY","router-key")
 result,err:= (Router{Providers:configured()}).Chat(context.Background(),[]Message{{Role:"user",Content:"hi"}})
 if err!=nil || result.Content!="free works" { t.Fatalf("unexpected router result: %+v %v",result,err) }
}

func TestProviderRedirectDoesNotForwardCredentials(t *testing.T) {
 called:=false
 target:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ called=true }))
 defer target.Close()
 redirect:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ http.Redirect(w,r,target.URL,http.StatusTemporaryRedirect) }))
 defer redirect.Close()
 _,err:=(Router{Providers:[]Provider{{Name:"Free Route Hunter",Model:"free",Endpoint:redirect.URL,Key:"router-key"}}}).Chat(context.Background(),[]Message{{Role:"user",Content:"hi"}})
 if err==nil || called { t.Fatal("redirect must not be followed") }
}

func TestOllamaChatWithoutBearerToken(t *testing.T) {
 upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!="" {t.Error("unexpected bearer token")}
  w.Header().Set("Content-Type","application/json")
  _,_ = w.Write([]byte(`{"choices":[{"message":{"content":"local works"}}]}`))
 }))
 defer upstream.Close()
 router:=Router{Providers:[]Provider{{Name:"Ollama",Model:"test",Endpoint:upstream.URL}}}
 res,err:=router.Chat(context.Background(),[]Message{{Role:"user",Content:"hi"}})
 if err!=nil || res.Content!="local works" {t.Fatalf("unexpected response: %+v %v",res,err)}
}
