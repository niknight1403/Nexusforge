package ecosystem

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// GraphInput is a repository ID and a local checkout or pre-fetched bare snapshot.
type GraphInput struct{ ID, Directory string }

type GraphHygiene struct {
	HasReadme      bool     `json:"hasReadme"`
	HasGitignore   bool     `json:"hasGitignore"`
	HasEnvExample  bool     `json:"hasEnvExample"`
	HasCIWorkflow  bool     `json:"hasCiWorkflow"`
	LeakedEnvFiles []string `json:"leakedEnvFiles"`
	SensitiveFiles int      `json:"sensitiveFiles"`
	BuildArtifacts int      `json:"buildArtifacts"`
	Status         string   `json:"status"`
}

type GraphRepo struct {
	ID           string       `json:"id"`
	Revision     string       `json:"revision"`
	Stack        []string     `json:"stack"`
	Entrypoints  []string     `json:"entrypoints"`
	Capabilities []string     `json:"capabilities"`
	Evidence     []Evidence   `json:"dependencyEvidence"`
	Hygiene      GraphHygiene `json:"hygiene"`
}

type Graph struct {
	SchemaVersion string      `json:"schemaVersion"`
	Repos         []GraphRepo `json:"repos"`
	Summary       struct {
		TotalRepos   int            `json:"totalRepos"`
		GreenRepos   int            `json:"greenRepos"`
		Capabilities map[string]int `json:"capabilities"`
	} `json:"summary"`
}

type limitedGraphOutput struct {
	bytes.Buffer
	limit int
}

func (b *limitedGraphOutput) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.Len() {
		return 0, errors.New("Git output exceeds scan limit")
	}
	return b.Buffer.Write(p)
}

func graphGit(ctx context.Context, dir string, limit int, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"--no-pager", "--no-replace-objects", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null", "-C", dir}, args...)...)
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_OPTIONAL_LOCKS=0", "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL=")
	b := &limitedGraphOutput{limit: limit}
	cmd.Stdout = b
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return nil, errors.New("Git snapshot unavailable or exceeds scan limits")
	}
	return b.Bytes(), nil
}

func validGraphID(id string) bool {
	parts := strings.Split(id, "/")
	if len(id) > 160 || len(parts) != 2 {
		return false
	}
	for _, p := range parts {
		if !repoPart.MatchString(p) || p == "." || p == ".." {
			return false
		}
	}
	return true
}

var graphEntrypoints = map[string]bool{
	"cmd/nexusforge/main.go": true, "server/index.ts": true, "server/main.ts": true,
	"src/index.ts": true, "index.js": true, "index.html": true, "App.tsx": true,
	"app/_layout.tsx": true, "main.py": true, "app.py": true, "src/main.rs": true,
	"lib/main.dart": true, "android-app/app/src/main/AndroidManifest.xml": true,
	"app/src/main/AndroidManifest.xml": true, "android/app/src/main/AndroidManifest.xml": true, "manage.py": true,
}

func scanGraphRepo(ctx context.Context, in GraphInput) (GraphRepo, error) {
	prefix, err := graphGit(ctx, in.Directory, 4096, "rev-parse", "--show-prefix")
	if err != nil || len(bytes.TrimSpace(prefix)) != 0 {
		return GraphRepo{}, errors.New("input must be a Git root or bare Git snapshot")
	}
	rev, err := graphGit(ctx, in.Directory, 128, "rev-parse", "--verify", "HEAD^{commit}")
	revision := strings.TrimSpace(string(rev))
	if err != nil || !revisionPattern.MatchString(revision) {
		return GraphRepo{}, errors.New("cannot resolve a SHA-1 snapshot")
	}
	tree, err := graphGit(ctx, in.Directory, 16<<20, "ls-tree", "-r", "-z", "--full-tree", revision)
	if err != nil {
		return GraphRepo{}, err
	}
	var entries []graphEntry
	for _, entry := range bytes.Split(tree, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		meta, p, ok := strings.Cut(string(entry), "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 3 {
			return GraphRepo{}, errors.New("invalid Git tree entry")
		}
		entries = append(entries, graphEntry{Path: p, Mode: fields[0], Type: fields[1], SHA: fields[2]})
	}
	return analyzeGraphRepo(in.ID, revision, entries, func(entry graphEntry) ([]byte, error) {
		return graphGit(ctx, in.Directory, 1<<20, "cat-file", "blob", entry.SHA)
	})
}

