package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/labdrian-ai/labdrian-sdd-overlay/telemetry"
)

func launchRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	head := strings.Repeat("a", 40)
	write := func(name, data string) {
		path := filepath.Join(repo, "edd", "review-results", "alpha", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(head[:12]+"-1.json", `{"binding":{"head":"`+head+`"},"rows":["default"],"reply":{"findings":[{"severity":"WARNING","location":"PRIVATE_SENTINEL.go:1","claim":"PRIVATE_SENTINEL"}]}}`)
	write(head[:12]+"-2.json", `{"binding":{"head":"`+head+`"},"rows":["risk-line"],"reply":{"findings":[{"severity":"CRITICAL","location":"PRIVATE_SENTINEL2.go:1","claim":"PRIVATE_SENTINEL"}]}}`)
	at, _ := time.Parse(time.RFC3339, "2026-12-10T10:00:00Z")
	old := readCommits
	readCommits = func(string) (map[string]telemetry.CommitInfo, error) {
		return map[string]telemetry.CommitInfo{head: {At: at, RiskKind: "items"}}, nil
	}
	t.Cleanup(func() { readCommits = old })
	return repo
}

func TestLaunchesHuman(t *testing.T) {
	repo := launchRepo(t)
	code, out, errText := invoke(t, "launches", "--repo", repo, "--since", "2026-12-09")
	if code != 0 || errText != "launches: commits=1 heads=1 not_in_history=0 before_since=0\n" {
		t.Fatalf("code=%d stderr=%q", code, errText)
	}
	got := squeeze(out)
	for _, want := range []string{
		"with a risk item 1 2 1 0/0/1/0 0/1/0/0 0/1/0/0 1 (1 severe)",
		"aaaaaaaaaaaa alpha 2026-12-10 2 1 0/0/1/0 0/1/0/0 0/1/0/0",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "PRIVATE_SENTINEL") {
		t.Fatal("the output holds the text of a finding")
	}
}

func TestLaunchesJSON(t *testing.T) {
	repo := launchRepo(t)
	code, out, _ := invoke(t, "launches", "--repo", repo, "--json")
	var r telemetry.LaunchReport
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Items.Heads != 1 || len(r.Rows) != 1 || strings.Contains(out, "PRIVATE_SENTINEL") {
		t.Fatalf("code=%d out=%s", code, out)
	}
}

func TestLaunchesRefusals(t *testing.T) {
	repo := launchRepo(t)
	for name, tc := range map[string]struct {
		args []string
		code int
	}{
		"a since that is not a day": {[]string{"--repo", repo, "--since", "soon"}, 2},
		"an argument":               {[]string{"--repo", repo, "extra"}, 2},
		"no results folder":         {[]string{"--repo", t.TempDir()}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			if code, _, _ := invoke(t, append([]string{"launches"}, tc.args...)...); code != tc.code {
				t.Fatalf("code=%d, want %d", code, tc.code)
			}
		})
	}
}
