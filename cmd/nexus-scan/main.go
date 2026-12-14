package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/niknight1403/Nexusforge/internal/ecosystem"
)

type repositoryList []string

func (r *repositoryList) String() string { return strings.Join(*r, ",") }
func (r *repositoryList) Set(value string) error {
	*r = append(*r, value)
	return nil
}

func run() error {
	output := flag.String("out", "data/nexus-graph.json", "Private graph file")
	owner := flag.String("owner", "", "GitHub owner to scan (read-only)")
	timeout := flag.Duration("timeout", 0, "Whole scan timeout (default: local 3m, GitHub 20m)")
	var repositories repositoryList
	flag.Var(&repositories, "repo", "GitHub owner/repository (repeatable, read-only)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: nexus-scan [-out FILE] owner/repository=/path/to/snapshot [...]")
		fmt.Fprintln(os.Stderr, "       nexus-scan [-out FILE] [-timeout 20m] -repo owner/repository [-repo owner/repository ...]")
		fmt.Fprintln(os.Stderr, "       nexus-scan [-out FILE] [-timeout 20m] -owner owner")
		flag.PrintDefaults()
	}
	flag.Parse()
	remote := len(repositories) > 0 || *owner != ""
	if remote && flag.NArg() != 0 {
		return fmt.Errorf("local snapshots and GitHub scans require separate exports")
	}
	if strings.TrimSpace(*output) == "" || *timeout < 0 {
		return fmt.Errorf("invalid output path or timeout")
	}
	if remote {
		explicitOutput := false
		flag.Visit(func(f *flag.Flag) {
			if f.Name == "out" {
				explicitOutput = true
			}
		})
		if !explicitOutput {
			*output = "data/nexus-github-graph.json"
		}
	}
	if *timeout == 0 {
		*timeout = 3 * time.Minute
		if remote {
			*timeout = 20 * time.Minute
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	if remote {
		token := os.Getenv("NEXUSFORGE_GITHUB_TOKEN")
		if strings.TrimSpace(token) == "" {
			token = os.Getenv("GITHUB_TOKEN")
		}
		g, err := ecosystem.ExportGitHubBatch(ctx, ecosystem.Client{Token: token}, *output, repositories, *owner)
		if err == nil {
			fmt.Printf("GitHub graph written: %d repositories, %d partial config scans. Evidence is not runtime verification.\n", g.Summary.TotalRepos, g.Summary.PartialRepos)
		}
		return err
	}
	inputs := make([]ecosystem.GraphInput, 0, flag.NArg())
	for _, arg := range flag.Args() {
		id, dir, ok := strings.Cut(arg, "=")
		if !ok {
			return fmt.Errorf("expected owner/repository=directory")
		}
		inputs = append(inputs, ecosystem.GraphInput{ID: id, Directory: dir})
	}
	g, err := ecosystem.ExportGraph(ctx, *output, inputs)
	if err == nil {
		fmt.Printf("Graph written: %d repositories, %d green hygiene checks. Evidence is not runtime verification.\n", g.Summary.TotalRepos, g.Summary.GreenRepos)
	}
	return err
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
