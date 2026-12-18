package ecosystem

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

var proposalOwner = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,38}$`)
var proposalRepository = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)
var proposalSHA256 = regexp.MustCompile(`^[a-f0-9]{64}$`)
var proposalRevision = regexp.MustCompile(`^[a-f0-9]{40}$`)

const (
	ProposalCreateRepository = "create_repository_and_push"
	ProposalPushExisting     = "push_existing_repository"
	ApprovalIntent           = "user_intent"
	ApprovalExecution        = "execution_confirmation"
)

type ProposalFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type WriteProposal struct {
	ID             string         `json:"proposal_id"`
	Owner          string         `json:"owner"`
	Repository     string         `json:"repository"`
	Operation      string         `json:"operation"`
	Visibility     string         `json:"visibility"`
	DefaultBranch  string         `json:"default_branch"`
	SourceRevision string         `json:"source_revision,omitempty"`
	ContentSHA256  string         `json:"content_sha256"`
	Files          []ProposalFile `json:"files"`
	CreatedAt      time.Time      `json:"created_at"`
	ExpiresAt      time.Time      `json:"expires_at"`
}

type ProposalApproval struct {
	ProposalDigest string    `json:"proposal_digest"`
	Kind           string    `json:"kind"`
	ApproverID     string    `json:"approver_id"`
	CreatedAt      time.Time `json:"created_at"`
}

func (p WriteProposal) Validate(now time.Time) error {
	if !proposalOwner.MatchString(p.Owner) || p.Owner != "niknight1403" {
		return errors.New("proposal owner is not the configured account")
	}
	if !proposalRepository.MatchString(p.Repository) || strings.Contains(p.Repository, "..") {
		return errors.New("invalid repository name")
	}
	if p.Operation != ProposalCreateRepository && p.Operation != ProposalPushExisting {
		return errors.New("unsupported proposal operation")
	}
	if p.Visibility != "private" && p.Visibility != "public" {
		return errors.New("invalid repository visibility")
	}
	if p.DefaultBranch == "" || len(p.DefaultBranch) > 120 || strings.ContainsAny(p.DefaultBranch, "\x00\r\n") {
		return errors.New("invalid default branch")
	}
	if p.Operation == ProposalPushExisting && !proposalRevision.MatchString(p.SourceRevision) {
		return errors.New("existing repository proposals require an exact source revision")
	}
	if !proposalSHA256.MatchString(p.ContentSHA256) || len(p.Files) == 0 || len(p.Files) > 1000 {
		return errors.New("content digest and bounded file list required")
	}
	seen := make(map[string]bool, len(p.Files))
	for _, file := range p.Files {
		if file.Path == "" || len(file.Path) > 240 || strings.HasPrefix(file.Path, "/") || strings.Contains(file.Path, "..") || seen[file.Path] || !proposalSHA256.MatchString(file.SHA256) {
			return errors.New("invalid or duplicate proposal file")
		}
		seen[file.Path] = true
	}
	if p.CreatedAt.IsZero() || p.ExpiresAt.IsZero() || !p.ExpiresAt.After(p.CreatedAt) || p.ExpiresAt.Sub(p.CreatedAt) > 24*time.Hour || !now.Before(p.ExpiresAt) {
		return errors.New("proposal is expired or has an invalid lifetime")
	}
	return nil
}

func (p WriteProposal) Digest() (string, error) {
	copy := p
	copy.Files = append([]ProposalFile(nil), p.Files...)
	sort.Slice(copy.Files, func(i, j int) bool { return copy.Files[i].Path < copy.Files[j].Path })
	data, err := json.Marshal(copy)
	if err != nil {
		return "", fmt.Errorf("marshal proposal: %w", err)
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}

func ValidateWriteApprovals(p WriteProposal, approvals []ProposalApproval, now time.Time) error {
	if err := p.Validate(now); err != nil {
		return err
	}
	digest, err := p.Digest()
	if err != nil {
		return err
	}
	seen := make(map[string]bool, len(approvals))
	kinds := make(map[string]bool, 2)
	for _, approval := range approvals {
		if approval.ProposalDigest != digest || approval.ApproverID == "" || approval.Kind != ApprovalIntent && approval.Kind != ApprovalExecution || seen[approval.ApproverID] || approval.CreatedAt.IsZero() || approval.CreatedAt.After(now) || approval.CreatedAt.Before(p.CreatedAt) || approval.CreatedAt.After(p.ExpiresAt) {
			return errors.New("invalid or duplicate proposal approval")
		}
		seen[approval.ApproverID] = true
		kinds[approval.Kind] = true
	}
	if !kinds[ApprovalIntent] || !kinds[ApprovalExecution] {
		return errors.New("two independent approval kinds required")
	}
	return nil
}
