package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// options are what a run takes besides the script.
type options struct {
	Script, Out, Codex    string
	Home, CodexHome, Work string // folders prepared by the caller
	Keep                  bool   // keep the temporary folders of the session
	Real                  bool   // leave the model to the account of CodexHome
	Timeout, Settle       time.Duration
}

// record is record.json: what happened, and why the run failed if it did.
type record struct {
	OK       bool     `json:"ok"`
	Failures []string `json:"failures"`
	Codex    struct {
		Path    string   `json:"path"`
		Version string   `json:"version"`
		Args    []string `json:"args"`
		Exit    string   `json:"exit"` // how it ended, as os.ProcessState says it
	} `json:"codex"`
	Env               []string            `json:"env"`
	NetworkInterfaces []string            `json:"network_interfaces"`
	Session           string              `json:"session_folder,omitempty"`
	Work              string              `json:"work_folder"`
	ThreadID          string              `json:"thread_id"`
	Threads           map[string]string   `json:"threads"`
	Turns             map[string][]string `json:"turns"` // thread name -> status of each turn
	Approvals         []approvalRecord    `json:"approvals"`
	Requests          int                 `json:"requests"`
	WorkFiles         []string            `json:"work_files"`
}

const (
	recordFile   = "record.json"
	requestsFile = "requests.jsonl"
	messagesFile = "messages.jsonl"
	stderrFile   = "codex.stderr"
)

