package ecosystem

import (
 "context"
 "encoding/base64"
 "encoding/json"
 "net/http"
 "os"
 "strings"
 "testing"
)

func TestScanPinsRevision(t *testing.T) {
 sha:=strings.Repeat("a",40)
 calls:=0
 c:=Client{Token:"test-only",HTTP:&http.Client{Transport:roundTripFunc(func(r *http.Request)(*http.Response,error){
 calls++
 if calls==1 {
 if r.URL.Path!="/repos/owner/repo/commits/main"{t.Fatal("unexpected commit lookup")}
 return response(200,`{"sha":"`+sha+`"}`),nil
 }
 if r.URL.Path!="/repos/owner/repo/contents/package.json"||r.URL.Query().Get("ref")!=sha{t.Fatal("manifest not pinned")}
 data,_:=json.Marshal(map[string]string{"type":"file","encoding":"base64","content":base64.StdEncoding.EncodeToString([]byte(`{"dependencies":{"bullmq":"2"}}`))})
 return response(200,string(data)),nil
 })}}
 s,err:=c.Scan(context.Background(),Repository{FullName:"owner/repo",DefaultBranch:"main"})
 if err!=nil||calls!=2||!s.ManifestFound||s.Revision!=sha||len(s.Analysis.Evidence)!=1{t.Fatalf("snapshot=%+v calls=%d err=%v",s,calls,err)}
}

func TestScanMissingManifest(t *testing.T){
 c:=Client{Token:"test-only",HTTP:&http.Client{Transport:roundTripFunc(func(r *http.Request)(*http.Response,error){
 if strings.Contains(r.URL.Path,"/commits/"){return response(200,`{"sha":"`+strings.Repeat("b",40)+`"}`),nil}
 return response(404,""),nil
 })}}
 s,err:=c.Scan(context.Background(),Repository{FullName:"owner/repo",DefaultBranch:"main"})
 if err!=nil||s.ManifestFound{t.Fatalf("snapshot=%+v err=%v",s,err)}
}

func TestScanCachedRefetchesInvalidAnalysis(t *testing.T) {
 const repoName="owner/repo"
 sha:=strings.Repeat("c",40)
 store:=Store{Dir:t.TempDir()}
 path,err:=store.path(repoName,sha);if err!=nil{t.Fatal(err)}
 raw:=`{"repository":"owner/repo","revision":"`+sha+`","scanned_at":"2026-01-01T00:00:00Z","manifest_found":true,"analysis":{"stack":["JavaScript"],"evidence":[{"path":"package.json","dependency":"bullmq","category":"wrong"}]}}`
 if err=os.WriteFile(path,[]byte(raw),0600);err!=nil{t.Fatal(err)}
 lookups,manifests:=0,0
 c:=Client{Token:"test-only",HTTP:&http.Client{Transport:roundTripFunc(func(r *http.Request)(*http.Response,error){
  if r.URL.Path=="/repos/owner/repo/commits/main" {lookups++;return response(200,`{"sha":"`+sha+`"}`),nil}
  if r.URL.Path!="/repos/owner/repo/contents/package.json"||r.URL.Query().Get("ref")!=sha {t.Fatal("manifest not pinned")}
  manifests++
  data,err:=json.Marshal(map[string]string{"type":"file","encoding":"base64","content":base64.StdEncoding.EncodeToString([]byte(`{"dependencies":{"bullmq":"2"}}`))})
  if err!=nil{t.Fatal(err)}
  return response(200,string(data)),nil
 })}}
 for i:=0;i<2;i++{
  got,err:=c.ScanCached(context.Background(),Repository{FullName:repoName,DefaultBranch:"main"},store)
  if err!=nil||len(got.Analysis.Evidence)!=1||got.Analysis.Evidence[0].Category!="event-stream-queue"{t.Fatalf("unexpected result: %+v %v",got,err)}
 }
 if lookups!=2||manifests!=1{t.Fatalf("expected one repair and one cache hit; got %d revision lookups, %d manifest downloads",lookups,manifests)}
}
