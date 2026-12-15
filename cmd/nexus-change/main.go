package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/niknight1403/Nexusforge/internal/ecosystem"
)

func run() error {
	directory := flag.String("checkout", "", "local Git checkout explicitly authorized for inspection")
	flag.Parse()
	if *directory == "" || flag.NArg() != 0 {
		return fmt.Errorf("usage: nexus-change -checkout DIRECTORY < approved-edits.json")
	}
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, (768<<10)+1))
	if err != nil || len(raw) > 768<<10 {
		return fmt.Errorf("input is missing or exceeds 768 KiB")
	}
	var in ecosystem.ChangeInput
	reader := json.NewDecoder(bytes.NewReader(raw))
	reader.DisallowUnknownFields()
	if reader.Decode(&in) != nil || reader.Decode(new(any)) != io.EOF {
		return fmt.Errorf("invalid edit manifest")
	}
	result, err := ecosystem.PrepareChange(context.Background(), *directory, in)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
