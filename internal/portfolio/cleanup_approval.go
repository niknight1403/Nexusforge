package portfolio

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

type CleanupProposal struct {
	Repository string
	Target     string
	Action     CleanupAction
	Revision   string
}

func (p CleanupProposal) Fingerprint() (string, error) {
	if strings.TrimSpace(p.Repository) == "" || strings.TrimSpace(p.Target) == "" || strings.TrimSpace(p.Revision) == "" {
		return "", fmt.Errorf("repository, target and revision required")
	}
	if _, err := PlanCleanup(p.Action); err != nil {
		return "", err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}

type CleanupApprovalRecord struct {
	PlanFingerprint string
	ApproverID      string
}

// ValidateCleanupApprovalRecords checks record consistency only.
// Caller must authenticate approvers and verify provenance, expiry and backup separately.
// This function does not authorize execution.
func ValidateCleanupApprovalRecords(p CleanupProposal, records []CleanupApprovalRecord) error {
	fingerprint, err := p.Fingerprint()
	if err != nil {
		return err
	}
	decision, err := PlanCleanup(p.Action)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, record := range records {
		id := strings.TrimSpace(record.ApproverID)
		if id == "" || record.PlanFingerprint != fingerprint || seen[id] {
			return fmt.Errorf("invalid or duplicate approval record")
		}
		seen[id] = true
	}
	if len(seen) < decision.RequiredApprovals {
		return fmt.Errorf("insufficient approval records")
	}
	return nil
}
