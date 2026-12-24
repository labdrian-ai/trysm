package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type sandbox struct {
	dir     string
	options options
	started string // the fake touches it when it starts
}

// newSandbox writes a script and a fake codex in a temporary folder.
func newSandbox(t *testing.T, script string) *sandbox {
	t.Helper()
	dir := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	started := filepath.Join(dir, "started")
	wrapper := fmt.Sprintf("#!/bin/sh\n: > %q\nCODEX_SIM_FAKE=1 exec %q \"$@\"\n", started, self)
	write(t, filepath.Join(dir, "codex"), wrapper, 0o700)
	write(t, filepath.Join(dir, "script.json"), script, 0o600)
	return &sandbox{dir: dir, started: started, options: options{
		Script: filepath.Join(dir, "script.json"), Out: filepath.Join(dir, "out"), Codex: filepath.Join(dir, "codex"),
		Timeout: 20 * time.Second, Settle: 50 * time.Millisecond,
	}}
}

func write(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// run runs the sandbox and returns the record as it was written to disk.
func (s *sandbox) run(t *testing.T) record {
	t.Helper()
	got, err := run(context.Background(), s.options)
	if err != nil {
		t.Fatal(err)
	}
	var written record
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(s.options.Out, "record.json"))), &written); err != nil {
		t.Fatal(err)
	}
	if written.OK != got.OK || !reflect.DeepEqual(written.Failures, got.Failures) {
		t.Fatalf("record.json says %v %q, run returned %v %q", written.OK, written.Failures, got.OK, got.Failures)
	}
	return written
}

func item(kind, id, text string) string {
	return fmt.Sprintf(`{"type":%q,"call_id":%q,"text":%q}`, kind, id, text)
}

const done = `[{"type":"message"}]`

func scriptOf(main, rest string) string {
	return `{"turns":[{"input":[{"type":"text","text":"go"}]}],"responses":{"main":[` + main + `]}` + rest + `}`
}

func failuresContain(t *testing.T, r record, want ...string) {
	t.Helper()
	all := strings.Join(r.Failures, "\n")
	if r.OK {
		t.Errorf("the run passed; want failures %q", want)
	}
	for _, w := range want {
		if !strings.Contains(all, w) {
			t.Errorf("failures %q lack %q", r.Failures, w)
		}
	}
}

var twoCommands = scriptOf(
	"["+item("run", "c1", "echo one > marker-a")+"],["+item("run", "c2", "echo two > marker-b")+"],"+done,
	`,"approvals":[{"decision":"accept","contains":"marker-a"},{"decision":"refuse","contains":"marker-b"}]`)

func TestRunAcceptsOneCommandAndRefusesTheOther(t *testing.T) {
	s := newSandbox(t, twoCommands)
	r := s.run(t)
	if !r.OK || len(r.Failures) != 0 {
		t.Fatalf("failures: %q", r.Failures)
	}
	var got []string
	for _, a := range r.Approvals {
		got = append(got, fmt.Sprintf("%s %s %v %s", a.Method, a.Decision, a.Expected, a.Response))
	}
	want := []string{
		`item/commandExecution/requestApproval accept true {"decision":"accept"}`,
		`item/commandExecution/requestApproval refuse true {"decision":"decline"}`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("approvals = %q, want %q", got, want)
	}
	if !reflect.DeepEqual(r.WorkFiles, []string{"marker-a"}) {
		t.Errorf("work files = %q, want only marker-a", r.WorkFiles)
	}
	requests := strings.Split(strings.TrimSpace(readFile(t, filepath.Join(s.options.Out, "requests.jsonl"))), "\n")
	if len(requests) != 3 || r.Requests != 3 || !strings.Contains(requests[0], `"body":"{\"thread\":\"T0\"}"`) {
		t.Errorf("requests recorded: %d %q", r.Requests, requests)
	}
	messages := readFile(t, filepath.Join(s.options.Out, "messages.jsonl"))
	for _, want := range []string{`"dir":"send"`, `"method":"turn/start"`, `"dir":"recv"`, `"method":"turn/completed"`, `"decision":"decline"`} {
		if !strings.Contains(messages, want) {
			t.Errorf("messages.jsonl lacks %s", want)
		}
	}
	if r.Codex.Version != "codex-cli fake" || r.ThreadID != "T0" || !reflect.DeepEqual(r.Turns, map[string][]string{"main": {"completed"}}) {
		t.Errorf("record: version %q thread %q turns %q", r.Codex.Version, r.ThreadID, r.Turns)
	}
}

