package server

import (
 "bufio"
 "context"
 "encoding/json"
 "io"
 "net"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)

func TestEndpoints(t *testing.T) {
 api:=&API{Token:"test-token", Router:Router{Providers:nil}}
 h:=api.Handler()
 for _,tc:=range []struct{path,method,token,body string;want int}{
  {"/healthz","GET","", "",200},
  {"/api/ping","GET","","",401},
  {"/api/ping","GET","wrong-token","",401},
  {"/api/ping","GET","test-token","",200},
  {"/","GET","", "",200},
  {"/api/providers","GET","", "",401},
  {"/api/providers","GET","test-token","",200},
  {"/api/chat","POST","test-token",`{"messages":[]}`,400},
  {"/api/chat","POST","test-token",`{"messages":[{"role":"user","content":"hello"}]}`,503},
  {"/api/chat","POST","test-token",`{"messages":[{"role":"user","content":"hello"}]} garbage`,400},
  {"/api/chat","POST","test-token",`{"messages":[{"role":"user","content":"hello"}]} {"messages":[]}`,400},
 }{
  req:=httptest.NewRequest(tc.method,tc.path,strings.NewReader(tc.body));req.Header.Set("X-NexusForge-Token",tc.token)
  w:=httptest.NewRecorder();h.ServeHTTP(w,req)
  if w.Code!=tc.want {t.Errorf("%s %s: got %d want %d: %s",tc.method,tc.path,w.Code,tc.want,w.Body.String())}
 }
}
func TestRequestReadTimeoutClosesStalledBody(t *testing.T) {
 listener,err:=net.Listen("tcp","127.0.0.1:0"); if err!=nil { t.Fatal(err) }
 srv:=newHTTPServer((&API{Token:"fixture-token"}).Handler(),150*time.Millisecond)
 done:=make(chan error,1); go func(){done<-srv.Serve(listener)}()
 defer func(){_ = srv.Close(); <-done}()
 conn,err:=net.Dial("tcp",listener.Addr().String()); if err!=nil { t.Fatal(err) }; defer conn.Close()
 request:="POST /api/chat HTTP/1.1\r\nHost: localhost\r\nX-NexusForge-Token: fixture-token\r\nContent-Type: application/json\r\nContent-Length: 100\r\n\r\n{\"messages\":"
 if _,err:=io.WriteString(conn,request);err!=nil { t.Fatal(err) }
 if err:=conn.SetReadDeadline(time.Now().Add(2*time.Second));err!=nil { t.Fatal(err) }
	started:=time.Now(); response,err:=http.ReadResponse(bufio.NewReader(conn),&http.Request{Method:http.MethodPost})
	if err!=nil { t.Fatalf("server did not return a response for the stalled request: %v",err) }
	if elapsed:=time.Since(started);elapsed>time.Second { t.Fatalf("stalled request took %s to terminate",elapsed) }
	if response.StatusCode!=http.StatusBadRequest { t.Fatalf("expected timed-out body to receive HTTP 400, got %d",response.StatusCode) }
	_ = response.Body.Close()
}

func TestFallback(t *testing.T){
 bad:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){http.Error(w,"rate limited",429)}));defer bad.Close()
 good:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!="Bearer secret" {t.Errorf("missing bearer token")}
  var v map[string]any;if err:=json.NewDecoder(r.Body).Decode(&v);err!=nil{t.Errorf("bad JSON: %v",err)}
  w.Header().Set("Content-Type","application/json");_,_=w.Write([]byte(`{"choices":[{"message":{"content":"ready"}}]}`))
 }));defer good.Close()
 router:=Router{Providers:[]Provider{{Name:"first",Endpoint:bad.URL,Model:"test",Key:"secret"},{Name:"second",Endpoint:good.URL,Model:"test2",Key:"secret"}},Client:&http.Client{Timeout:3*time.Second}}
 resp,err:=router.Chat(context.Background(),[]Message{{Role:"user",Content:"ping"}})
 if err!=nil || resp.Provider!="second" || resp.Content!="ready" {t.Fatalf("fallback: %+v %v",resp,err)}
}

func TestProviderRedirectIsNotFollowed(t *testing.T) {
 unexpected := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
  t.Error("an unconfigured destination received a provider request")
  w.WriteHeader(http.StatusBadGateway)
 }))
 defer unexpected.Close()
 moved := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  http.Redirect(w,r,unexpected.URL,http.StatusTemporaryRedirect)
 }))
 defer moved.Close()
 fallback := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  if r.Header.Get("Authorization")!="" {t.Error("previous route credential leaked into fallback")}
  _,_ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
 }))
 defer fallback.Close()

 client:=&http.Client{Timeout:3*time.Second}
 router:=Router{Providers:[]Provider{
  {Name:"old", Endpoint:moved.URL, Key:"unit-fixture"},
  {Name:"allowed", Endpoint:fallback.URL},
 },Client:client}
 result,err:=router.Chat(context.Background(),[]Message{{Role:"user", Content:"fixture"}})
 if err!=nil || result.Provider!="allowed" || result.Content!="ok" {t.Fatalf("fallback not served: %v",err)}
 if client.CheckRedirect!=nil {t.Fatal("borrowed HTTP client policy was changed")}
}

func TestProviderListDoesNotClaimOrProbeReadiness(t *testing.T) {
 client:=&http.Client{Transport:roadmapTransport(func(*http.Request)(*http.Response,error){
  t.Fatal("listing providers must not call inference")
  return nil,nil
 })}
 api:=&API{Token:"fixture-ui",Router:Router{Client:client,Providers:[]Provider{
  {Name:"Fixture",Model:"fixture-model",Endpoint:"http://127.0.0.1:11111",Key:"fixture-private"},
 }}}
 req:=httptest.NewRequest(http.MethodGet,"/api/providers",nil)
 req.Header.Set("X-NexusForge-Token","fixture-ui")
 w:=httptest.NewRecorder()
 api.Handler().ServeHTTP(w,req)
 var got struct{
  Evidence string `json:"evidence"`
  Count int `json:"configured_route_count"`
  Providers []map[string]string `json:"providers"`
 }
 if w.Code!=http.StatusOK || json.Unmarshal(w.Body.Bytes(),&got)!=nil || got.Evidence!="configuration_only" ||
  got.Count!=1 || len(got.Providers)!=1 || got.Providers[0]["model"]!="fixture-model" ||
  strings.Contains(w.Body.String(),"fixture-private") || strings.Contains(w.Body.String(),"127.0.0.1") {
  t.Fatal("provider listing did not return configuration-only evidence")
 }
}