// run runs one script. The error is for a session that never started; a
// session that went wrong is a record that is not OK.
func run(ctx context.Context, o options) (*record, error) {
	file, err := os.Open(o.Script)
	if err != nil {
		return nil, err
	}
	script, err := readScript(file)
	file.Close()
	if err != nil {
		return nil, err
	}
	if o.Real && o.CodexHome == "" {
		return nil, errors.New("-real needs -codex-home, the folder with the login of the account")
	}
	if o.Real && script.Responses != nil {
		return nil, errors.New("script: \"responses\" cannot be used with -real, where the account's model answers")
	}
	if o.Real {
		// The defaults of the simulator are for a model that only does what
		// the script says: no sandbox at all.
		for _, key := range []string{"sandbox", "approvalPolicy"} {
			if v := script.Thread[key]; v == nil || v == "" {
				return nil, fmt.Errorf("script: -real needs thread.%s, so that the account's model never gets the default", key)
			}
		}
	}
	// Before anything is read or made in them.
	folders := []string{o.Out, o.Home, o.CodexHome, o.Work}
	if o.Real {
		// Codex reads and renews the login, so where it leads counts too, also
		// through a link to a file that is not there, which Codex would make.
		login := filepath.Join(o.CodexHome, "auth.json")
		for range [40]struct{}{} { // as many links as the kernel follows
			target, err := os.Readlink(login)
			if err != nil {
				break
			}
			if !filepath.IsAbs(target) {
				target = filepath.Join(filepath.Dir(login), target)
			}
			login = target
		}
		folders = append(folders, login)
	}
	if cwd, ok := script.Thread["cwd"].(string); ok && cwd != "" {
		if !filepath.IsAbs(cwd) {
			// It starts at the working folder; the one a run makes is as deep as this.
			base := o.Work
			if base == "" {
				base = filepath.Join(os.TempDir(), "codex-sim", "work")
			}
			cwd = filepath.Join(base, cwd)
		}
		folders = append(folders, cwd)
	}
	if err := refuseUserFolders(folders...); err != nil {
		return nil, err
	}
	for _, name := range []string{recordFile, requestsFile, messagesFile, stderrFile} {
		if _, err := os.Lstat(filepath.Join(o.Out, name)); !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%s already holds a record (%s)", o.Out, name)
		}
	}

	// A caller that execs the command hands it its children: not of the session.
	inherited = nil
	inherited = childPids()
	// Orphans of the session become children of this process: see killDescendants.
	const prSetChildSubreaper = 36
	if _, _, errno := syscall.Syscall(syscall.SYS_PRCTL, prSetChildSubreaper, 1, 0); errno != 0 {
		return nil, fmt.Errorf("cannot adopt the orphans of the session: %w", errno)
	}
	ctx, cancel := context.WithTimeout(ctx, o.Timeout)
	defer cancel()

	rec := &record{Failures: []string{}, Turns: map[string][]string{}}
	s, err := prepare(ctx, o, script, rec)
	if err != nil {
		return nil, err
	}
	if !o.Keep {
		defer os.RemoveAll(s.root)
	} else {
		rec.Session = s.root
	}

	if err := os.MkdirAll(o.Out, 0o700); err != nil {
		return nil, err
	}
	logs := map[string]*os.File{}
	for _, name := range []string{requestsFile, messagesFile, stderrFile} {
		f, err := os.OpenFile(filepath.Join(o.Out, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		logs[name] = f
	}

	var mu sync.Mutex // guards the failures, the request count and the logs
	fail := func(reason string) {
		mu.Lock()
		defer mu.Unlock()
		rec.Failures = append(rec.Failures, reason)
	}
	logLine := func(name string, v any) {
		mu.Lock()
		defer mu.Unlock()
		enc := json.NewEncoder(logs[name])
		enc.SetEscapeHTML(false)
		if err := enc.Encode(v); err != nil {
			rec.Failures = append(rec.Failures, fmt.Sprintf("%s not written: %v", name, err))
		}
	}

	abort, activity := make(chan struct{}, 1), make(chan struct{}, 1)
	signal := func(c chan struct{}) {
		select {
		case c <- struct{}{}:
		default:
		}
	}
	m := newModel(script.Responses, func(r modelRequest) {
		rec.Requests = r.N
		logLine(requestsFile, r)
		signal(activity)
	}, func(reason string) {
		fail(reason)
		signal(abort)
	})
	// With -real nothing is served and m only names the main thread.
	server, baseURL := &http.Server{Handler: m}, ""
	if !o.Real {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
		go func() { _ = server.Serve(listener) }()
		defer server.Close()
		baseURL = "http://" + listener.Addr().String() + "/v1"
	}

	rec.Codex.Args = codexArgs(script, baseURL)
	rec.NetworkInterfaces = interfaceNames()

	c := &client{script: script, cwd: rec.Work, settle: o.Settle, setMain: m.setMain, nameOf: m.nameOf, record: rec, fail: fail,
		logWrite: func(dir string, line []byte) {
			entry := map[string]any{"dir": dir}
			if json.Valid(line) {
				entry["message"] = json.RawMessage(line)
			} else {
				entry["text"] = string(line)
			}
			logLine(messagesFile, entry)
		}}

	exit := s.session(ctx, c, logs[stderrFile], abort, activity)
	// Nothing of the record is read while a handler may still write it.
	shutdown, done := context.WithTimeout(context.Background(), 5*time.Second)
	defer done()
	if err := server.Shutdown(shutdown); err != nil {
		fail("requests to the model were still being handled when the session ended")
	}
	m.close()

	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		fail(fmt.Sprintf("timeout after %s: codex and its children were killed", o.Timeout))
	case ctx.Err() != nil:
		fail("interrupted: codex and its children were killed")
	case exit != "":
		fail(exit)
	}
	for _, reason := range append(append(append(m.unused(), c.unasked()...), c.racedChildren()...), c.unfinished()...) {
		fail(reason)
	}
	rec.Threads = map[string]string{}
	for id, name := range m.names {
		rec.Threads[name] = id
	}
	if rec.WorkFiles, err = files(rec.Work); err != nil {
		fail(fmt.Sprintf("the work folder could not be listed: %v", err))
	}
	rec.OK = len(rec.Failures) == 0

	data, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	return rec, os.WriteFile(filepath.Join(o.Out, recordFile), append(data, '\n'), 0o600)
}

