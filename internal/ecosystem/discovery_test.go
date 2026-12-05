package ecosystem

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "strings"
 "testing"
)

type roundTripFunc func(*http.Request)(*http.Response,error)
func (f roundTripFunc) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func response(status int, body string)*http.Response{return &http.Response{StatusCode:status,Body:io.NopCloser(strings.NewReader(body)),Header:make(http.Header)}}

func TestDiscoverPagination(t *testing.T){
 calls:=0
 c:=Client{Token:"test-only",HTTP:&http.Client{Transport:roundTripFunc(func(r *http.Request)(*http.Response,error){
  calls++
  if r.URL.Host!="api.github.com"||r.URL.Path!="/user/repos"||r.Header.Get("Authorization")!="Bearer test-only" {t.Fatal("unexpected request")}
  if r.URL.Query().Get("page")!=fmt.Sprint(calls){t.Fatal("unexpected page")}
  batch:=make([]Repository,0)
  if calls==1 {for i:=1;i<=100;i++{batch=append(batch,Repository{ID:int64(i),FullName:fmt.Sprintf("owner/repo-%03d",i)})}} else {batch=append(batch,Repository{ID:100,FullName:"owner/repo-100"},Repository{ID:101,FullName:"owner/repo-101"})}
  data,_:=json.Marshal(batch);return response(200,string(data)),nil
 })}}
 inv,err:=c.Discover(context.Background())
 if err!=nil||len(inv.Repositories)!=101||calls!=2||inv.RetrievedAt.IsZero(){t.Fatalf("inventory=%d calls=%d err=%v",len(inv.Repositories),calls,err)}
}

func TestDiscoverErrors(t *testing.T){
 if _,err:=(Client{}).Discover(context.Background());err==nil{t.Fatal("missing credential accepted")}
 for _,tc:=range []struct{status int;body string}{{401,""},{429,""},{200,"null"},{200,"broken"},{200,"[{}]"}}{
  c:=Client{Token:"test-only",HTTP:&http.Client{Transport:roundTripFunc(func(*http.Request)(*http.Response,error){return response(tc.status,tc.body),nil})}}
  if _,err:=c.Discover(context.Background());err==nil{t.Fatalf("accepted invalid response %d %q",tc.status,tc.body)}
 }
}
