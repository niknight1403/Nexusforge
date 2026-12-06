package portfolio

import "fmt"

type Classification string

const (
 ActiveCore Classification = "ACTIVE_CORE"
 SharedLib Classification = "SHARED_LIB"
 Prototype Classification = "PROTOTYPE"
 ArchiveCandidate Classification = "ARCHIVE_CANDIDATE"
 Unclassified Classification = "UNCLASSIFIED"
)

type ClassificationResult struct {
 Repository string
 Class Classification
 Reason string
}

// Classify uses explicit reviewed assignments; unknown repositories remain unclassified.
func Classify(repo Repository, assignments map[string]Classification) (ClassificationResult,error) {
 result:=ClassificationResult{Repository:repo.FullName,Class:Unclassified,Reason:"review required"}
 if repo.FullName=="" {return result,fmt.Errorf("repository identity required")}
 class,ok:=assignments[repo.FullName]
 if !ok{return result,nil}
 switch class {
 case ActiveCore,SharedLib,Prototype,ArchiveCandidate:
  result.Class=class
  result.Reason="explicit portfolio assignment"
 default:return result,fmt.Errorf("invalid classification")
 }
 if repo.Archived && (class==ActiveCore||class==SharedLib) {
  result.Class=Unclassified
  result.Reason="archived repository conflicts with active assignment"
 }
 return result,nil
}
