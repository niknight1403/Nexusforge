package server

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/niknight1403/Nexusforge/internal/ecosystem"
)

const restartToken = "roadmap-loopback-fixture"

func TestNexusForgeRoadmapProcess(t *testing.T) {
	if os.Getenv("NF_TEST_ROADMAP_CHILD") != "yes" {
		return
	}
	listen, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintln(os.Stdout, listen.Addr().String())
	if err = http.Serve(listen, (&API{Token: restartToken}).Handler()); err != nil {
		t.Fatal(err)
	}
}

func TestRoadmapTaskSurvivesProcessRestart(t *testing.T) {
	dir := t.TempDir()
	original, err := (ecosystem.Roadmap{Dir: dir}).Accept(ecosystem.Blueprint{
		Source: "fixture/source", Target: "fixture/target", Category: "event-stream-queue",
		Revision: strings.Repeat("a", 40), Status: "investigation-required",
		Evidence: []ecosystem.Evidence{{Path: "package.json", Dependency: "bullmq", Category: "event-stream-queue"}},
		Prompt:   "Inspect the fixture before implementing.",
	})
	if err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		func() {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			child := exec.CommandContext(ctx, executable, "-test.run=^TestNexusForgeRoadmapProcess$")
			child.Env = []string{"NF_TEST_ROADMAP_CHILD=yes", "NEXUSFORGE_ECOSYSTEM_DIR=" + dir}
			out, err := child.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err = child.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { cancel(); _ = child.Wait() }()
			port, err := bufio.NewReader(out).ReadString('\n')
			if err != nil {
				t.Fatal("could not read loopback address:", err)
			}
			host, _, err := net.SplitHostPort(strings.TrimSpace(port))
			if err != nil || host != "127.0.0.1" {
				t.Fatal("child did not provide a loopback address")
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+strings.TrimSpace(port)+"/api/ecosystem/roadmap", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("X-NexusForge-Token", restartToken)
			client := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{}}
			defer client.CloseIdleConnections()
			res, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			var data struct {
				Tasks []ecosystem.RoadmapTask `json:"tasks"`
			}
			if res.StatusCode != http.StatusOK || json.NewDecoder(res.Body).Decode(&data) != nil ||
				len(data.Tasks) != 1 || data.Tasks[0].ID != original.ID ||
				!data.Tasks[0].CreatedAt.Equal(original.CreatedAt) ||
				data.Tasks[0].Status != "planned" || data.Tasks[0].Blueprint.Prompt != original.Blueprint.Prompt {
				t.Fatal("persisted task did not survive fresh HTTP process")
			}
		}()
	}
}