type graphEntry struct {
	Path string `json:"path"`
	Mode string `json:"mode"`
	Type string `json:"type"`
	SHA  string `json:"sha"`
	Size int    `json:"size"`
}

func (e graphEntry) regular() bool {
	return e.Type == "blob" && (e.Mode == "100644" || e.Mode == "100755")
}

func isGraphWorkflow(p string) bool {
	return strings.HasPrefix(p, ".github/workflows/") && strings.Count(p, "/") == 2 &&
		(strings.HasSuffix(p, ".yaml") || strings.HasSuffix(p, ".yml"))
}

func analyzeGraphRepo(id, revision string, entries []graphEntry, read func(graphEntry) ([]byte, error)) (GraphRepo, error) {
	r := GraphRepo{ID: id, Revision: revision, Stack: []string{},
		Entrypoints: []string{}, Capabilities: []string{}, Evidence: []Evidence{}}
	r.Hygiene.LeakedEnvFiles = []string{}
	stacks, caps, envKinds := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, entry := range entries {
		p := entry.Path
		name := strings.ToLower(path.Base(p))
		example := p == ".env.example"
		if strings.HasPrefix(name, ".env.") || name == ".env" {
			if !example {
				r.Hygiene.SensitiveFiles++
				kind := ".env.*"
				if name == ".env" {
					kind = ".env"
				}
				envKinds[kind] = true
			}
		} else if strings.HasPrefix(name, "id_rsa") || strings.HasPrefix(name, "credentials") ||
			strings.HasPrefix(name, "secrets") || strings.HasSuffix(name, ".pem") ||
			strings.HasSuffix(name, ".key") || strings.HasSuffix(name, ".jks") ||
			strings.HasSuffix(name, ".keystore") || strings.HasSuffix(name, ".p12") {
			r.Hygiene.SensitiveFiles++
		}
		for _, part := range strings.Split(strings.ToLower(p), "/") {
			if part == "node_modules" || part == "dist" || part == "build" || part == "__pycache__" || part == ".gradle" || strings.HasSuffix(part, ".apk") {
				r.Hygiene.BuildArtifacts++
				break
			}
		}
		if !entry.regular() {
			continue
		}
		if graphEntrypoints[p] {
			r.Entrypoints = append(r.Entrypoints, p)
		}
		switch p {
		case "README.md", "README", "README.rst", "README.adoc":
			r.Hygiene.HasReadme = true
		case ".gitignore":
			r.Hygiene.HasGitignore = true
		case ".env.example":
			r.Hygiene.HasEnvExample = true
		case "go.mod":
			stacks["Go"] = true
		case "pyproject.toml", "requirements.txt":
			stacks["Python"] = true
		case "Cargo.toml":
			stacks["Rust"] = true
		case "pubspec.yaml":
			stacks["Flutter"] = true
		case "Dockerfile", "compose.yaml", "docker-compose.yml":
			caps["container-config"] = true
		case "compose.litellm.yaml", "config/litellm/config.yaml":
			// Fixed configuration paths are static signals, not proof of a live route.
			caps["llm-routing"] = true
		case "app/build.gradle.kts", "android-app/app/build.gradle.kts", "android/app/build.gradle.kts", "android/build.gradle.kts", "build.gradle.kts":
			stacks["Gradle Kotlin DSL"] = true
		case "app/build.gradle", "android-app/app/build.gradle", "android/app/build.gradle", "android/build.gradle", "build.gradle":
			stacks["Gradle"] = true
		case "package.json":
			if !revisionPattern.MatchString(entry.SHA) {
				return r, errors.New("invalid package manifest object")
			}
			data, err := read(entry)
			if err != nil {
				return r, err
			}
			a, err := AnalyzePackageJSON(data)
			if err != nil {
				return r, ErrInvalidGraphManifest
			}
			r.Evidence = graphPackageEvidence(data, a.Evidence)
			for _, e := range r.Evidence {
				caps[e.Category] = true
			}
			for _, s := range a.Stack {
				stacks[s] = true
			}
			if stacks["Expo"] {
				caps["mobile-expo"] = true
			}
		}
		if isGraphWorkflow(p) {
			r.Hygiene.HasCIWorkflow = true
			caps["ci-github-actions"] = true
		}
	}
	r.Stack = graphKeys(stacks)
	r.Capabilities = graphKeys(caps)
	r.Hygiene.LeakedEnvFiles = graphKeys(envKinds)
	sort.Strings(r.Entrypoints)
	r.Hygiene.Status = "green"
	if !r.Hygiene.HasReadme || !r.Hygiene.HasGitignore || !r.Hygiene.HasCIWorkflow {
		r.Hygiene.Status = "warn"
	}
	if r.Hygiene.SensitiveFiles > 0 || r.Hygiene.BuildArtifacts > 0 {
		r.Hygiene.Status = "fail"
	}
	return r, nil
}

