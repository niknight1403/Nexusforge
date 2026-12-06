package portfolio

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
)

type Trigger string

const (
 Architecture Trigger = "PRE_PLAN_ARCHITECTURE"
 RepeatedError Trigger = "SAME_ERROR_TWICE"
 Security Trigger = "CRITICAL_SECURITY_PATH"
 MergeGate Trigger = "PRE_MERGE_FINAL_GATE"
)

type Policy struct {
 AdvisorCalls int `json:"advisor_calls"`
 Failures map[string][]string `json:"failures"`
}

func Fingerprint(command string, exitCode int, diagnostic string) string {
 data, _ := json.Marshal([]any{command, exitCode, diagnostic})
 sum := sha256.Sum256(data)
 return hex.EncodeToString(sum[:])
}

// RecordFailure records hashes only, never raw command output.
func (p *Policy) RecordFailure(step, fingerprint string) (string, error) {
 decoded, err := hex.DecodeString(fingerprint)
 if step == "" || err != nil || len(decoded) != 32 { return "", fmt.Errorf("invalid failure evidence") }
 if p.Failures == nil { p.Failures = make(map[string][]string) }
 history := p.Failures[step]
 if len(history) >= 2 { return "STOP", nil }
 history = append(history, fingerprint)
 p.Failures[step] = history
 if len(history) == 2 {
  if history[0] == history[1] { return "ESCALATE", nil }
  return "STOP", nil
 }
 return "RETRY", nil
}

// ReserveAdvisor must be called by the serialized orchestration coordinator.
func (p *Policy) ReserveAdvisor(trigger Trigger) bool {
 switch trigger {
 case Architecture, RepeatedError, Security, MergeGate:
 default: return false
 }
 if p.AdvisorCalls < 0 || p.AdvisorCalls >= 3 { return false }
 p.AdvisorCalls++
 return true
}
