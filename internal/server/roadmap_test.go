package server

import (
 "encoding/json"
 "net/http/httptest"
 "strings"
 "testing"

 "github.com/niknight1403/Nexusforge/internal/ecosystem"
)

func TestRoadmapHTTP(t *testing.T) {
 dir:=t.TempDir()
 t.Setenv("NEXUSFORGE_ECOSYSTEM_DIR",dir)
 t.Setenv("NEXUSFORGE_GITHUB_TOKEN","test-only")
 h:=(&API{Token:"test-token"}).Handler()
 call:=func(method,token,body string)*httptest.ResponseRecorder{
  req:=httptest.NewRequest(method,"/api/ecosystem/roadmap",strings.NewReader(body))
  req.Header.Set("X-NexusForge-Token",token)
  w:=httptest.NewRecorder();h.ServeHTTP(w,req);return w
 }
 for _,tc:=range []struct{method,token,body string;want int}{
  {"GET","","",401},{"POST","","{}",401},
  {"POST","test-token","{}",400},
  {"POST","test-token",strings.Repeat("x",9000),400},
  {"GET","test-token","",200},
 }{
  w:=call(tc.method,tc.token,tc.body)
  if w.Code!=tc.want{t.Fatalf("%s: got %d want %d",tc.method,w.Code,tc.want)}
 }
 s:=ecosystem.Snapshot{Repository:"owner/source",Revision:strings.Repeat("a",40),ManifestFound:true,Analysis:ecosystem.ManifestAnalysis{Evidence:[]ecosystem.Evidence{{Path:"package.json",Dependency:"bullmq",Category:"event-stream-queue"}}}}
 b:=ecosystem.Candidates(s,"owner/target",[]string{"event-stream-queue"})[0]
 task,err:=(ecosystem.Roadmap{Dir:dir}).Accept(b);if err!=nil{t.Fatal(err)}
 w:=call("GET","test-token","")
 var got struct{Tasks []ecosystem.RoadmapTask `json:"tasks"`}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&got)!=nil||len(got.Tasks)!=1||got.Tasks[0].ID!=task.ID{t.Fatalf("persisted task not returned: %s",w.Body.String())}
 if w.Header().Get("Cache-Control")!="no-store"{t.Fatal("missing cache protection")}
 t.Setenv("NEXUSFORGE_ECOSYSTEM_DIR","")
 if w:=call("GET","test-token","");w.Code!=503{t.Fatalf("missing storage: %d",w.Code)}
}

func TestRoadmapFailsClosedWithoutCredentials(t *testing.T){
 t.Setenv("NEXUSFORGE_ECOSYSTEM_DIR",t.TempDir())
 t.Setenv("NEXUSFORGE_GITHUB_TOKEN","")
 for _,tc:=range []struct{apiToken,header,method,path string;want int}{
  {"","","GET","/api/ecosystem/roadmap",503},
  {"","","POST","/api/ecosystem/roadmap",503},
  {"configured","wrong","GET","/api/ecosystem/roadmap",401},
  {"configured","configured","POST","/api/ecosystem/roadmap",503},
  {"configured","configured","GET","/api/ecosystem/candidates",503},
 }{
  r:=httptest.NewRequest(tc.method,tc.path,strings.NewReader("{}"))
  r.Header.Set("X-NexusForge-Token",tc.header)
  w:=httptest.NewRecorder()
  (&API{Token:tc.apiToken}).Handler().ServeHTTP(w,r)
  if w.Code!=tc.want{t.Errorf("%s %s: got %d want %d",tc.method,tc.path,w.Code,tc.want)}
 }
}

func TestRoadmapCapacityHasStableConflictResponse(t *testing.T) {
 w:=httptest.NewRecorder()
 replyRoadmapAcceptError(w,ecosystem.ErrRoadmapCapacity)
 var body map[string]string
 if w.Code!=409||json.Unmarshal(w.Body.Bytes(),&body)!=nil||body["code"]!="roadmap_capacity" {
  t.Fatalf("unexpected capacity response: %d %s",w.Code,w.Body.String())
 }
}
