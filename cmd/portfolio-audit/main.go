package main

import (
 "context"
 "encoding/json"
 "fmt"
 "os"
 "os/signal"
 "time"

 "github.com/niknight1403/Nexusforge/internal/portfolio"
)

func run() error {
 owner := os.Getenv("NEXUSFORGE_GITHUB_OWNER")
 token := os.Getenv("NEXUSFORGE_GITHUB_TOKEN")
 if owner == "" || token == "" {
  return fmt.Errorf("portfolio owner and read-only GitHub credential required")
 }
 ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
 defer stop()
 ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
 defer cancel()
 repos, err := portfolio.Inventory(ctx, owner, token)
 if err != nil { return err }
 if len(repos)==0 { return fmt.Errorf("no visible repositories for owner") }
 audits, err := portfolio.AuditSwarm(ctx, repos, portfolio.GitHubAudit(token))
 if err != nil { return fmt.Errorf("portfolio audit interrupted") }
 failed := 0
 for _, audit := range audits { if audit.Error != "" { failed++ } }
 // Output only counts, never private repository names or credentials.
 report := struct {
  Repositories int `json:"repositories"`
  Audited int `json:"audited"`
  Failed int `json:"failed"`
 }{len(repos), len(audits)-failed, failed}
 if err := json.NewEncoder(os.Stdout).Encode(report); err != nil { return fmt.Errorf("report output failed") }
 if failed != 0 { return fmt.Errorf("portfolio audit incomplete") }
 return nil
}

func main() {
 if err := run(); err != nil {
  fmt.Fprintln(os.Stderr, err)
  os.Exit(1)
 }
}
