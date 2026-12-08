package portfolio

import "fmt"

type CleanupAction string

const (
 CleanupTopics CleanupAction = "UPDATE_TOPICS"
 CleanupDescription CleanupAction = "UPDATE_DESCRIPTION"
 CleanupIgnore CleanupAction = "PROPOSE_GITIGNORE_PR"
 CleanupBranch CleanupAction = "DELETE_BRANCH"
 CleanupArchive CleanupAction = "ARCHIVE_REPOSITORY"
 CleanupDelete CleanupAction = "DELETE_REPOSITORY"
 CleanupVisibility CleanupAction = "CHANGE_VISIBILITY"
)

type CleanupDecision struct {
 Risk string
 DryRunOnly bool
 RequiredApprovals int
 BackupRequired bool
}

// PlanCleanup classifies proposals only. It never authorizes or executes mutations.
func PlanCleanup(action CleanupAction) (CleanupDecision, error) {
 switch action {
 case CleanupTopics, CleanupDescription, CleanupIgnore:
  return CleanupDecision{"LOW", true, 1, false}, nil
 case CleanupBranch, CleanupArchive:
  return CleanupDecision{"MEDIUM", true, 2, true}, nil
 case CleanupDelete, CleanupVisibility:
  return CleanupDecision{"HIGH", true, 2, true}, nil
 default:
  return CleanupDecision{DryRunOnly:true}, fmt.Errorf("unknown cleanup action")
 }
}
