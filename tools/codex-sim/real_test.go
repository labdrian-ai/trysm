package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// realSandbox is a sandbox for a run that leaves the model to the account: a
// prepared CODEX_HOME and the items the fake does on each turn.
func realSandbox(t *testing.T, rest string, items ...string) *sandbox {
	t.Helper()
	env, err := json.Marshal(map[string]string{realEnv: "[" + strings.Join(items, ",") + "]"})
	if err != nil {
		t.Fatal(err)
	}
	s := newSandbox(t, `{"turns":[{}],"env":`+string(env)+rest+`}`)
	s.options.Real, s.options.CodexHome = true, filepath.Join(s.dir, "codex-home")
	if err := os.Mkdir(s.options.CodexHome, 0o700); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRunWithARealAccountSetsNoModelServer(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "secret")
	s := realSandbox(t, `,"model":"m1","approvals":[{"decision":"accept","contains":"marker-a"}]`,
		item("run", "c1", "touch marker-a"), item("run", "c2", "touch marker-b"))
	r := s.run(t)

	// The one the script does not foresee is refused and recorded, as without the flag.
	failuresContain(t, r, "unexpected request item/commandExecution/requestApproval", "marker-b")
	if len(r.Failures) != 1 {
		t.Errorf("failures = %q, want only the unexpected request", r.Failures)
	}
	if !reflect.DeepEqual(r.WorkFiles, []string{"marker-a"}) {
		t.Errorf("work files = %q, want only marker-a", r.WorkFiles)
	}
	args := strings.Join(r.Codex.Args, " ")
	for _, unwanted := range []string{"model_provider", "base_url", "requires_openai_auth"} {
		if strings.Contains(args, unwanted) {
			t.Errorf("args %q override the provider: %s", args, unwanted)
		}
	}
	for _, want := range []string{`model="m1"`, "analytics.enabled=false", "check_for_update_on_startup=false", "app-server"} {
		if !strings.Contains(args, want) {
			t.Errorf("args %q lack %s", args, want)
		}
	}
	if env := strings.Join(r.Env, "\n"); strings.Contains(env, "OPENAI_API_KEY") || !strings.Contains(env, "CODEX_HOME="+s.options.CodexHome) {
		t.Errorf("env = %q", r.Env)
	}
	if r.Requests != 0 || readFile(t, filepath.Join(s.options.Out, "requests.jsonl")) != "" {
		t.Errorf("requests to a model server: %d", r.Requests)
	}
}

func TestRunWithARealAccountNeedsACodexHomeAndNoResponses(t *testing.T) {
	for want, set := range map[string]func(s *sandbox){
		"-codex-home": func(s *sandbox) { s.options.CodexHome = "" },
		"responses": func(s *sandbox) {
			write(t, s.options.Script, `{"turns":[{}],"responses":{}}`, 0o600)
		},
		"of the user": func(s *sandbox) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			s.options.CodexHome = filepath.Join(home, ".codex")
		},
	} {
		s := realSandbox(t, "")
		set(s)
		_, err := run(context.Background(), s.options)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v", want, err)
		}
		for _, path := range []string{s.started, s.options.Out} {
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Errorf("%s: %s exists", want, path)
			}
		}
	}
}

func TestCommandWithARealAccountKeepsTheNetwork(t *testing.T) {
	s := realSandbox(t, "")
	h := &host{interfaces: []string{"lo", "eth0"}, bwrap: "/usr/bin/bwrap"}
	args := []string{"run", "-real", "-script", s.options.Script, "-out", s.options.Out, "-codex", s.options.Codex}

	code, _, errOut := invoke(t, h, args...)
	if code != 2 || !strings.Contains(errOut, "-codex-home") || h.replaced != nil {
		t.Errorf("no codex home: code %d, stderr %q, replaced with %q", code, errOut, h.replaced)
	}
	code, out, errOut := invoke(t, h, append(args, "-codex-home", s.options.CodexHome)...)
	if code != 0 || !strings.Contains(out, "passed") || h.replaced != nil {
		t.Errorf("code %d, stdout %q, stderr %q, replaced with %q", code, out, errOut, h.replaced)
	}
}
