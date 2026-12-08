package portfolio

import (
 "strings"
 "testing"
)

func TestGoldenCatalogSupportedStacks(t *testing.T) {
 for _, tc := range []struct{ stack, command, ignored string }{
  {"go", "go test ./...", "coverage.out"},
  {"node", "npm ci", "node_modules/"},
 } {
  t.Run(tc.stack, func(t *testing.T) {
   root, ci, err := GoldenCatalog(tc.stack)
   if err != nil { t.Fatal(err) }
   if len(root) != 3 || root["README.md"] == "" || root[".env.example"] == "" { t.Fatal("missing root template") }
   if !strings.Contains(root[".gitignore"], tc.ignored) || !strings.Contains(root[".gitignore"], "!.env.example") { t.Fatal("missing ignore rules") }
   if !strings.Contains(ci, tc.command) || !strings.Contains(ci, "contents: read") { t.Fatal("missing test command or least privilege") }
   for path := range root {
    if strings.HasPrefix(path, ".github/") || path == ".env" { t.Fatalf("unexpected root path: %s", path) }
   }
   root["README.md"] = "modified"
   fresh, _, err := GoldenCatalog(tc.stack)
   if err != nil || fresh["README.md"] == "modified" { t.Fatal("catalog shares mutable state") }
  })
 }
}

func TestGoldenCatalogRejectsUnreviewedStacks(t *testing.T) {
 for _, stack := range []string{"", "unknown", "../go", "GO"} {
  root, ci, err := GoldenCatalog(stack)
  if err == nil || root != nil || ci != "" { t.Fatalf("accepted unreviewed stack %q", stack) }
 }
}