func TestRunRefusesAnApprovalTheScriptDoesNotForesee(t *testing.T) {
	s := newSandbox(t, scriptOf("["+item("run", "c1", "touch marker-a")+"],"+done, ""))
	r := s.run(t)
	failuresContain(t, r, "unexpected request item/commandExecution/requestApproval", "touch marker-a")
	if len(r.Approvals) != 1 || r.Approvals[0].Expected || r.Approvals[0].Decision != "refuse" {
		t.Errorf("approvals = %+v", r.Approvals)
	}
	if len(r.WorkFiles) != 0 {
		t.Errorf("the refused command ran: %q", r.WorkFiles)
	}
}

func TestRunNamesWhatTheScriptHoldsAndNobodyUsed(t *testing.T) {
	s := newSandbox(t, scriptOf(done+","+done, `,"approvals":[{"decision":"accept","contains":"never"}]`))
	r := s.run(t)
	failuresContain(t, r, "response 2 of thread main was not used", `approval 1 (accept, contains "never") was not asked for`)
}

func TestRunEndsWhenARequestHasNoStep(t *testing.T) {
	s := newSandbox(t, scriptOf("["+item("run", "c1", "true")+"]", `,"approvals":[{"decision":"accept"}]`))
	r := s.run(t)
	failuresContain(t, r, "request 2 (thread main, POST /v1/responses): no step left in the script")
}

func TestRunMatchesAFileChangeByItsItem(t *testing.T) {
	s := newSandbox(t, scriptOf(
		"["+item("patch", "p1", "first")+"],["+item("patch", "p2", "second")+"],"+done,
		`,"approvals":[{"decision":"accept","contains":"second"},{"decision":"refuse","contains":"first","method":"item/fileChange/requestApproval"}]`))
	r := s.run(t)
	if !r.OK || !reflect.DeepEqual(r.WorkFiles, []string{"second"}) {
		t.Errorf("failures %q work files %q", r.Failures, r.WorkFiles)
	}
}

func TestRunSendsTheDecisionInTheShapeOfEachMethod(t *testing.T) {
	ask := func(method, params string) string {
		return fmt.Sprintf(`[{"type":"ask","method":%q,"params":%s}]`, method, params)
	}
	s := newSandbox(t, scriptOf(
		strings.Join([]string{
			ask("execCommandApproval", `{}`),
			ask("applyPatchApproval", `{}`),
			ask("item/permissions/requestApproval", `{"permissions":{"network":{"enabled":true}}}`),
			ask("item/permissions/requestApproval", `{"permissions":{"network":{"enabled":true}}}`),
			ask("mcpServer/elicitation/request", `{}`),
			ask("item/tool/requestUserInput", `{}`),
			ask("item/tool/call", `{}`),
			done,
		}, ","),
		`,"approvals":[{"decision":"accept","method":"execCommandApproval"},{"decision":"refuse","method":"applyPatchApproval"},
		{"decision":"accept"},{"decision":"refuse"},{"decision":"accept","method":"mcpServer/elicitation/request"},
		{"response":{"answers":{"q":{"answers":["yes"]}}},"method":"item/tool/requestUserInput"}]`))
	r := s.run(t)
	var got []string
	for _, a := range r.Approvals {
		got = append(got, string(a.Response))
	}
	want := []string{
		`{"decision":"approved"}`,
		`{"decision":{"denied":{"rejection":"refused by codex-sim"}}}`,
		`{"permissions":{"network":{"enabled":true}},"scope":"turn"}`,
		`{"permissions":{}}`,
		`{"action":"accept","content":null}`,
		`{"answers":{"q":{"answers":["yes"]}}}`,
		``,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("responses = %q, want %q", got, want)
	}
	failuresContain(t, r, "unexpected request item/tool/call")
	if len(r.Failures) != 1 {
		t.Errorf("failures = %q, want only the unexpected one", r.Failures)
	}
}