// Use only known package names. Never export versions (which can carry private
// registry URLs), arbitrary manifest keys or any source text.
func graphPackageEvidence(data []byte, base []Evidence) []Evidence {
	var p struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	_ = json.Unmarshal(data, &p) // The shared analyzer already validated this structure.
	for dep, category := range map[string]string{
		"openrouter": "llm-routing", "@openrouter/sdk": "llm-routing", "ollama": "llm-routing",
		"openai": "llm-routing", "@openrouter/ai-sdk-provider": "llm-routing",
		"pg": "postgres-db", "postgres": "postgres-db", "readable-stream": "event-stream",
	} {
		if _, ok := p.Dependencies[dep]; ok {
			base = append(base, Evidence{Path: "package.json", Dependency: dep, Category: category})
		}
	}
	sort.Slice(base, func(i, j int) bool { return base[i].Dependency < base[j].Dependency })
	return base
}

func graphKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// BuildGraph derives deterministic evidence from committed trees. Failed
// inputs do not yield a partial graph, even if other scans could succeed.
func BuildGraph(ctx context.Context, inputs []GraphInput) (Graph, error) {
	g := Graph{SchemaVersion: "1.0.0", Repos: []GraphRepo{}}
	g.Summary.Capabilities = make(map[string]int)
	if len(inputs) == 0 || len(inputs) > 200 {
		return Graph{}, errors.New("pass 1 to 200 repository inputs")
	}
	seen := map[string]bool{}
	for i, in := range inputs {
		id := strings.ToLower(in.ID)
		if !validGraphID(in.ID) || seen[id] || strings.TrimSpace(in.Directory) == "" {
			return Graph{}, fmt.Errorf("invalid or duplicate repository input %d", i+1)
		}
		seen[id] = true
		r, err := scanGraphRepo(ctx, in)
		if err != nil {
			return Graph{}, fmt.Errorf("input %d: %w", i+1, err)
		}
		g.Repos = append(g.Repos, r)
		if r.Hygiene.Status == "green" {
			g.Summary.GreenRepos++
		}
		for _, c := range r.Capabilities {
			g.Summary.Capabilities[c]++
		}
	}
	sort.Slice(g.Repos, func(i, j int) bool { return strings.ToLower(g.Repos[i].ID) < strings.ToLower(g.Repos[j].ID) })
	g.Summary.TotalRepos = len(g.Repos)
	return g, nil
}

// ExportGraph only persists a freshly built graph in its typed schema.
func ExportGraph(ctx context.Context, output string, inputs []GraphInput) (Graph, error) {
	g, err := BuildGraph(ctx, inputs)
	if err != nil {
		return Graph{}, err
	}
	if err := writePrivateGraph(ctx, output, g); err != nil {
		return Graph{}, err
	}
	return g, nil
}

func writePrivateGraph(ctx context.Context, output string, g any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	parent := filepath.Dir(output)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return errors.New("cannot create graph directory")
	}
	f, err := os.CreateTemp(parent, ".nexus-graph-*")
	if err != nil {
		return errors.New("cannot open temporary graph")
	}
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err = enc.Encode(g); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return errors.New("cannot write graph")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), output); err != nil {
		return errors.New("cannot publish graph")
	}
	return nil
}
