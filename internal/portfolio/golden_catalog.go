package portfolio

import "fmt"

// GoldenCatalog returns conservative starter files. It never writes to a repository.
// CI templates are separate from root templates and require explicit approval.
func GoldenCatalog(stack string) (map[string]string, string, error) {
 root := map[string]string{
  "README.md": "# Project\n\nDocument setup, tests and deployment here.\n",
  ".env.example": "# Document required environment variable names here. Never include credentials.\n",
  ".gitignore": ".env\n.env.*\n!.env.example\n",
 }
 var ci string
 switch stack {
 case "go":
  root[".gitignore"] += "coverage.out\n"
  ci = "name: Go checks\non: [push, pull_request]\npermissions:\n  contents: read\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/checkout@v4\n      - uses: actions/setup-go@v5\n        with:\n          go-version-file: go.mod\n      - run: go test ./...\n"
 case "node":
  root[".gitignore"] += "node_modules/\ndist/\n"
  ci = "name: Node checks\non: [push, pull_request]\npermissions:\n  contents: read\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/checkout@v4\n      - uses: actions/setup-node@v4\n        with:\n          node-version: '22'\n      - run: npm ci\n      - run: npm test\n"
 default:
  return nil, "", fmt.Errorf("unsupported or unreviewed stack")
 }
 return root, ci, nil
}