// refuseUserFolders keeps a session away from the home of the user and from the
// folders where Codex and Claude Code hold their settings and keys.
func refuseUserFolders(folders ...string) error {
	var homes []string
	if home, err := os.UserHomeDir(); err == nil {
		homes = append(homes, home)
	}
	if u, err := user.Current(); err == nil {
		homes = append(homes, u.HomeDir)
	}
	protected := []string{os.Getenv("CODEX_HOME"), os.Getenv("CLAUDE_CONFIG_DIR")}
	for _, home := range homes {
		protected = append(protected, filepath.Join(home, ".codex"), filepath.Join(home, ".claude"))
	}
	real := func(path string) string {
		abs, err := filepath.Abs(path)
		if err != nil {
			return filepath.Clean(path)
		}
		// Links are resolved in the part that exists.
		for at, rest := abs, ""; ; at, rest = filepath.Dir(at), filepath.Join(filepath.Base(at), rest) {
			if resolved, err := filepath.EvalSymlinks(at); err == nil {
				return filepath.Join(resolved, rest)
			}
			if at == filepath.Dir(at) {
				return abs
			}
		}
	}
	for _, folder := range folders {
		if folder == "" {
			continue
		}
		at := real(folder)
		for _, home := range homes {
			if at == real(home) {
				return fmt.Errorf("%s is the home of the user", folder)
			}
		}
		for _, p := range protected {
			if p != "" && (at == real(p) || strings.HasPrefix(at, real(p)+string(filepath.Separator))) {
				return fmt.Errorf("%s is in a settings folder of the user (%s)", folder, p)
			}
		}
	}
	return nil
}

type sessionFolders struct {
	root, codex string
	env         []string
}

// prepare makes the folders and the environment of a session. The environment
// is built from nothing, so no key or proxy of the user gets in.
func prepare(ctx context.Context, o options, script *Script, rec *record) (s *sessionFolders, err error) {
	codex := o.Codex
	if codex == "" {
		if codex, err = exec.LookPath("codex"); err != nil {
			return nil, err
		}
	}
	if codex, err = filepath.Abs(codex); err != nil {
		return nil, err
	}
	s = &sessionFolders{}
	if s.root, err = os.MkdirTemp("", "codex-sim-"); err != nil {
		return nil, err
	}
	root := s.root // a return with an error leaves s nil
	defer func() {
		if err != nil {
			os.RemoveAll(root)
		}
	}()
	defer killDescendants() // what git or the version call left running
	for _, name := range []string{"home", "codex", "claude", "work", "tmp", "bin"} {
		if err := os.Mkdir(filepath.Join(s.root, name), 0o700); err != nil {
			return nil, err
		}
	}
	// codex is a node script: both are linked into a PATH of their own.
	s.codex = filepath.Join(s.root, "bin", "codex")
	if err := os.Symlink(codex, s.codex); err != nil {
		return nil, err
	}
	if node, err := exec.LookPath("node"); err == nil {
		if node, err = filepath.Abs(node); err != nil {
			return nil, err
		}
		if err := os.Symlink(node, filepath.Join(s.root, "bin", "node")); err != nil {
			return nil, err
		}
	}
	pick := func(given, name string) (string, error) {
		if given == "" {
			return filepath.Join(s.root, name), nil
		}
		return filepath.Abs(given)
	}
	home, err := pick(o.Home, "home")
	if err != nil {
		return nil, err
	}
	codexHome, err := pick(o.CodexHome, "codex")
	if err != nil {
		return nil, err
	}
	if rec.Work, err = pick(o.Work, "work"); err != nil {
		return nil, err
	}

	scriptDir, err := filepath.Abs(filepath.Dir(o.Script))
	if err != nil {
		return nil, err
	}
	var path []string
	for _, p := range script.Path {
		if !filepath.IsAbs(p) {
			p = filepath.Join(scriptDir, p)
		}
		path = append(path, p)
	}
	path = append(path, filepath.Join(s.root, "bin"), "/usr/bin", "/bin")
	s.env = []string{
		"PATH=" + strings.Join(path, string(os.PathListSeparator)),
		"HOME=" + home,
		"CODEX_HOME=" + codexHome,
		"CLAUDE_CONFIG_DIR=" + filepath.Join(s.root, "claude"),
		"GIT_SSH_COMMAND=false",
		"TMPDIR=" + filepath.Join(s.root, "tmp"),
	}
	var extra []string
	for name, value := range script.Env {
		extra = append(extra, name+"="+value)
	}
	sort.Strings(extra)
	s.env = append(s.env, extra...)
	rec.Env = s.env

	if o.Work == "" {
		git := exec.CommandContext(ctx, "git", "init", "-q", rec.Work)
		git.Env = s.env
		if out, err := git.CombinedOutput(); err != nil {
			return nil, fmt.Errorf("git init: %v: %s", err, out)
		}
	}
	version := exec.CommandContext(ctx, s.codex, "--version")
	version.Env, version.Dir, version.WaitDelay = s.env, rec.Work, time.Second
	out, err := version.Output()
	if err != nil {
		return nil, fmt.Errorf("%s --version: %w", codex, err)
	}
	rec.Codex.Path, rec.Codex.Version = codex, string(bytes.TrimSpace(out))

	// Last, so that a run that cannot start leaves CODEX_HOME as it was.
	if len(script.Config) > 0 {
		f, err := os.OpenFile(filepath.Join(codexHome, "config.toml"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return nil, fmt.Errorf("the script has \"config\" and config.toml cannot be created: %w", err)
		}
		_, err = f.WriteString(strings.Join(script.Config, "\n") + "\n")
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return nil, err
		}
	}
	return s, nil
}

