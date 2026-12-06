package portfolio

import (
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "testing"
)

func TestInventoryPagination(t *testing.T) {
 calls:=0
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  calls++
  if r.Header.Get("Authorization")!="Bearer test-token" { t.Error("missing authorization"); w.WriteHeader(401);return }
  batch:=[]Repository{}
  switch r.URL.Query().Get("page") {
  case "1":
   for i:=0;i<100;i++ { name:=fmt.Sprintf("repo-%d",i);batch=append(batch,Repository{Name:name,FullName:"owner/"+name}) }
  case "2":
   batch=append(batch,Repository{Name:"last",FullName:"owner/last",Private:true},Repository{Name:"foreign",FullName:"other/foreign"})
  default:t.Error("unexpected page")
  }
  json.NewEncoder(w).Encode(batch)
 }))
 defer server.Close()
 repos,err:=inventory(context.Background(),server.Client(),server.URL,"owner","test-token")
 if err!=nil||len(repos)!=101||calls!=2 {t.Fatalf("repos=%d calls=%d err=%v",len(repos),calls,err)}
 if !repos[100].Private {t.Fatal("private metadata lost")}
}

func TestInventoryHTTPFailure(t *testing.T) {
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.WriteHeader(429);fmt.Fprint(w,"sensitive response")}))
 defer server.Close()
 repos,err:=inventory(context.Background(),server.Client(),server.URL,"owner","test-token")
 if repos!=nil||err==nil||err.Error()!="inventory HTTP 429" {t.Fatalf("unexpected result: %v %v",repos,err)}
}

func TestInventoryDuplicate(t *testing.T) {
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  fmt.Fprint(w,`[{"name":"a","full_name":"owner/a"},{"name":"a","full_name":"owner/a"}]`)
 }))
 defer server.Close()
 if _,err:=inventory(context.Background(),server.Client(),server.URL,"owner","test-token");err==nil {t.Fatal("duplicate accepted")}
}
