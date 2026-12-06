package ecosystem

import "testing"

func TestManifestEvidence(t *testing.T) {
 a,err:=AnalyzePackageJSON([]byte(`{"dependencies":{"expo":"1","bullmq":"2","stripe":"3"},"devDependencies":{"typescript":"5"}}`))
 if err!=nil||len(a.Evidence)!=2||!contains(a.Stack,"Expo")||!contains(a.Stack,"TypeScript"){t.Fatalf("analysis=%+v err=%v",a,err)}
 for _,raw:=range []string{"null","[]","broken"} {if _,err:=AnalyzePackageJSON([]byte(raw));err==nil{t.Fatalf("accepted %q",raw)}}
}
func TestMatchRequiresEvidence(t *testing.T){
 c:=Capability{ID:"router",Category:"routing",Revision:"abc",Path:"router.go",Interface:"REST",Verified:true}
 s:=Profile{ID:"source",Provides:[]Capability{c,c}}
 target:=Profile{ID:"target",Needs:[]string{"routing"},Interfaces:[]string{"REST"}}
 if got:=Match([]Profile{s,target});len(got)!=1||got[0].Source!="source"{t.Fatalf("unexpected matches: %+v",got)}
 target.Interfaces=[]string{"MCP"}
 if len(Match([]Profile{s,target}))!=0{t.Fatal("incompatible interface accepted")}
 target.Interfaces=[]string{"REST"}
 target.Provides=[]Capability{c}
 if len(Match([]Profile{s,target}))!=0{t.Fatal("already provided capability recommended")}
 target.Provides=nil
 c.Verified=false;s.Provides=[]Capability{c}
 if len(Match([]Profile{s,target}))!=0{t.Fatal("unverified source accepted")}
}
