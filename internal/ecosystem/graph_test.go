package ecosystem

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func graphFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	d := t.TempDir()
	for name, content := range files {
		p := filepath.Join(d, name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-f", "."}, {"-c", "user.email=fixture@example.invalid", "-c", "user.name=Fixture", "commit", "-qm", "test"}} {
		if data, err := exec.Command("git", append([]string{"-C", d}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("fixture git: %v: %s", err, data)
		}
	}
	return d
}

func TestGraphEvidenceAndReproducibility(t *testing.T) {
	a := graphFixture(t, map[string]string{
		"package.json": `{"dependencies":{"expo":"~52","ollama":"https://must-not-appear.invalid/path","pg":"8","stripe":"18"}}`,
		"README.md":    "", ".gitignore": "", ".env.example": "", ".github/workflows/check.yml": "on: push",
		".env": "sensitive-fixture-value", ".env.production": "sensitive-fixture-value", "app/_layout.tsx": "",
	})
	b := graphFixture(t, map[string]string{"go.mod": "module example.invalid/test\n", "README.md": ""})
	out := filepath.Join(t.TempDir(), "data", "nexus-graph.json")
	inputs := []GraphInput{{"test/Go", b}, {"test/Expo", a}}
	g, err := ExportGraph(context.Background(), out, inputs)
	if err != nil {
		t.Fatal(err)
	}
	r := g.Repos[0]
	if r.ID != "test/Expo" || r.Hygiene.Status != "fail" || r.Hygiene.SensitiveFiles != 2 ||
		!reflect.DeepEqual(r.Hygiene.LeakedEnvFiles, []string{".env", ".env.*"}) ||
		!reflect.DeepEqual(r.Capabilities, []string{"ci-github-actions", "llm-routing", "mobile-expo", "payment-integration", "postgres-db"}) {
		t.Fatalf("unexpected evidence: %+v", r)
	}
	if err := os.WriteFile(filepath.Join(a, "package.json"), []byte("not committed"), 0600); err != nil {
		t.Fatal(err)
	}
	first, _ := os.ReadFile(out)
	if _, err := ExportGraph(context.Background(), out, []GraphInput{inputs[1], inputs[0]}); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(out)
	info, err := os.Stat(out)
	if err != nil || info.Mode().Perm() != 0600 || !bytes.Equal(first, second) ||
		bytes.Contains(first, []byte("sensitive-fixture-value")) || bytes.Contains(first, []byte("must-not-appear")) {
		t.Fatal("snapshot is not private, deterministic and redacted")
	}
}

func TestGraphFailurePreservesOutput(t *testing.T) {
	dir := graphFixture(t, map[string]string{"package.json": "{broken"})
	out := filepath.Join(t.TempDir(), "graph.json")
	if err := os.WriteFile(out, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportGraph(context.Background(), out, []GraphInput{{"test/broken", dir}}); err == nil {
		t.Fatal("malformed package accepted")
	}
	got, _ := os.ReadFile(out)
	if string(got) != "previous" {
		t.Fatal("previous graph overwritten")
	}
	dir = graphFixture(t, map[string]string{"README.md": "", "nested/file": ""})
	if _, err := BuildGraph(context.Background(), []GraphInput{{"test/ok", filepath.Join(dir, "nested")}}); err == nil {
		t.Fatal("implicit parent repo accepted")
	}
	if _, err := BuildGraph(context.Background(), []GraphInput{{"test/ok", dir}, {"TEST/OK", dir}}); err == nil {
		t.Fatal("duplicate id accepted")
	}
}

func TestGraphNestedAndroidPaths(t *testing.T) {
	dir := graphFixture(t, map[string]string{
		"android/app/build.gradle.kts": "",
		"android/build.gradle": "",
		"android/app/src/main/AndroidManifest.xml": "",
	})
	g, err := BuildGraph(context.Background(), []GraphInput{{"test/Android", dir}})
	if err != nil {
		t.Fatal(err)
	}
	r := g.Repos[0]
	if !reflect.DeepEqual(r.Stack, []string{"Gradle", "Gradle Kotlin DSL"}) ||
		!reflect.DeepEqual(r.Entrypoints, []string{"android/app/src/main/AndroidManifest.xml"}) {
		t.Fatalf("nested Android evidence missing: %+v", r)
	}
}

func TestGraphRoutingEvidenceIsStaticAndRedacted(t *testing.T) {
	dir := graphFixture(t, map[string]string{
		"compose.litellm.yaml": "private-fixture-config",
		"config/litellm/config.yaml": "private-fixture-config",
		"package.json": `{"dependencies":{"openai":"https://must-not-appear.invalid/path"}}`,
	})
	out := filepath.Join(t.TempDir(), "graph.json")
	g, err := ExportGraph(context.Background(), out, []GraphInput{{"test/Router", dir}})
	if err != nil {
		t.Fatal(err)
	}
	r := g.Repos[0]
	if !reflect.DeepEqual(r.Capabilities, []string{"llm-routing"}) ||
		!reflect.DeepEqual(r.Evidence, []Evidence{{Path: "package.json", Dependency: "openai", Category: "llm-routing"}}) ||
		g.Summary.Capabilities["llm-routing"] != 1 {
		t.Fatalf("unexpected routing evidence: %+v", r)
	}
	raw, err := os.ReadFile(out)
	if err != nil || bytes.Contains(raw, []byte("private-fixture-config")) ||
		bytes.Contains(raw, []byte("must-not-appear")) {
		t.Fatal("private configuration or dependency version leaked")
	}
}

func TestGraphRoutingConfigPathOnly(t *testing.T) {
	dir := graphFixture(t, map[string]string{"compose.litellm.yaml": "not a verified route"})
	g, err := BuildGraph(context.Background(), []GraphInput{{"test/Config", dir}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g.Repos[0].Capabilities, []string{"llm-routing"}) ||
		len(g.Repos[0].Evidence) != 0 {
		t.Fatal("configuration path was not separated from dependency evidence")
	}
}
