package ecosystem

import (
 "strings"
 "testing"
)

func TestCandidates(t *testing.T){
 s:=Snapshot{Repository:"owner/source",Revision:strings.Repeat("a",40),ManifestFound:true,Analysis:ManifestAnalysis{Evidence:[]Evidence{{Path:"package.json",Dependency:"bullmq",Category:"event-stream-queue"}}}}
 got:=Candidates(s,"owner/target",[]string{"event-stream-queue"})
 if len(got)!=1||got[0].Status!="investigation-required"||!strings.Contains(got[0].Prompt,s.Revision){t.Fatalf("unexpected blueprints: %+v",got)}
 if len(Candidates(s,"OWNER/SOURCE",[]string{"event-stream-queue"}))!=0{t.Fatal("self integration")}
 if len(Candidates(s,"owner/target",[]string{"other"}))!=0{t.Fatal("unmatched need")}
 s.ManifestFound=false
 if len(Candidates(s,"owner/target",[]string{"event-stream-queue"}))!=0{t.Fatal("missing evidence accepted")}
}
