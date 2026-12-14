package ecosystem

import (
	"context"
	"errors"
	"sort"
	"strings"
)

// GitHubGraphBatch has its own format identifier. The existing local Graph
// schema and single-repository API response remain unchanged.
type GitHubGraphBatch struct {
	Format        string        `json:"format"`
	SchemaVersion string        `json:"schemaVersion"`
	Repositories  []GitHubGraph `json:"repositories"`
	Summary       struct {
		TotalRepos   int `json:"totalRepos"`
		PartialRepos int `json:"partialRepos"`
	} `json:"summary"`
}

func validateBatchSelection(names []string, owner string) error {
	if (len(names) == 0) == (owner == "") || len(names) > 200 {
		return errors.New("select 1 to 200 repositories or one owner")
	}
	if owner != "" && (!repoPart.MatchString(owner) || owner == "." || owner == "..") {
		return errors.New("invalid owner")
	}
	seen := map[string]bool{}
	for _, name := range names {
		key := strings.ToLower(name)
		if !validGraphID(name) || seen[key] {
			return errors.New("invalid or duplicate repository selection")
		}
		seen[key] = true
	}
	return nil
}

func selectBatchRepositories(inventory Inventory, names []string, owner string) ([]Repository, error) {
	want := map[string]bool{}
	for _, name := range names {
		want[strings.ToLower(name)] = true
	}
	out := make([]Repository, 0)
	for _, repo := range inventory.Repositories {
		if !validGraphID(repo.FullName) {
			return nil, errors.New("invalid repository inventory")
		}
		key := strings.ToLower(repo.FullName)
		repoOwner, _, _ := strings.Cut(repo.FullName, "/")
		if want[key] || (owner != "" && strings.EqualFold(owner, repoOwner)) {
			out = append(out, repo)
			delete(want, key)
		}
	}
	if len(want) != 0 || len(out) == 0 || len(out) > 200 {
		return nil, errors.New("repository selection unavailable or exceeds scan limit")
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].FullName) < strings.ToLower(out[j].FullName)
	})
	return out, nil
}

// ExportGitHubBatch reads only repositories visible to the supplied credential.
// A failed scan leaves any previous output intact. Partial config coverage is
// preserved explicitly for each repository; it is not runtime verification.
func ExportGitHubBatch(ctx context.Context, c Client, output string, names []string, owner string) (GitHubGraphBatch, error) {
	if strings.TrimSpace(output) == "" {
		return GitHubGraphBatch{}, errors.New("empty output path")
	}
	if err := validateBatchSelection(names, owner); err != nil {
		return GitHubGraphBatch{}, err
	}
	inventory, err := c.Discover(ctx)
	if err != nil {
		return GitHubGraphBatch{}, err
	}
	repos, err := selectBatchRepositories(inventory, names, owner)
	if err != nil {
		return GitHubGraphBatch{}, err
	}
	g := GitHubGraphBatch{
		Format: "nexusforge-github-graph", SchemaVersion: "1.0.0",
		Repositories: make([]GitHubGraph, 0, len(repos)),
	}
	for _, repo := range repos {
		if err := ctx.Err(); err != nil {
			return GitHubGraphBatch{}, err
		}
		record, err := c.ReadGitHubGraph(ctx, repo, "")
		if err != nil {
			return GitHubGraphBatch{}, err
		}
		g.Repositories = append(g.Repositories, record)
		if record.Status == "partial" {
			g.Summary.PartialRepos++
		}
	}
	g.Summary.TotalRepos = len(g.Repositories)
	if err := writePrivateGraph(ctx, output, g); err != nil {
		return GitHubGraphBatch{}, err
	}
	return g, nil
}
