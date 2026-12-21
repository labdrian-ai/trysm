package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/telemetry"
)

func skillRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	line := func(id, when, content string, input int) string {
		return `{"type":"assistant","sessionId":"s1","timestamp":"` + when + `","message":{"id":"` + id + `","model":"m","content":[` + content + `],"usage":{"input_tokens":` + itoa(input) + `,"output_tokens":1}}}` + "\n"
	}
	skill := `{"type":"tool_use","id":"t1","name":"Skill","input":{"skill":"trysm:close","args":"PRIVATE_SENTINEL"}}`
	log := line("a", "2026-12-10T10:00:00Z", `{"type":"text","text":"PRIVATE_SENTINEL"}`, 1000) +
		line("b", "2026-12-10T10:05:00Z", skill, 2000) +
		line("c", "2026-12-10T10:06:00Z", `{"type":"tool_use","id":"t2","name":"AskUserQuestion","input":{}}`, 4000) +
		line("d", "2026-12-10T12:00:00Z", `{"type":"text","text":"x"}`, 8000)
	dir := filepath.Join(root, "-home-x-repo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "s1.jsonl"), []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestSkillsHuman(t *testing.T) {
	root := skillRoot(t)
	code, out, errText := invoke(t, "skills", "--claude-root", root, "--project", "repo", "--since", "2026-12-10")
	if code != 0 || !strings.HasSuffix(errText, "skills: calls=4 of 4\n") {
		t.Fatalf("code=%d stderr=%q", code, errText)
	}
	got := squeeze(out)
	for _, want := range []string{
		"close 1 2 6k 6k 0 0%",
		"2026-12-10T10:05 close 1 idle 2 6k 0 1",
		"audit 0 0 0 - 0 -",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "PRIVATE_SENTINEL") {
		t.Fatal("the output holds conversation content")
	}
}

func TestSkillsJSONAndSkillFlag(t *testing.T) {
	root := skillRoot(t)
	code, out, _ := invoke(t, "skills", "--claude-root", root, "--skill", "close", "--json")
	var r telemetry.SkillRunReport
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil || len(r.Skills) != 1 || r.Skills[0].Skill != "close" || len(r.Runs) != 1 || r.Runs[0].Usage.Asks != 1 {
		t.Fatalf("code=%d out=%s", code, out)
	}
	if strings.Contains(out, "PRIVATE_SENTINEL") {
		t.Fatal("the output holds conversation content")
	}
}

func TestSkillsRefusals(t *testing.T) {
	root := skillRoot(t)
	for name, tc := range map[string]struct {
		args []string
		code int
	}{
		"a since that is not a day": {[]string{"--since", "soon"}, 2},
		"an argument":               {[]string{"extra"}, 2},
		"no call of the project":    {[]string{"--project", "nothing-like-it"}, 1},
		"a missing log root":        {[]string{"--claude-root", filepath.Join(root, "missing")}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			args := append([]string{"skills", "--claude-root", root}, tc.args...)
			if name == "a missing log root" {
				args = append([]string{"skills"}, tc.args...)
			}
			if code, _, _ := invoke(t, args...); code != tc.code {
				t.Fatalf("code=%d, want %d", code, tc.code)
			}
		})
	}
}
