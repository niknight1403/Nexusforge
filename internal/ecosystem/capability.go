package ecosystem

import (
 "encoding/json"
 "errors"
 "sort"
 "strings"
)

// Evidence describes an observed dependency, not proof of a working capability.
type Evidence struct {
 Path string `json:"path"`
 Dependency string `json:"dependency"`
 Category string `json:"category"`
}
type ManifestAnalysis struct {
 Stack []string `json:"stack"`
 Evidence []Evidence `json:"evidence"`
}
var manifestCategories = map[string]string{"@modelcontextprotocol/sdk":"tool-integration","bullmq":"event-stream-queue","ioredis":"event-stream-queue","@opentelemetry/api":"telemetry-health-check","expo-av":"audio-media","expo-audio":"audio-media","react-native-midi":"hardware-audio-media","@trpc/server":"api-interface","stripe":"payment-integration"}

func AnalyzePackageJSON(data []byte) (ManifestAnalysis,error) {
 var p struct {
  Dependencies map[string]string `json:"dependencies"`
  DevDependencies map[string]string `json:"devDependencies"`
 }
 if len(data)>1<<20 || !json.Valid(data) || strings.TrimSpace(string(data))=="null" || json.Unmarshal(data,&p)!=nil {return ManifestAnalysis{},errors.New("invalid package manifest")}
 result:=ManifestAnalysis{Stack:[]string{"JavaScript"},Evidence:[]Evidence{}}
 stack:=map[string]bool{"JavaScript":true}
 if _,ok:=p.DevDependencies["typescript"];ok {stack["TypeScript"]=true}
 for dep:=range p.Dependencies {
  switch dep {case "expo":stack["Expo"]=true;case "react-native":stack["React Native"]=true;case "typescript":stack["TypeScript"]=true}
  if cat,ok:=manifestCategories[dep];ok {result.Evidence=append(result.Evidence,Evidence{Path:"package.json",Dependency:dep,Category:cat})}
 }
 result.Stack=result.Stack[:0]
 for s:=range stack {result.Stack=append(result.Stack,s)}
 sort.Strings(result.Stack)
 sort.Slice(result.Evidence,func(i,j int)bool{return result.Evidence[i].Dependency<result.Evidence[j].Dependency})
 return result,nil
}

// Capability must carry a pinned source revision and verified implementation evidence.
type Capability struct {
 ID string `json:"id"`
 Category string `json:"category"`
 Revision string `json:"revision"`
 Path string `json:"path"`
 Interface string `json:"interface"`
 Verified bool `json:"verified"`
}
type Profile struct {
 ID string `json:"id"`
 Provides []Capability `json:"provides"`
 Needs []string `json:"needs"`
 Interfaces []string `json:"interfaces"`
}
type Recommendation struct {
 Source string `json:"source"`
 Target string `json:"target"`
 Capability Capability `json:"capability"`
 Score int `json:"score"`
 Rationale string `json:"rationale"`
}
// Match requires explicit need, verified source evidence and a compatible
// declared interface. A score is a heuristic, not a probability.
func Match(profiles []Profile) []Recommendation {
 out:=make([]Recommendation,0)
 seen:=map[[3]string]bool{}
 for _,s:=range profiles {for _,t:=range profiles {
  if s.ID==""||t.ID==""||s.ID==t.ID {continue}
  for _,c:=range s.Provides {
   if !c.Verified||c.ID==""||c.Category==""||c.Revision==""||c.Path==""||c.Interface=="" {continue}
   if !contains(t.Needs,c.Category)||!contains(t.Interfaces,c.Interface){continue}
   already:=false
   for _,existing:=range t.Provides {if existing.Verified&&existing.Category==c.Category {already=true;break}}
   if already {continue}
   key:=[3]string{s.ID,t.ID,c.ID};if seen[key]{continue};seen[key]=true
   out=append(out,Recommendation{Source:s.ID,Target:t.ID,Capability:c,Score:80,Rationale:"Declared need, compatible interface and verified source evidence; integration tests still required."})
  }
 }}
 sort.Slice(out,func(i,j int)bool{a,b:=out[i],out[j];if a.Source!=b.Source{return a.Source<b.Source};if a.Target!=b.Target{return a.Target<b.Target};return a.Capability.ID<b.Capability.ID})
 return out
}
func contains(items []string, value string)bool{for _,v:=range items {if v==value{return true}};return false}
