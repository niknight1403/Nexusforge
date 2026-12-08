package portfolio

import "testing"

func TestCleanupApprovalRecords(t *testing.T) {
	p := CleanupProposal{Repository: "owner/repo", Target: "feature/old", Action: CleanupBranch, Revision: "abc"}
	fp, err := p.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	a := CleanupApprovalRecord{PlanFingerprint: fp, ApproverID: "alice"}
	b := CleanupApprovalRecord{PlanFingerprint: fp, ApproverID: "bob"}
	if err := ValidateCleanupApprovalRecords(p, []CleanupApprovalRecord{a, b}); err != nil {
		t.Fatal(err)
	}
	for _, records := range [][]CleanupApprovalRecord{nil, {a}, {a, a}, {a, {PlanFingerprint: fp, ApproverID: " alice "}}, {a, {PlanFingerprint: fp, ApproverID: " "}}} {
		if ValidateCleanupApprovalRecords(p, records) == nil {
			t.Fatal("invalid approvals accepted")
		}
	}
	for _, changed := range []CleanupProposal{
		{Repository: "owner/other", Target: p.Target, Action: p.Action, Revision: p.Revision},
		{Repository: p.Repository, Target: "main", Action: p.Action, Revision: p.Revision},
		{Repository: p.Repository, Target: p.Target, Action: CleanupArchive, Revision: p.Revision},
		{Repository: p.Repository, Target: p.Target, Action: p.Action, Revision: "def"},
	} {
		if ValidateCleanupApprovalRecords(changed, []CleanupApprovalRecord{a, b}) == nil {
			t.Fatal("approval replay accepted")
		}
	}
	p.Revision = ""
	if _, err := p.Fingerprint(); err == nil {
		t.Fatal("missing revision accepted")
	}
}
