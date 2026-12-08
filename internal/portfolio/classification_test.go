package portfolio

import "testing"

func TestClassify(t *testing.T) {
 for _,tc:=range []struct{name string; archived bool; assignment Classification; want Classification; invalid bool}{
  {"core",false,ActiveCore,ActiveCore,false},
  {"shared",false,SharedLib,SharedLib,false},
  {"prototype",false,Prototype,Prototype,false},
  {"candidate",false,ArchiveCandidate,ArchiveCandidate,false},
  {"unknown",false,"",Unclassified,false},
  {"archived",true,ActiveCore,Unclassified,false},
  {"invalid",false,"DELETE",Unclassified,true},
 } {
  t.Run(tc.name,func(t *testing.T){
   repo:=Repository{FullName:"owner/"+tc.name,Archived:tc.archived}
   assignments:=map[string]Classification{}
   if tc.assignment!=""{assignments[repo.FullName]=tc.assignment}
   got,err:=Classify(repo,assignments)
   if (err!=nil)!=tc.invalid||got.Class!=tc.want||got.Repository!=repo.FullName{t.Fatalf("unexpected classification: %+v %v",got,err)}
  })
 }
}

func TestClassifyMissingIdentity(t *testing.T){
 if _,err:=Classify(Repository{},nil);err==nil{t.Fatal("missing identity accepted")}
}
