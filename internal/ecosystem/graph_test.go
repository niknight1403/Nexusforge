package ecosystem

import (
 "context"
 "encoding/json"
 "io"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
 "time"
)

func graphTestGit(t *testing.T,dir string,args ...string){
 t.Helper();cmd:=exec.Command("git",append([]string{"-C",dir},args...)...)
 if b,err:=cmd.CombinedOutput();err!=nil{t.Fatalf("git failed: %v: %s",err,b)}
}
func graphTestFile(t *testing.T,dir,name,contents string){
 t.Helper();path:=filepath.Join(dir,filepath.FromSlash(name));if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
 if err:=os.WriteFile(path,[]byte(contents),0600);err!=nil{t.Fatal(err)}
}
func graphFixture(t *testing.T)string{
 t.Helper();dir:=t.TempDir();graphTestGit(t,dir,"init","-q");graphTestGit(t,dir,"config","user.name","Fixture");graphTestGit(t,dir,"config","user.email","fixture@example.invalid")
 for name,data:=range map[string]string{
  "README.md":"# Fixture\n",
  ".gitignore":".env.local\n",
  ".env.example":"TOKEN=\n",
  ".github/workflows/test.yml":"name: test\non: push\njobs: {}\n",
  "package.json":"{\"dependencies\":{\"expo\":\"~54.0.0\",\"openai\":\"^1.0.0\",\"pg\":\"8.0.0\",\"safe-url\":\"https://example.invalid/fixture\"},\"devDependencies\":{\"typescript\":\"5.0.0\"},\"main\":\"index.js\"}",
  "index.js":"console.log('fixture')",
  "pyproject.toml":"[project]\ndependencies = [\n \"litellm>=1.0\",\n \"fastapi==0.1\",\n]\n",
  "requirements.txt":"psycopg2>=2.0\n# ignored\n",
  "android/build.gradle.kts":"plugins { id(\"com.android.application\"); id(\"org.jetbrains.kotlin.android\") }\n",
  "Dockerfile":"FROM scratch\n",
 }{graphTestFile(t,dir,name,data)}
 graphTestGit(t,dir,"add",".");graphTestGit(t,dir,"commit","-qm","fixture")
 return dir
}
func TestGraphLocalDeterministicAndHygiene(t *testing.T){
 dir:=graphFixture(t)
 graphTestFile(t,dir,".env","FIXTURE_ONLY=value\n")
 graphTestFile(t,dir,".env.local","FIXTURE_ONLY=ignored\n")
 graphTestFile(t,dir,"nested/.env.production","FIXTURE_ONLY=tracked\n")
 graphTestGit(t,dir,"add","nested/.env.production");graphTestGit(t,dir,"commit","-qm","tracked fixture")
 input:=[]GraphInput{{ID:"fixture",Name:"fixture",Source:"local",Location:dir}}
 now:=time.Date(2026,1,1,0,0,0,0,time.UTC)
 c:=Client{}
 a,err:=c.BuildGraph(context.Background(),input,now);if err!=nil{t.Fatal(err)}
 b,err:=c.BuildGraph(context.Background(),input,now);if err!=nil{t.Fatal(err)}
 if !reflect.DeepEqual(a,b){t.Fatal("non-deterministic snapshot")}
 r:=a.Repos[0]
 if r.Hygiene.Status!="fail"||!reflect.DeepEqual(r.Hygiene.LeakedEnvFiles,[]string{".env","nested/.env.production"}){t.Fatalf("unexpected hygiene: %+v",r.Hygiene)}
 for _,tag:=range []string{"mobile-expo","llm-routing","postgres-db","api-interface","android-kotlin","ci-github-actions","container-build"}{if !contains(r.Capabilities,tag){t.Errorf("missing capability %s",tag)}}
 if r.Dependencies["litellm"]!=">=1.0"||r.Dependencies["safe-url"]!="unspecified"{t.Fatalf("dependency parsing: %+v",r.Dependencies)}
 path:=filepath.Join(t.TempDir(),"data","nexus-graph.json")
 if err:=WriteGraph(path,a);err!=nil{t.Fatal(err)}
 data,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
 if strings.Contains(string(data),"FIXTURE_ONLY")||strings.Contains(string(data),"https://example.invalid"){t.Fatal("secret or URL value leaked")}
 info,err:=os.Stat(path);if err!=nil||info.Mode().Perm()!=0600{t.Fatal("graph permissions")}
 var decoded NexusGraph;if json.Unmarshal(data,&decoded)!=nil||decoded.Validate()!=nil{t.Fatal("invalid serialized graph")}
 a.Summary.TotalRepos=99
 if WriteGraph(path,a)==nil{t.Fatal("invalid graph written")}
 unchanged,err:=os.ReadFile(path);if err!=nil||!reflect.DeepEqual(data,unchanged){t.Fatal("previous graph overwritten")}
}
func TestGraphMalformedManifestIsVisible(t *testing.T){
 dir:=graphFixture(t)
 graphTestFile(t,dir,"package.json","{broken")
 graphTestGit(t,dir,"add","package.json");graphTestGit(t,dir,"commit","-qm","invalid fixture")
 g,err:=(Client{}).BuildGraph(context.Background(),[]GraphInput{{ID:"fixture",Name:"fixture",Source:"local",Location:dir}},time.Now());if err!=nil{t.Fatal(err)}
 r:=g.Repos[0];if r.Hygiene.Status!="warn"||!contains(r.Warnings,"invalid JSON: package.json")||contains(r.Capabilities,"mobile-expo"){t.Fatalf("invalid manifest not handled: %+v",r)}
}
type graphRoundTrip func(*http.Request)(*http.Response,error)
func(f graphRoundTrip)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestGraphRemoteRevisionAndIncompleteTree(t *testing.T){
 rev:=strings.Repeat("a",40);tree:=strings.Repeat("b",40);blob:=strings.Repeat("c",40)
 truncated:=false
 seen:=[]string{}
 c:=Client{Token:"fixture-token",HTTP:&http.Client{Transport:graphRoundTrip(func(r *http.Request)(*http.Response,error){
  if r.URL.Host!="api.github.com"||r.Header.Get("Authorization")!="Bearer fixture-token"{t.Fatal("unexpected request")}
  seen=append(seen,r.URL.RequestURI())
  body:=""
  switch r.URL.Path{
  case "/repos/owner/repo/commits/main":body="{\"sha\":\""+rev+"\",\"commit\":{\"tree\":{\"sha\":\""+tree+"\"}}}"
  case "/repos/owner/repo/git/trees/"+tree:
   if truncated{body="{\"truncated\":true,\"tree\":[]}"}else{body="{\"tree\":[{\"path\":\"package.json\",\"sha\":\""+blob+"\",\"mode\":\"100644\",\"type\":\"blob\",\"size\":2}]}"}
  case "/repos/owner/repo/git/blobs/"+blob:body="{\"encoding\":\"base64\",\"content\":\"e30=\"}"
  default:t.Fatalf("unexpected request path: %s",r.URL.Path)
  }
  return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(body)),Header:make(http.Header)},nil
 })}}
 in:=[]GraphInput{{ID:"owner/repo",Name:"owner/repo",Source:"github",Location:"owner/repo",Branch:"main"}}
 g,err:=c.BuildGraph(context.Background(),in,time.Now());if err!=nil{t.Fatal(err)}
 if g.Repos[0].Revision!=rev||!contains(g.Repos[0].Stack,"JavaScript")||len(seen)!=3||!strings.Contains(seen[1],"recursive=1"){t.Fatalf("unexpected graph/request sequence: %+v %v",g,seen)}
 truncated=true
 if _,err=c.BuildGraph(context.Background(),in,time.Now());err==nil{t.Fatal("truncated tree accepted")}
}

func TestGraphConfirmedEmptyRepository(t *testing.T){
 c:=Client{Token:"fixture-token",HTTP:&http.Client{Transport:graphRoundTrip(func(r *http.Request)(*http.Response,error){
  status,body:=200,"{\"size\":0}"
  if strings.Contains(r.URL.Path,"/commits/"){status=409;body="{\"message\":\"Git Repository is empty.\"}"}
  return &http.Response{StatusCode:status,Body:io.NopCloser(strings.NewReader(body)),Header:make(http.Header)},nil
 })}}
 g,err:=c.BuildGraph(context.Background(),[]GraphInput{{ID:"owner/empty",Name:"owner/empty",Source:"github",Location:"owner/empty",Branch:"main"}},time.Now());if err!=nil{t.Fatal(err)}
 if g.Summary.EmptyRepos!=1||g.Summary.GreenRepos!=0||g.Repos[0].ScanStatus!="empty"||g.Repos[0].Revision!=""{t.Fatalf("invalid empty state: %+v",g)}
}
