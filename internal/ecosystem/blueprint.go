package ecosystem

import (
 "fmt"
 "sort"
 "strings"
)

type Blueprint struct {
 Source string `json:"source"`
 Target string `json:"target"`
 Category string `json:"category"`
 Revision string `json:"revision"`
 Evidence []Evidence `json:"evidence"`
 Status string `json:"status"`
 Steps []string `json:"steps"`
 Prompt string `json:"prompt"`
}

// Candidates are investigation tasks, not verified integration recommendations.
// A manifest dependency alone cannot prove reusable implementation.
func Candidates(source Snapshot,target string,needs []string) []Blueprint {
 out:=make([]Blueprint,0)
 if !source.ManifestFound||!revisionPattern.MatchString(source.Revision)||target==""||strings.EqualFold(source.Repository,target){return out}
 byCategory:=map[string][]Evidence{}
 for _,e:=range source.Analysis.Evidence {
  if e.Path=="package.json"&&e.Dependency!=""&&contains(needs,e.Category){byCategory[e.Category]=append(byCategory[e.Category],e)}
 }
 for category,evidence:=range byCategory {
  deps:=make([]string,0,len(evidence));for _,e:=range evidence {deps=append(deps,e.Dependency)}
  sort.Strings(deps)
  steps:=[]string{"Inspect source implementation at the pinned revision and verify license and reuse rights.","Inspect target architecture and check whether the capability already exists.","Verify interface compatibility and actual behavior before implementing.","Implement only on a development branch; preserve existing behavior and run real tests.","Do not merge or deploy before approval and successful quality gates."}
  prompt:=fmt.Sprintf("Investigate integration from %q at revision %s into %q for category %q. Observed manifest dependencies: %q. These are dependency signals, not proof of working functionality. %s Never expose credentials or enable paid services without approval.",source.Repository,source.Revision,target,category,strings.Join(deps,", "),strings.Join(steps," "))
  out=append(out,Blueprint{Source:source.Repository,Target:target,Category:category,Revision:source.Revision,Evidence:evidence,Status:"investigation-required",Steps:steps,Prompt:prompt})
 }
 sort.Slice(out,func(i,j int)bool{return out[i].Category<out[j].Category})
 return out
}
