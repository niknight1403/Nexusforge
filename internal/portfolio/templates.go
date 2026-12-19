package portfolio

import (
 "fmt"
 "sort"
 "strings"
)

type TemplateAction struct {
 Path string
 Content string
}

// PlanTemplates proposes only missing files from an explicitly supplied template set.
// Existing files are never overwritten. The caller must supply a complete root listing.
func PlanTemplates(existing map[string]bool, templates map[string]string) ([]TemplateAction,error) {
 if existing==nil{return nil,fmt.Errorf("repository listing required")}
 allowed:=map[string]bool{"README.md":true,".env.example":true,".gitignore":true}
 actions:=[]TemplateAction{}
 for path,content:=range templates {
  if !allowed[path]||strings.TrimSpace(content)=="" {return nil,fmt.Errorf("invalid template")}
  if _,present:=existing[path];present{continue}
  actions=append(actions,TemplateAction{Path:path,Content:content})
 }
 sort.Slice(actions,func(i,j int)bool{return actions[i].Path<actions[j].Path})
 return actions,nil
}
