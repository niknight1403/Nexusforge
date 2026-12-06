package ecosystem

import (
 "context"
 "encoding/base64"
 "encoding/json"
 "net/http"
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
