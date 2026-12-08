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

func run() error {
	output := flag.String("out", "data/nexus-graph.json", "Private graph file")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: nexus-scan [-out FILE] owner/repository=/path/to/snapshot [...]")
	}
	flag.Parse()
	if strings.TrimSpace(*output) == "" {
		return fmt.Errorf("empty output path")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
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
