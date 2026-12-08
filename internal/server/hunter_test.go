package server

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestCentralConfigExclusive(t *testing.T) {
 t.Setenv("FREE_ROUTE_HUNTER_BASE_URL","https://hunter.example.test/v1")
 t.Setenv("FREE_ROUTE_HUNTER_API_KEY","fixture-key")
 t.Setenv("GROQ_API_KEY","direct-key")
 p:=configured()
 if len(p)!=1 || p[0].Name!=hunterName || p[0].Model!="free" {t.Fatal("central route not exclusive")}
 t.Setenv("FREE_ROUTE_HUNTER_API_KEY","")
 if len(configured())!=0 {t.Fatal("partial central config allowed direct fallback")}
 t.Setenv("FREE_ROUTE_HUNTER_API_KEY","fixture-key")
 t.Setenv("FREE_ROUTE_HUNTER_BASE_URL","http://hunter.example.test/v1")
 if len(configured())!=0 {t.Fatal("unsafe central configuration")}
}

func TestCentralChatAndCapabilities(t *testing.T) {
 tier:="free"
 cost:="0"
 upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!="Bearer fixture-key" || r.Header.Get("X-Route-Hunter-Free-Only")!="1" {t.Error("missing free authentication headers")}
  if r.URL.Path=="/v1/capabilities" {
   w.Write([]byte(`{"schema_version":1,"policy":"STRICT_FREE_ONLY","revision":"`+strings.Repeat("a",64)+`","live_verified":false,"routes":[{"id":"api_test","kind":"api","cost":`+cost+`,"free_only":true,"execution":"cli_only"}]}`))
   return
  }
  var request map[string]any
  if json.NewDecoder(r.Body).Decode(&request)!=nil || request["model"]!="free" {t.Error("unexpected model")}
  w.Header().Set("X-Route-Hunter-Cost-Tier",tier)
  w.Header().Set("X-Route-Hunter-Stage","1")
  w.Write([]byte(`{"choices":[{"message":{"content":"OK"}}]}`))
 }));defer upstream.Close()
 t.Setenv("FREE_ROUTE_HUNTER_BASE_URL",upstream.URL+"/v1")
 t.Setenv("FREE_ROUTE_HUNTER_API_KEY","fixture-key")
 router:=Router{Providers:configured(),Client:upstream.Client()}
 if value:=router.Capabilities(context.Background());value.Status!="ready"||value.RouteCount!=1||value.LiveVerified {t.Fatalf("bad capability status: %+v",value)}
 cost="1e-400"
 if value:=router.Capabilities(context.Background());value.Status!="unavailable" {t.Fatal("nonzero cost accepted")}
 messages:=[]Message{{Role:"user",Content:"ping"}}
 if _,err:=router.Chat(context.Background(),messages);err!=nil {t.Fatal(err)}
 tier="prepaid_payg"
 if _,err:=router.Chat(context.Background(),messages);err==nil {t.Fatal("paid response accepted")}
 api:=&API{Token:"test-token",Router:router}
 w:=httptest.NewRecorder()
 api.Handler().ServeHTTP(w,httptest.NewRequest("GET","/api/hunter/capabilities",nil))
 if w.Code!=401 {t.Fatalf("unauthenticated capability status: %d",w.Code)}
}
