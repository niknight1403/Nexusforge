package server

import (
 "encoding/base64"
 "encoding/json"
 "io"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"

 "github.com/niknight1403/Nexusforge/internal/ecosystem"
)

type roadmapTransport func(*http.Request)(*http.Response,error)
func (f roadmapTransport) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}

func TestRoadmapCandidateFlow(t *testing.T){
 t.Setenv("NEXUSFORGE_ECOSYSTEM_DIR",t.TempDir())
 t.Setenv("NEXUSFORGE_GITHUB_TOKEN","test-only")
 revision:=strings.Repeat("a",40)
 upstreamCalls:=0
 upstreamDown:=false
 transport:=roadmapTransport(func(r *http.Request)(*http.Response,error){
  if r.URL.Host!="api.github.com"||r.Header.Get("Authorization")!="Bearer test-only"{t.Fatal("unexpected GitHub request")}
  upstreamCalls++
  if upstreamDown{return &http.Response{StatusCode:503,Body:io.NopCloser(strings.NewReader("")),Header:make(http.Header)},nil}
  var body string
  switch r.URL.Path{
  case "/user/repos":body=`[{"id":1,"full_name":"owner/source","default_branch":"main"},{"id":2,"full_name":"owner/target","default_branch":"main"}]`
  case "/repos/owner/source/commits/main":body=`{"sha":"`+revision+`"}`
  case "/repos/owner/source/contents/package.json":
   if r.URL.Query().Get("ref")!=revision{t.Fatal("unpinned manifest request")}
   body=`{"type":"file","encoding":"base64","content":"`+base64.StdEncoding.EncodeToString([]byte(`{"dependencies":{"bullmq":"1.0.0"}}`))+`"}`
  default:t.Fatalf("unexpected path %s",r.URL.Path)
  }
  return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(body)),Header:make(http.Header)},nil
 })
 h:=(&API{Token:"test-token",githubHTTP:&http.Client{Transport:transport,Timeout:time.Second}}).Handler()
 call:=func(method,path,body string,want int)[]byte{
  r:=httptest.NewRequest(method,path,strings.NewReader(body));r.Header.Set("X-NexusForge-Token","test-token")
  w:=httptest.NewRecorder();h.ServeHTTP(w,r)
  if w.Code!=want{t.Fatalf("%s %s: got %d want %d: %s",method,path,w.Code,want,w.Body.String())}
  return w.Body.Bytes()
 }
 var candidates struct{Candidates []ecosystem.Blueprint `json:"candidates"`}
 data:=call("GET","/api/ecosystem/candidates?source=owner%2Fsource&target=owner%2Ftarget&need=event-stream-queue","",200)
 if json.Unmarshal(data,&candidates)!=nil||len(candidates.Candidates)!=1||candidates.Candidates[0].Revision!=revision{t.Fatal("candidate missing or unpinned")}
 payload:=func(rev string)string{return `{"source":"owner/source","target":"owner/target","need":"event-stream-queue","revision":"`+rev+`"}`}
 var first,second ecosystem.RoadmapTask
 if json.Unmarshal(call("POST","/api/ecosystem/roadmap",payload(revision),200),&first)!=nil||first.ID==""{t.Fatal("task not saved")}
 if json.Unmarshal(call("POST","/api/ecosystem/roadmap",payload(revision),200),&second)!=nil||second.ID!=first.ID{t.Fatal("duplicate task")}
 old:=revision;revision=strings.Repeat("b",40)
 upstreamDown=true
 callsBeforeRetry:=upstreamCalls
 var recovered ecosystem.RoadmapTask
 if json.Unmarshal(call("POST","/api/ecosystem/roadmap",payload(old),200),&recovered)!=nil ||
   recovered.ID!=first.ID || !recovered.CreatedAt.Equal(first.CreatedAt) || recovered.Blueprint.Prompt!=first.Blueprint.Prompt ||
   upstreamCalls!=callsBeforeRetry {t.Fatal("exact retry did not return the original task offline")}
 unauthorized:=httptest.NewRecorder()
 h.ServeHTTP(unauthorized,httptest.NewRequest("POST","/api/ecosystem/roadmap",strings.NewReader(payload(old))))
 if unauthorized.Code!=401||upstreamCalls!=callsBeforeRetry{t.Fatal("retry bypassed NexusForge authentication")}
 call("POST","/api/ecosystem/roadmap",payload(strings.Repeat("Z",40)),400)
 if upstreamCalls!=callsBeforeRetry{t.Fatal("invalid revision reached upstream")}
 call("POST","/api/ecosystem/roadmap",payload(revision),502)
 upstreamDown=false
 call("POST","/api/ecosystem/roadmap",payload(strings.Repeat("c",40)),409)
 var listed struct{Tasks []ecosystem.RoadmapTask `json:"tasks"`}
 if json.Unmarshal(call("GET","/api/ecosystem/roadmap","",200),&listed)!=nil||len(listed.Tasks)!=1||listed.Tasks[0].ID!=first.ID{t.Fatal("persisted task not returned")}
}
