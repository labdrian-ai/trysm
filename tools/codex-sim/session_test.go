package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// recordJSON reads record.json as the units that use it do.
func recordJSON(t *testing.T, s *sandbox) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(s.options.Out, "record.json"))), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func alive(pid int) bool { return syscall.Kill(pid, 0) == nil && !zombie(pid) }

// waitFor polls until ok, for at most ten seconds.
func waitFor(ok func() bool) bool {
	for i := 0; i < 500; i++ {
		if ok() {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return ok()
}

func pidIn(t *testing.T, path string) int {
	t.Helper()
	var pid int
	if !waitFor(func() bool {
		data, _ := os.ReadFile(path)
		pid, _ = strconv.Atoi(strings.TrimSpace(string(data)))
		return pid > 0
	}) {
		t.Fatalf("no pid in %s", path)
	}
	return pid
}

// runWithin runs the sandbox and gives up on a run that does not return, after
// killing the process of pidFile that may be holding it.
func runWithin(t *testing.T, s *sandbox, limit time.Duration, pidFile string) {
	t.Helper()
	returned := make(chan error, 1)
	go func() {
		_, err := run(context.Background(), s.options)
		returned <- err
	}()
	select {
	case err := <-returned:
		if err != nil {
			t.Log(err)
		}
	case <-time.After(limit):
		_ = syscall.Kill(pidIn(t, pidFile), syscall.SIGKILL)
		<-returned
		t.Fatalf("the run had not returned after %s", limit)
	}
}

func TestRunFailsWhenTheTurnOfAnAgentDoesNotComplete(t *testing.T) {
	for _, status := range []string{"failed", "interrupted"} {
		spawn := `{"type":"spawn","text":"T1","agent":"/root","status":"` + status + `"}`
		s := newSandbox(t, `{"turns":[{}],"responses":{"main":[[`+spawn+`],`+done+`],"child:1":[`+done+`]}}`)
		if _, err := run(context.Background(), s.options); err != nil {
			t.Fatal(err)
		}
		r := recordJSON(t, s)
		if all := fmt.Sprint(r["failures"]); r["ok"] != false || !strings.Contains(all, "thread child:1") || !strings.Contains(all, status) {
			t.Errorf("%s: ok %v failures %v", status, r["ok"], r["failures"])
		}
		want := map[string]any{"main": []any{"completed"}, "child:1": []any{status}}
		if !reflect.DeepEqual(r["turns"], want) {
			t.Errorf("%s: turns = %v, want %v", status, r["turns"], want)
		}
	}
}

func TestRunKillsEveryDescendant(t *testing.T) {
	for name, after := range map[string]string{"normal end": done, "timeout": `[{"type":"message"},` + item("hang", "h", "%s") + `]`} {
		pidFile := filepath.Join(t.TempDir(), "pid")
		if strings.Contains(after, "%s") {
			after = fmt.Sprintf(after, pidFile+".hang")
		}
		s := newSandbox(t, scriptOf("["+item("escape", "e", pidFile)+"],"+after, ""))
		s.options.Timeout = 3 * time.Second
		runWithin(t, s, 12*time.Second, pidFile)
		pid := pidIn(t, pidFile)
		if !waitFor(func() bool { return !alive(pid) }) {
			t.Errorf("%s: process %d, in a session of its own with an empty environment, is still alive", name, pid)
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
		if r := recordJSON(t, s); r["ok"] != (name == "normal end") {
			t.Errorf("%s: ok %v failures %v", name, r["ok"], r["failures"])
		}
	}
}

// inItsOwnProcess gives the command, run by the test binary, for a sandbox.
func inItsOwnProcess(t *testing.T, s *sandbox, extra ...string) (*exec.Cmd, *bytes.Buffer) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(self, append([]string{"run", "-script", s.options.Script, "-out", s.options.Out, "-codex", s.options.Codex}, extra...)...)
	cmd.Env = append(os.Environ(), commandEnv+"=1")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	return cmd, &out
}

func TestRunSignalsNothingThatIsNotItsDescendant(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	s := newSandbox(t, scriptOf("["+item("sit", "s", pidFile)+"],"+done, ""))
	cmd, out := inItsOwnProcess(t, s, "-allow-network", "-timeout", "20s")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	group := pidIn(t, pidFile)
	// A process of this test that joins the group of codex.
	other := exec.Command("sleep", "30")
	other.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: group}
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = other.Process.Kill(); _ = other.Wait() }()
	write(t, pidFile+".go", "", 0o600)
	if err := cmd.Wait(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	time.Sleep(100 * time.Millisecond)
	if !alive(other.Process.Pid) {
		t.Error("a process that does not descend from codex was killed")
	}
}

func TestRunKillsWhatTheVersionCallStarted(t *testing.T) {
	s := newSandbox(t, scriptOf(done, ""))
	pidFile := filepath.Join(s.dir, "pid")
	write(t, s.options.Codex, fmt.Sprintf("#!/bin/sh\nenv -i setsid sleep 60 &\necho $! > %q\nwait\n", pidFile), 0o700)
	s.options.Timeout = time.Second
	_, err := run(context.Background(), s.options)
	if err == nil || !strings.Contains(err.Error(), "--version") {
		t.Errorf("error = %v, want the version call to have failed", err)
	}
	pid := pidIn(t, pidFile)
	if !waitFor(func() bool { return !alive(pid) }) {
		t.Errorf("process %d, started by the version call, is still alive", pid)
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
	if _, err := os.Stat(filepath.Join(s.options.Out, "record.json")); !os.IsNotExist(err) {
		t.Error("a session that never started left a record")
	}
}

// marked lists the processes that carry a variable.
func marked(variable string) []int {
	var out []int
	all, _ := filepath.Glob("/proc/[0-9]*/environ")
	for _, path := range all {
		data, err := os.ReadFile(path)
		if err != nil || !slices.Contains(strings.Split(string(data), "\x00"), variable) {
			continue
		}
		if pid, _ := strconv.Atoi(strings.Split(path, "/")[2]); alive(pid) {
			out = append(out, pid)
		}
	}
	return out
}

func TestCommandDiesWithItsBwrap(t *testing.T) {
	if !slices.ContainsFunc(interfaceNames(), func(name string) bool { return name != "lo" }) {
		t.Skip("not run: with only loopback the command does not restart under bwrap")
	}
	if bwrap, err := exec.LookPath("bwrap"); err != nil {
		t.Skip("not run: no bwrap")
	} else if err := try([]string{bwrap, "--unshare-net", "--dev-bind", "/", "/", "--", "/bin/true"}); err != nil {
		t.Skipf("not run: bwrap does not work here: %v", err)
	}
	for _, signal := range []syscall.Signal{syscall.SIGTERM, syscall.SIGKILL} {
		pidFile := filepath.Join(t.TempDir(), "pid")
		mark := "CODEX_SIM_TEST_MARK=" + pidFile
		s := newSandbox(t, scriptOf("["+item("hang", "h", pidFile)+"]", `,"env":{"CODEX_SIM_TEST_MARK":"`+pidFile+`"}`))
		cmd, out := inItsOwnProcess(t, s, "-timeout", "20s")
		// The killed run leaves its folders, so they go in one the test removes.
		cmd.Env = append(cmd.Env, mark, "TMPDIR="+t.TempDir())
		cmd.Stdout, cmd.Stderr = nil, nil // a survivor must not hold up Wait
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		if !waitFor(func() bool { _, err := os.Stat(pidFile); return err == nil }) {
			_ = cmd.Process.Kill()
			t.Fatalf("codex did not start: %s", out)
		}
		if len(marked(mark)) < 3 { // the simulator, codex and its child
			t.Errorf("only %v are seen to run", marked(mark))
		}
		_ = cmd.Process.Signal(signal)
		_ = cmd.Wait()
		if !waitFor(func() bool { return len(marked(mark)) == 0 }) {
			t.Errorf("after %v processes of the run are alive: %v", signal, marked(mark))
			for _, pid := range marked(mark) {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
	}
}

// With -race, this fails on any state read while a handler may write it.
func TestRunRacesNothingWhenItAborts(t *testing.T) {
	s := newSandbox(t, scriptOf(`[{"type":"flood"}]`, ""))
	r, err := run(context.Background(), s.options)
	if err != nil {
		t.Fatal(err)
	}
	failures, requests := len(r.Failures), r.Requests
	time.Sleep(2 * time.Second)
	if r.OK || failures == 0 || len(r.Failures) != failures || r.Requests != requests {
		t.Errorf("when run returned: ok %v, %d failures, %d requests; later: %d failures, %d requests",
			r.OK, failures, requests, len(r.Failures), r.Requests)
	}
}

func TestRunFailsWhenCodexClosesItsOutput(t *testing.T) {
	s := newSandbox(t, scriptOf(`[{"type":"mute"}]`, ""))
	r := s.run(t)
	failuresContain(t, r, "codex")
}

func TestRunRecordsHowCodexEnded(t *testing.T) {
	for how, want := range map[string]struct {
		exit, failure string
	}{
		"":      {"exit status 0", ""},
		"exit7": {"exit status 7", "codex ended with exit status 7 after the session"},
		"stay":  {"signal: killed", "codex did not end within 5s of its stdin closing and was killed"},
	} {
		s := newSandbox(t, scriptOf(done, `,"env":{"FAKE_ON_EOF":"`+how+`"}`))
		r := s.run(t)
		if got := recordJSON(t, s)["codex"].(map[string]any)["exit"]; got != want.exit {
			t.Errorf("%q: exit = %v, want %q", how, got, want.exit)
		}
		if want.failure == "" && !r.OK || want.failure != "" && !reflect.DeepEqual(r.Failures, []string{want.failure}) {
			t.Errorf("%q: ok %v failures %q", how, r.OK, r.Failures)
		}
	}
}

func TestRunRefusesARequestAfterTheLastTurn(t *testing.T) {
	s := newSandbox(t, scriptOf(done, `,"env":{"FAKE_ON_EOF":"ask"}`))
	r := s.run(t)
	failuresContain(t, r, "unexpected request item/commandExecution/requestApproval")
	if len(r.Approvals) != 3 || r.Approvals[2].Expected || r.Approvals[2].Decision != "refuse" {
		t.Errorf("approvals = %+v", r.Approvals)
	}

	// While codex still listens it is answered, whatever the script holds.
	answer := filepath.Join(t.TempDir(), "answer")
	s = newSandbox(t, scriptOf(done, `,"env":{"FAKE_AFTER_TURN":"`+answer+`"},"approvals":[{"decision":"accept","contains":"late"}]`))
	s.options.Settle = 500 * time.Millisecond
	r = s.run(t)
	failuresContain(t, r, "unexpected request item/commandExecution/requestApproval", "was not asked for")
	if got := readFile(t, answer); got != "decline" {
		t.Errorf("codex got %q, want decline", got)
	}
}

func TestRunMatchesAnItemOfItsOwnThread(t *testing.T) {
	started := func(thread, path string) string {
		return fmt.Sprintf(`{"type":"send","message":{"method":"item/started","params":{"threadId":%q,"item":{"type":"fileChange","id":"p1","changes":[{"path":%q}]}}}}`, thread, path)
	}
	ask := `{"type":"ask","method":"item/fileChange/requestApproval","params":{"threadId":"T0","itemId":"p1"}}`
	s := newSandbox(t, scriptOf("["+started("T0", "main-file")+","+started("T1", "child-file")+","+ask+"],"+done,
		`,"approvals":[{"decision":"accept","contains":"main-file"}]`))
	if r := s.run(t); !r.OK {
		t.Errorf("failures: %q", r.Failures)
	}
}

func TestRunFailsWhenTwoUnnamedAgentsWorkAtOnce(t *testing.T) {
	spawn := func(thread, agent string) string {
		return fmt.Sprintf(`{"type":"spawn","text":%q,"agent":%q}`, thread, agent)
	}
	wait := `{"type":"wait"}`
	for name, tc := range map[string]struct {
		main, lists string
		ok          bool
	}{
		"at once":             {"[" + spawn("T1", "/root") + "," + spawn("T2", "/root") + "]," + done, `"child:1":[` + done + `],"child:2":[` + done + `]`, false},
		"one after the other": {"[" + spawn("T1", "/root") + "," + wait + "],[" + spawn("T2", "/root") + "]," + done, `"child:1":[` + done + `],"child:2":[` + done + `]`, true},
		"named by path":       {"[" + spawn("T1", "/root/a") + "," + spawn("T2", "/root/b") + "]," + done, `"agent:/root/a":[` + done + `],"agent:/root/b":[` + done + `]`, true},
	} {
		s := newSandbox(t, `{"turns":[{}],"responses":{"main":[`+tc.main+`],`+tc.lists+`}}`)
		r := s.run(t)
		if r.OK != tc.ok {
			t.Errorf("%s: ok %v failures %q", name, r.OK, r.Failures)
		}
		if !tc.ok && !strings.Contains(strings.Join(r.Failures, "\n"), "one after the other") {
			t.Errorf("%s: failures %q do not say what to do", name, r.Failures)
		}
	}
}

func TestRunRefusesTheSettingsFoldersForOutAndCwd(t *testing.T) {
	for name, set := range map[string]func(s *sandbox, home string){
		"out in codex":  func(s *sandbox, home string) { s.options.Out = filepath.Join(home, ".codex", "run1") },
		"out in claude": func(s *sandbox, home string) { s.options.Out = filepath.Join(home, ".claude") },
		"out is home":   func(s *sandbox, home string) { s.options.Out = home },
		"out by a link": func(s *sandbox, home string) { s.options.Out = filepath.Join(s.dir, "link", "not", "yet") },
		"cwd in codex":  func(s *sandbox, home string) { cwd(t, s, filepath.Join(home, ".codex")) },
		"cwd is home":   func(s *sandbox, home string) { cwd(t, s, home) },
		"cwd by a link": func(s *sandbox, home string) { cwd(t, s, filepath.Join(s.dir, "link", "sub")) },
		"cwd from a work": func(s *sandbox, home string) {
			s.options.Work = filepath.Join(home, "work")
			cwd(t, s, "../.claude")
		},
	} {
		s := newSandbox(t, scriptOf(done, ""))
		home := t.TempDir()
		t.Setenv("HOME", home)
		if err := os.Mkdir(filepath.Join(home, ".codex"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(home, ".codex"), filepath.Join(s.dir, "link")); err != nil {
			t.Fatal(err)
		}
		set(s, home)
		_, err := run(context.Background(), s.options)
		if err == nil || !strings.Contains(err.Error(), "of the user") {
			t.Errorf("%s: error = %v", name, err)
		}
		if _, err := os.Stat(s.started); !os.IsNotExist(err) {
			t.Errorf("%s: codex was started", name)
		}
		var made []string
		for _, dir := range []string{home, filepath.Join(home, ".codex")} {
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				made = append(made, e.Name())
			}
		}
		if !reflect.DeepEqual(made, []string{".codex"}) {
			t.Errorf("%s: the user's folders now hold %q", name, made)
		}
	}
}

// A shell that starts processes and becomes the command hands them over to it.
func TestRunLeavesTheChildrenItAlreadyHad(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	s := newSandbox(t, scriptOf("["+item("sit", "s", pidFile)+"],"+done, ""))
	cmd, out := inItsOwnProcess(t, s, "-allow-network", "-timeout", "20s")
	const start = `sleep 30 >/dev/null 2>&1 & echo $! > "$0.live"; sleep 0.3 >/dev/null 2>&1 & echo $! > "$0.ends"; exec "$@"`
	shell := exec.Command("/bin/sh", append([]string{"-c", start, pidFile}, cmd.Args...)...)
	shell.Env, shell.Stdout, shell.Stderr = cmd.Env, cmd.Stdout, cmd.Stderr
	if err := shell.Start(); err != nil {
		t.Fatal(err)
	}
	live, ends := pidIn(t, pidFile+".live"), pidIn(t, pidFile+".ends")
	defer func() { _ = syscall.Kill(live, syscall.SIGKILL) }()
	pidIn(t, pidFile) // codex runs
	time.Sleep(500 * time.Millisecond)
	if !zombie(ends) {
		t.Error("a child the command already had, which exited, was reaped")
	}
	write(t, pidFile+".go", "", 0o600)
	if err := shell.Wait(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if !alive(live) {
		t.Error("a child the command already had was killed")
	}
}

func TestRunFailsWhenATurnIsStillInProgressAtTheEnd(t *testing.T) {
	s := newSandbox(t, scriptOf(done, `,"env":{"FAKE_ON_EOF":"turn"}`))
	failuresContain(t, s.run(t), "a turn of thread T9 had not completed")
}

func TestRunExpectsNoRequestOnceStdinIsClosed(t *testing.T) {
	s := newSandbox(t, scriptOf(done, `,"env":{"FAKE_ON_EOF":"turn-ask"},"approvals":[{"decision":"accept","contains":"late"}]`))
	r := s.run(t)
	failuresContain(t, r, "unexpected request item/commandExecution/requestApproval", "was not asked for")
	if len(r.Approvals) != 1 || r.Approvals[0].Expected || r.Approvals[0].Decision != "refuse" {
		t.Errorf("approvals = %+v", r.Approvals)
	}
}

// As under init, an orphan that exits is soon gone for kill -0.
func TestRunReapsAnOrphanWhileCodexRuns(t *testing.T) {
	file := filepath.Join(t.TempDir(), "orphan")
	s := newSandbox(t, scriptOf("["+item("orphan", "o", file)+"],"+done, ""))
	if r := s.run(t); !r.OK {
		t.Errorf("failures: %q", r.Failures)
	}
	if got := readFile(t, file); got != "gone" {
		t.Errorf("the orphan that exited is %s", got)
	}
}

// cwd rewrites the script with a working folder for the thread.
func cwd(t *testing.T, s *sandbox, folder string) {
	t.Helper()
	write(t, s.options.Script, scriptOf(done, fmt.Sprintf(`,"thread":{"cwd":%q}`, folder)), 0o600)
}