// codexArgs points Codex at the server, when there is one, with overrides,
// which leave a config.toml of the caller untouched, and turns off what calls
// home.
func codexArgs(script *Script, baseURL string) []string {
	quote := strconv.Quote
	settings := []string{
		"check_for_update_on_startup=false",
		"web_search=" + quote("disabled"),
		"analytics.enabled=false",
		"feedback.enabled=false",
	}
	if baseURL != "" {
		settings = append(settings,
			"model_provider="+quote("sim"),
			"model_providers.sim.name="+quote("sim"),
			"model_providers.sim.base_url="+quote(baseURL),
			"model_providers.sim.wire_api="+quote("responses"),
			"model_providers.sim.requires_openai_auth=false",
			"model_providers.sim.supports_websockets=false",
			"model_providers.sim.request_max_retries=0",
			"model_providers.sim.stream_max_retries=0",
		)
	}
	if script.Model != "" {
		settings = append(settings, "model="+quote(script.Model))
	}
	var args []string
	for _, s := range settings {
		args = append(args, "-c", s)
	}
	return append(append(args, script.CodexArgs...), "app-server")
}

// session starts codex, drives it and leaves no process of it behind. It
// returns why codex did not end the session as it should, or "".
func (s *sessionFolders) session(ctx context.Context, c *client, stderr *os.File, abort, activity <-chan struct{}) string {
	cmd := exec.Command(s.codex, c.record.Codex.Args...)
	cmd.Env, cmd.Dir, cmd.Stderr = s.env, c.cwd, stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // Ctrl-C is for the simulator
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err.Error()
	}
	// A pipe of our own: Wait then returns when codex exits, even if one of its
	// children still holds the pipe.
	stdout, child, err := os.Pipe()
	if err != nil {
		return err.Error()
	}
	defer stdout.Close()
	cmd.Stdout = child
	if err := cmd.Start(); err != nil {
		child.Close()
		return "codex did not start: " + err.Error()
	}
	child.Close()
	// os.Process signals nothing once Wait has reaped codex.
	stop := context.AfterFunc(ctx, func() { _ = cmd.Process.Kill() })
	defer stop()

	waited, exited := make(chan struct{}), make(chan struct{})
	go func() {
		_ = cmd.Wait() // cmd.ProcessState says how it went
		close(waited)
	}()
	go func() {
		reapOrphans(cmd.Process.Pid, waited)
		if !killDescendants() {
			c.fail("a process of the session could not be killed")
		}
		// What is in the pipe is still read; nothing can hold the reader longer.
		_ = stdout.SetReadDeadline(time.Now().Add(2 * time.Second))
		close(exited)
	}()
	c.stdin = stdin
	lines := make(chan []byte)
	go c.read(stdout, lines)

	finished, gone := c.drive(ctx, lines, abort, activity)
	stdin.Close()
	c.closed = true
	// Codex that has done its turns, or closed its output, is about to end.
	limit := time.After(0)
	if finished || gone {
		limit = time.After(5 * time.Second)
	}
	killed := false
	for pending, running := lines, exited; pending != nil || running != nil; {
		select {
		case line, open := <-pending:
			if open {
				c.handle(line) // it is read, and a late request refused
			} else {
				pending = nil
			}
		case <-limit:
			killed = cmd.Process.Kill() == nil
		case <-running:
			running = nil
		}
	}
	how := cmd.ProcessState.String()
	c.record.Codex.Exit = how
	switch {
	case gone && killed:
		return "codex closed its stdout before the session ended"
	case gone:
		return "codex exited before the session ended: " + how
	case !finished:
		return "" // the reason is a failure already
	case killed:
		return "codex did not end within 5s of its stdin closing and was killed"
	case !cmd.ProcessState.Success():
		return "codex ended with " + how + " after the session"
	}
	return ""
}

