package portfolio

import "testing"

func TestPlanCleanup(t *testing.T) {
 cases := []struct {
  action CleanupAction
  risk string
  approvals int
  backup bool
 }{
  {CleanupTopics,"LOW",1,false},
  {CleanupDescription,"LOW",1,false},
  {CleanupIgnore,"LOW",1,false},
  {CleanupBranch,"MEDIUM",2,true},
  {CleanupArchive,"MEDIUM",2,true},
  {CleanupDelete,"HIGH",2,true},
  {CleanupVisibility,"HIGH",2,true},
 }
 for _, tc := range cases {
  t.Run(string(tc.action),func(t *testing.T){
   got,err:=PlanCleanup(tc.action)
   if err!=nil || !got.DryRunOnly || got.Risk!=tc.risk || got.RequiredApprovals!=tc.approvals || got.BackupRequired!=tc.backup {
    t.Fatalf("unexpected decision: %+v, error: %v",got,err)
   }
  })
 }
 for _, action := range []CleanupAction{"","UNKNOWN","delete_repository"} {
  got,err:=PlanCleanup(action)
  if err==nil || !got.DryRunOnly {t.Fatalf("unknown action must fail closed: %q",action)}
 }
}
