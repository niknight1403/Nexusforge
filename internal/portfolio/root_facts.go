package portfolio

import (
 "encoding/json"
 "fmt"
 "sort"
)

func rootFacts(data []byte)([]string,error){
 var entries []struct{Name string `json:"name"`; Type string `json:"type"`}
 if json.Unmarshal(data,&entries)!=nil||entries==nil||len(entries)>=1000{return nil,fmt.Errorf("invalid or potentially truncated root listing")}
 known:=map[string]string{"go.mod":"stack:go","package.json":"stack:node","pyproject.toml":"stack:python","Cargo.toml":"stack:rust","pubspec.yaml":"stack:flutter","README.md":"file:readme",".gitignore":"file:gitignore",".env.example":"file:env-example",".github":"directory:github","Dockerfile":"file:dockerfile"}
 facts:=[]string{}
 for _,entry:=range entries {if fact,ok:=known[entry.Name];ok {if entry.Name==".github"&&entry.Type!="dir"{continue};if entry.Name!=".github"&&entry.Type!="file"{continue};facts=append(facts,fact)}}
 sort.Strings(facts)
 return facts,nil
}