// reapOrphans collects, until codex has ended, the adopted processes that have
// exited, as init would. Codex itself is left to its exec.Cmd.
func reapOrphans(codex int, ended <-chan struct{}) {
	for {
		select {
		case <-ended:
			return
		case <-time.After(50 * time.Millisecond):
		}
		for _, pid := range childPids() {
			if pid != codex {
				_, _ = syscall.Wait4(pid, nil, syscall.WNOHANG, nil)
			}
		}
	}
}

// inherited are the children this process had when run started.
var inherited []int

// killDescendants kills every process of the session. run makes this process a
// child subreaper, so a process that loses its parent becomes a child here:
// killing and reaping the children until there is none reaches them all,
// whatever their group, session or environment. Only this function and
// reapOrphans reap those, never at the same time, so a pid it read cannot have
// passed to another process. It is called while no exec.Cmd waits, and returns
// false when a process would not die.
func killDescendants() bool {
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		children := childPids()
		if len(children) == 0 {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		for _, pid := range children {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			_, _ = syscall.Wait4(pid, nil, syscall.WNOHANG, nil)
		}
	}
}

func childPids() []int {
	self := strconv.Itoa(os.Getpid())
	var pids []int
	stats, _ := filepath.Glob("/proc/[0-9]*/stat")
	for _, path := range stats {
		data, err := os.ReadFile(path)
		if err != nil {
			continue // it ended meanwhile
		}
		// The name, in parentheses, may hold spaces: state and parent follow it.
		fields := strings.Fields(string(data[bytes.LastIndexByte(data, ')')+1:]))
		if len(fields) > 1 && fields[1] == self {
			if pid, _ := strconv.Atoi(filepath.Base(filepath.Dir(path))); !slices.Contains(inherited, pid) {
				pids = append(pids, pid)
			}
		}
	}
	return pids
}

func interfaceNames() []string {
	names := []string{}
	interfaces, err := net.Interfaces()
	if err != nil {
		return []string{"unknown: " + err.Error()}
	}
	for _, i := range interfaces {
		names = append(names, i.Name)
	}
	return names
}

// files lists the files of a folder, without what git keeps.
func files(dir string) ([]string, error) {
	out := []string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		name, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		out = append(out, name)
		return nil
	})
	return out, err
}
