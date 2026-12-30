package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
)

const realThread = `,"thread":{"sandbox":"workspace-write","approvalPolicy":"on-request"}`

// realSandbox is a sandbox for a run that leaves the model to the account: a
// prepared CODEX_HOME and the items the fake does on each turn.
func realSandbox(t *testing.T, rest string, items ...string) *sandbox {
	t.Helper()
	env, err := json.Marshal(map[string]string{realEnv: "[" + strings.Join(items, ",") + "]"})
	if err != nil {
		t.Fatal(err)
	}
	s := newSandbox(t, `{"turns":[{}],"env":`+string(env)+realThread+rest+`}`)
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
			write(t, s.options.Script, `{"turns":[{}],"responses":{}`+realThread+`}`, 0o600)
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

func TestRunWithARealAccountNeedsTheSandboxAndTheApprovalPolicy(t *testing.T) {
	for want, thread := range map[string]string{
		"thread.sandbox":        `{"approvalPolicy":"on-request"}`,
		"thread.approvalPolicy": `{"sandbox":"workspace-write"}`,
		"thread.sandbox\x20":    `{"sandbox":null,"approvalPolicy":"on-request"}`,
	} {
		s := realSandbox(t, "")
		write(t, s.options.Script, `{"turns":[{}],"thread":`+thread+`}`, 0o600)
		_, err := run(context.Background(), s.options)
		if err == nil || !strings.Contains(err.Error(), strings.TrimSpace(want)) {
			t.Errorf("%s: error = %v", thread, err)
		}
		if _, err := os.Stat(s.started); !os.IsNotExist(err) {
			t.Errorf("%s: codex was started", thread)
		}
	}
}

// The link counts also when it is dangling: Codex would write through it.
func TestRunWithARealAccountRefusesALoginThatLeadsToTheUsers(t *testing.T) {
	for name, present := range map[string]bool{"to a login": true, "dangling": false} {
		s := realSandbox(t, "")
		home := t.TempDir()
		t.Setenv("HOME", home)
		if err := os.Mkdir(filepath.Join(home, ".codex"), 0o700); err != nil {
			t.Fatal(err)
		}
		if present {
			write(t, filepath.Join(home, ".codex", "auth.json"), "{}", 0o600)
		}
		if err := os.Symlink(filepath.Join(home, ".codex", "auth.json"), filepath.Join(s.options.CodexHome, "auth.json")); err != nil {
			t.Fatal(err)
		}
		_, err := run(context.Background(), s.options)
		if err == nil || !strings.Contains(err.Error(), "of the user") {
			t.Errorf("%s: error = %v", name, err)
		}
		if _, err := os.Stat(s.started); !os.IsNotExist(err) {
			t.Errorf("%s: codex was started", name)
		}
	}
}

// A real run is bound to the life of the process that was started, so that
// Codex, logged in to an account, does not outlive a simulator that was killed.
func TestAKilledRealRunLeavesNoCodex(t *testing.T) {
	bwrap, err := exec.LookPath("bwrap")
	if err != nil || exec.Command(bwrap, "--unshare-pid", "--dev-bind", "/", "/", "--proc", "/proc", "--", "true").Run() != nil {
		t.Skip("needs a bwrap that can make a namespace of processes")
	}
	lock := filepath.Join(t.TempDir(), "lock")
	s := realSandbox(t, "", item("lock", "l", lock))
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(self, "run", "-real", "-script", s.options.Script, "-out", s.options.Out,
		"-codex", s.options.Codex, "-codex-home", s.options.CodexHome)
	cmd.Env = append(os.Environ(), commandEnv+"=1")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	if !waitFor(func() bool { _, err := os.Stat(lock + ".held"); return err == nil }) {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		t.Fatalf("the fake never held the lock: %s", stderr.String())
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(lock)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	// The kernel drops the lock only when the process that holds it has ended.
	if !waitFor(func() bool { return syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil }) {
		t.Error("codex is alive after the simulator was killed")
	}
}

func TestCommandWithARealAccountKeepsTheNetwork(t *testing.T) {
	s := realSandbox(t, "")
	h := &host{interfaces: []string{"lo", "eth0"}, bwrap: "/usr/bin/bwrap"}
	args := []string{"run", "-real", "-script", s.options.Script, "-out", s.options.Out, "-codex", s.options.Codex}

	// First it starts again under a bwrap that keeps the network, and whose
	// death ends everything under it.
	full := append(args, "-codex-home", s.options.CodexHome)
	code, _, _ := invoke(t, h, full...)
	want := append([]string{"/usr/bin/bwrap", "bwrap", "--die-with-parent", "--unshare-pid",
		"--dev-bind", "/", "/", "--proc", "/proc", "--", "/x/codex-sim"}, full...)
	if code != 2 || !reflect.DeepEqual(h.replaced, want) || !slices.Contains(h.env, boundEnv+"=1") {
		t.Errorf("code %d, replaced with %q, want %q", code, h.replaced, want)
	}
	if code, _, errOut := invoke(t, &host{interfaces: []string{"lo"}}, full...); code != 2 || !strings.Contains(errOut, "bwrap") {
		t.Errorf("no bwrap: code %d, stderr %q", code, errOut)
	}

	// Inside it.
	t.Setenv(boundEnv, "1")
	h.replaced = nil
	code, _, errOut := invoke(t, h, args...)
	if code != 2 || !strings.Contains(errOut, "-codex-home") || h.replaced != nil {
		t.Errorf("no codex home: code %d, stderr %q, replaced with %q", code, errOut, h.replaced)
	}
	code, out, errOut := invoke(t, h, full...)
	if code != 0 || !strings.Contains(out, "passed") || h.replaced != nil {
		t.Errorf("code %d, stdout %q, stderr %q, replaced with %q", code, out, errOut, h.replaced)
	}
}
