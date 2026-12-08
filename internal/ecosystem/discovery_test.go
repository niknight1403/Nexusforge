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
  if calls==1 {for i:=1;i<=100;i++{batch=append(batch,Repository{ID:int64(i),FullName:fmt.Sprintf("owner/repo-%03d",i)})}} else {batch=append(batch,Repository{ID:100,FullName:"Owner/Repo-100"},Repository{ID:101,FullName:"owner/repo-101"})}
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

func TestDiscoverRejectsConflictingPageIdentity(t *testing.T) {
 cases := []struct {
  name string
  conflict Repository
 }{
  {"same folded name but different ID", Repository{ID: 101, FullName: "Owner/Repo-100"}},
  {"same ID but different name", Repository{ID: 100, FullName: "owner/renamed"}},
 }
 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   calls := 0
   c := Client{Token: "fixture-only", HTTP: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
    calls++
    if r.URL.Query().Get("page") != fmt.Sprint(calls) { t.Fatal("wrong inventory page") }
    batch := []Repository{tc.conflict}
    if calls == 1 {
     batch = make([]Repository, 100)
     for i := range batch {
      batch[i] = Repository{ID: int64(i+1), FullName: fmt.Sprintf("owner/repo-%03d",i+1)}
     }
    }
    data,err := json.Marshal(batch)
    if err != nil { t.Fatal(err) }
    return response(200,string(data)),nil
   })}}
   inventory, err := c.Discover(context.Background())
   if calls != 2 || err == nil || err.Error() != "ambiguous repository identity in GitHub inventory" {
    t.Fatalf("unexpected result: calls=%d, err=%v",calls,err)
   }
   if len(inventory.Repositories) != 0 || !inventory.RetrievedAt.IsZero() {
    t.Fatal("returned a partial inventory despite identity conflict")
   }
  })
 }
}
