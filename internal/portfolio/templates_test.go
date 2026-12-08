package portfolio

import (
 "reflect"
 "testing"
)

func TestPlanTemplates(t *testing.T) {
 existing:=map[string]bool{"README.md":true,".gitignore":false}
 templates:=map[string]string{"README.md":"readme",".gitignore":"ignore",".env.example":"KEY="}
 got,err:=PlanTemplates(existing,templates)
 want:=[]TemplateAction{{Path:".env.example",Content:"KEY="}}
 if err!=nil||!reflect.DeepEqual(got,want){t.Fatalf("unexpected plan: %v %v",got,err)}
}

func TestPlanTemplatesRejectsUnsafeInput(t *testing.T){
 for _,path:=range []string{".env","../README.md",".github/workflows/ci.yml"} {
  if _,err:=PlanTemplates(map[string]bool{},map[string]string{path:"value"});err==nil{t.Fatalf("unsafe path accepted: %s",path)}
 }
 if _,err:=PlanTemplates(nil,map[string]string{"README.md":"readme"});err==nil{t.Fatal("missing listing accepted")}
 if _,err:=PlanTemplates(map[string]bool{},map[string]string{"README.md":""});err==nil{t.Fatal("empty template accepted")}
}
