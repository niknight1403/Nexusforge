package portfolio

import (
 "reflect"
 "testing"
 "encoding/json"
)

func TestRootFacts(t *testing.T) {
 data:=[]byte(`[{"name":"go.mod","type":"file"},{"name":"package.json","type":"file"},{"name":".github","type":"dir"},{"name":".env","type":"file"},{"name":"README.md","type":"dir"},{"name":"Dockerfile","type":"file"},{"name":"pyproject.toml","type":"symlink"}]`)
 got,err:=rootFacts(data)
 want:=[]string{"directory:github","file:dockerfile","stack:go","stack:node"}
 if err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("facts=%v err=%v",got,err)}
}

func TestRootFactsInvalid(t *testing.T){
 for _,data:=range []string{"null","{}", "invalid"} {
  if _,err:=rootFacts([]byte(data));err==nil{t.Fatal("invalid listing accepted")}
 }
 entries:=make([]map[string]string,1000)
 data,err:=json.Marshal(entries)
 if err!=nil{t.Fatal(err)}
 if _,err=rootFacts(data);err==nil{t.Fatal("potentially truncated listing accepted")}
}
