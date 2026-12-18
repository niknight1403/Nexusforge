package ecosystem

import (
	"strings"
	"testing"
	"time"
)

func validWriteProposal(now time.Time) WriteProposal {
	return WriteProposal{
		ID:            "cp_test",
		Owner:         "niknight1403",
		Repository:    "new-project",
		Operation:     ProposalCreateRepository,
		Visibility:    "private",
		DefaultBranch: "main",
		ContentSHA256: strings.Repeat("a", 64),
		Files:         []ProposalFile{{Path: "README.md", SHA256: strings.Repeat("b", 64)}},
		CreatedAt:     now,
		ExpiresAt:     now.Add(time.Hour),
	}
}

func TestWriteProposalRequiresExactOwnerAndBoundedLifetime(t *testing.T) {
	now := time.Date(2026, 12, 18, 6, 0, 0, 0, time.UTC)
	p := validWriteProposal(now)
	if err := p.Validate(now); err != nil {
		t.Fatal(err)
	}
	p.Owner = "another-user"
	if err := p.Validate(now); err == nil {
		t.Fatal("accepted proposal for another owner")
	}
	p = validWriteProposal(now)
	p.ExpiresAt = now.Add(25 * time.Hour)
	if err := p.Validate(now); err == nil {
		t.Fatal("accepted proposal lifetime over 24 hours")
	}
}

func TestWriteProposalExistingRequiresRevisionAndDigestChangesWithContent(t *testing.T) {
	now := time.Date(2026, 12, 18, 6, 0, 0, 0, time.UTC)
	p := validWriteProposal(now)
	p.Operation = ProposalPushExisting
	if err := p.Validate(now); err == nil {
		t.Fatal("accepted existing proposal without revision")
	}
	p.SourceRevision = strings.Repeat("c", 40)
	first, err := p.Digest()
	if err != nil {
		t.Fatal(err)
	}
	p.ContentSHA256 = strings.Repeat("d", 64)
	second, err := p.Digest()
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("content change did not change proposal digest")
	}
}

func TestWriteProposalNeedsTwoApprovalKindsForSameDigest(t *testing.T) {
	now := time.Date(2026, 12, 18, 6, 0, 0, 0, time.UTC)
	p := validWriteProposal(now)
	digest, err := p.Digest()
	if err != nil {
		t.Fatal(err)
	}
	approvals := []ProposalApproval{
		{ProposalDigest: digest, Kind: ApprovalIntent, ApproverID: "niko", CreatedAt: now.Add(time.Minute)},
		{ProposalDigest: digest, Kind: ApprovalExecution, ApproverID: "niko-device", CreatedAt: now.Add(2 * time.Minute)},
	}
	if err := ValidateWriteApprovals(p, approvals, now.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	approvals[1].Kind = ApprovalIntent
	if err := ValidateWriteApprovals(p, approvals, now.Add(3*time.Minute)); err == nil {
		t.Fatal("accepted two approvals of the same kind")
	}
}

func TestWriteProposalRejectsExpiredApprovals(t *testing.T) {
	now := time.Date(2026, 12, 18, 6, 0, 0, 0, time.UTC)
	p := validWriteProposal(now)
	digest, err := p.Digest()
	if err != nil {
		t.Fatal(err)
	}
	approvals := []ProposalApproval{
		{ProposalDigest: digest, Kind: ApprovalIntent, ApproverID: "niko", CreatedAt: now.Add(time.Minute)},
		{ProposalDigest: digest, Kind: ApprovalExecution, ApproverID: "niko-device", CreatedAt: now.Add(2 * time.Minute)},
	}
	if err := ValidateWriteApprovals(p, approvals, now.Add(2*time.Hour)); err == nil {
		t.Fatal("accepted expired proposal")
	}
}