func TestRunKillsCodexAndItsChildrenOnTimeout(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	s := newSandbox(t, scriptOf("["+item("hang", "h", pidFile)+"]", ""))
	s.options.Timeout = 2 * time.Second
	start := time.Now()
	r := s.run(t)
	if took := time.Since(start); took > 15*time.Second {
		t.Errorf("the run took %s", took)
	}
	failuresContain(t, r, "timeout after 2s")
	if r.Requests != 1 || !strings.Contains(readFile(t, filepath.Join(s.options.Out, "messages.jsonl")), "turn/start") {
		t.Errorf("what happened before the timeout was not recorded: %d requests", r.Requests)
	}
	pid, err := strconv.Atoi(readFile(t, pidFile))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; syscall.Kill(pid, 0) == nil && !zombie(pid); i++ {
		if i == 100 {
			t.Fatalf("process %d, started by the fake in a session of its own, is still alive", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func zombie(pid int) bool {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	return err == nil && strings.Contains(string(data), ") Z ")
}

func TestRunRecordsCodexDyingEarly(t *testing.T) {
	s := newSandbox(t, scriptOf("["+item("die", "d", "")+"],"+done, ""))
	r := s.run(t)
	failuresContain(t, r, "codex exited before the session ended: exit status 3", "response 2 of thread main was not used")
	if got := readFile(t, filepath.Join(s.options.Out, "codex.stderr")); !strings.Contains(got, "boom: the fake gives up") {
		t.Errorf("stderr = %q", got)
	}
}

func TestRunNeverOverwritesARecord(t *testing.T) {
	for _, name := range []string{"record.json", "requests.jsonl", "messages.jsonl", "codex.stderr"} {
		s := newSandbox(t, scriptOf(done, ""))
		if err := os.MkdirAll(s.options.Out, 0o700); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(s.options.Out, name), "kept", 0o600)
		_, err := run(context.Background(), s.options)
		if err == nil || !strings.Contains(err.Error(), "already holds a record") {
			t.Errorf("%s: error = %v", name, err)
		}
		if got := readFile(t, filepath.Join(s.options.Out, name)); got != "kept" {
			t.Errorf("%s was overwritten: %q", name, got)
		}
		if _, err := os.Stat(s.started); !os.IsNotExist(err) {
			t.Errorf("%s: codex was started", name)
		}
	}
}

func TestRunChecksTheScriptBeforeCodexStarts(t *testing.T) {
	s := newSandbox(t, `{"turns":[{}],"nope":1}`)
	_, err := run(context.Background(), s.options)
	if err == nil || !strings.Contains(err.Error(), `unknown field "nope"`) {
		t.Errorf("error = %v", err)
	}
	for _, path := range []string{s.started, s.options.Out} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s exists", path)
		}
	}
}

func TestRunBuildsTheEnvironmentFromNothing(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "secret")
	t.Setenv("HTTPS_PROXY", "http://proxy.invalid")
	dump := filepath.Join(t.TempDir(), "env")
	s := newSandbox(t, scriptOf("["+item("environment", "e", dump)+"],"+done, `,"env":{"EXTRA":"yes"},"path":["stubs"]`))
	r := s.run(t)
	if !r.OK {
		t.Fatalf("failures: %q", r.Failures)
	}
	env := map[string]string{}
	for _, line := range strings.Split(readFile(t, dump), "\n") {
		name, value, _ := strings.Cut(line, "=")
		env[name] = value
	}
	var names []string
	for name := range env {
		// The shell of the wrapper adds these three.
		if name != "PWD" && name != "SHLVL" && name != "_" && name != "OLDPWD" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	want := []string{"CLAUDE_CONFIG_DIR", "CODEX_HOME", "CODEX_SIM_FAKE", "EXTRA", "GIT_SSH_COMMAND", "HOME", "PATH", "TMPDIR"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("variables = %q, want %q", names, want)
	}
	root := filepath.Dir(env["HOME"])
	for _, name := range []string{"CODEX_HOME", "CLAUDE_CONFIG_DIR", "TMPDIR"} {
		if filepath.Dir(env[name]) != root {
			t.Errorf("%s = %s is not beside HOME in %s", name, env[name], root)
		}
	}
	path := filepath.SplitList(env["PATH"])
	wantPath := []string{filepath.Join(s.dir, "stubs"), filepath.Join(root, "bin"), "/usr/bin", "/bin"}
	if !reflect.DeepEqual(path, wantPath) {
		t.Errorf("PATH = %q, want %q", path, wantPath)
	}
	if env["GIT_SSH_COMMAND"] != "false" || env["EXTRA"] != "yes" {
		t.Errorf("env = %v", env)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Errorf("the folders of the session were left in %s", root)
	}
}

func TestRunUsesTheFoldersTheCallerPrepared(t *testing.T) {
	s := newSandbox(t, scriptOf("["+item("run", "c1", `echo "$HOME $CODEX_HOME" > seen`)+"],"+done,
		`,"approvals":[{"decision":"accept"}],"config":["a = 1","[t]"]`))
	for name, field := range map[string]*string{"home": &s.options.Home, "codex-home": &s.options.CodexHome, "work": &s.options.Work} {
		*field = filepath.Join(s.dir, name)
		if err := os.Mkdir(*field, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	r := s.run(t)
	if !r.OK {
		t.Fatalf("failures: %q", r.Failures)
	}
	if got, want := readFile(t, filepath.Join(s.options.Work, "seen")), s.options.Home+" "+s.options.CodexHome+"\n"; got != want {
		t.Errorf("codex saw %q, want %q", got, want)
	}
	if got := readFile(t, filepath.Join(s.options.CodexHome, "config.toml")); got != "a = 1\n[t]\n" {
		t.Errorf("config.toml = %q", got)
	}
	// A second run finds that config.toml and does not write over it.
	s.options.Out = filepath.Join(s.dir, "out2")
	_, err := run(context.Background(), s.options)
	if err == nil || !strings.Contains(err.Error(), "config.toml") {
		t.Errorf("error = %v", err)
	}
}

func TestRunRefusesTheUsersOwnFolders(t *testing.T) {
	for name, set := range map[string]func(o *options, home string){
		"home":       func(o *options, home string) { o.Home = home },
		"codex home": func(o *options, home string) { o.CodexHome = filepath.Join(home, ".codex") },
		"claude":     func(o *options, home string) { o.Home = filepath.Join(home, ".claude") },
		"inherited":  func(o *options, home string) { o.CodexHome = filepath.Join(home, "elsewhere") },
	} {
		s := newSandbox(t, scriptOf(done, ""))
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("CODEX_HOME", filepath.Join(home, "elsewhere"))
		set(&s.options, home)
		_, err := run(context.Background(), s.options)
		if err == nil || !strings.Contains(err.Error(), "of the user") {
			t.Errorf("%s: error = %v", name, err)
		}
		if _, err := os.Stat(s.started); !os.IsNotExist(err) {
			t.Errorf("%s: codex was started", name)
		}
	}
}

func TestRunSendsEveryTurnAndTheThreadParams(t *testing.T) {
	s := newSandbox(t, `{"turns":[{"input":[{"type":"text","text":"first"}]},{"input":[{"type":"text","text":"second"}]}],
		"responses":{"main":[`+done+`,`+done+`]},"thread":{"approvalPolicy":"on-request","extra":1},"model":"m1","codex_args":["--flag"]}`)
	r := s.run(t)
	if !r.OK || !reflect.DeepEqual(r.Turns, map[string][]string{"main": {"completed", "completed"}}) {
		t.Fatalf("failures %q turns %q", r.Failures, r.Turns)
	}
	messages := readFile(t, filepath.Join(s.options.Out, "messages.jsonl"))
	for _, want := range []string{`"text":"first"`, `"text":"second"`, `"approvalPolicy":"on-request"`, `"extra":1`, `"sandbox":"danger-full-access"`} {
		if !strings.Contains(messages, want) {
			t.Errorf("messages lack %s", want)
		}
	}
	args := strings.Join(r.Codex.Args, " ")
	for _, want := range []string{`model="m1"`, `model_provider="sim"`, "analytics.enabled=false", "check_for_update_on_startup=false", "--flag app-server"} {
		if !strings.Contains(args, want) {
			t.Errorf("args %q lack %s", args, want)
		}
	}
}

func TestRunWaitsForTheThreadsOfAgents(t *testing.T) {
	spawn := `{"type":"spawn","text":"T1","agent":"/root"}`
	s := newSandbox(t, `{"turns":[{}],"responses":{"main":[[`+spawn+`],`+done+`],"child:1":[`+done+`]}}`)
	r := s.run(t)
	if !r.OK || r.Requests != 3 || !reflect.DeepEqual(r.Threads, map[string]string{"main": "T0", "child:1": "T1"}) {
		t.Errorf("failures %q requests %d threads %v", r.Failures, r.Requests, r.Threads)
	}
}
