package plugingen_test

// The hooks in shell of the plugin for Codex that are its own, run here as hooks/shell.json runs them, with a
// HOME, a CODEX_HOME and a data folder of the test: the session start (trysm-codex-14) and, below, the denial
// of a delivery (trysm-codex-15).

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

// codexInstall is the plugin for Codex written to a folder of the test, with a repository that holds a wiki
// and a folder inside it.
type codexInstall struct {
	t                                           *testing.T
	root, home, codex, data, project, subfolder string
}

func newCodexInstall(t *testing.T) *codexInstall {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh on PATH")
	}
	tmp := t.TempDir()
	c := &codexInstall{t: t, root: filepath.Join(tmp, "plugin"), home: filepath.Join(tmp, "home"),
		codex: filepath.Join(tmp, "codex"), data: filepath.Join(tmp, "data"), project: filepath.Join(tmp, "project")}
	c.subfolder = filepath.Join(c.project, "sub", "folder")
	for path, f := range codexPlanned(t) {
		writeFile(t, filepath.Join(c.root, filepath.FromSlash(path)), string(f.Content))
	}
	writeFile(t, filepath.Join(c.project, "docs", "trysm", "README.md"), "# The wiki of the test\n")
	writeFile(t, filepath.Join(c.subfolder, "keep"), "")
	gitInit(t, c.project, false)
	return c
}

func (c *codexInstall) env(extra ...string) []string {
	return append([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + c.home, "CODEX_HOME=" + c.codex,
		"CLAUDE_PLUGIN_ROOT=" + c.root, "CLAUDE_PLUGIN_DATA=" + c.data}, extra...)
}

// shell runs command as Codex runs a hook: in the session's folder, with the input on its stdin.
func (c *codexInstall) shell(command, source, id string, env []string) string {
	c.t.Helper()
	input, err := json.Marshal(map[string]any{"session_id": id, "cwd": c.subfolder, "hook_event_name": "SessionStart", "source": source})
	if err != nil {
		c.t.Fatal(err)
	}
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = c.subfolder
	cmd.Env = env
	cmd.Stdin = strings.NewReader(string(input))
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil || stderr.Len() != 0 {
		c.t.Fatalf("%s: %v, stderr %q", command, err, stderr.String())
	}
	return string(out)
}

const codexSessionStartCommand = `sh "${CLAUDE_PLUGIN_ROOT}/hooks/session-start.sh"`

func (c *codexInstall) start(env ...string) string {
	c.t.Helper()
	return c.shell(codexSessionStartCommand, "startup", "s-1", c.env(env...))
}

// The two rules of the build mode builder, by how their lines end.
var builderLoadRules = []string{"(builder-load-2).", "(builder-load-3)."}

func (c *codexInstall) wantMode(out, mode string) {
	c.t.Helper()
	for _, rule := range builderLoadRules {
		if got := strings.Contains(out, rule); got != (mode == "builder") {
			c.t.Errorf("mode %s: the output holds %q: %v", mode, rule, got)
		}
	}
}

func TestCodexSessionStartPrintsTheRulesTheFolderOfThePluginAndTheWiki(t *testing.T) {
	c := newCodexInstall(t)
	out := c.start()

	c.wantMode(out, "main")
	var want []string
	for _, line := range strings.Split(string(codexPlanned(t)["rules.md"].Content), "\n") {
		if !strings.Contains(line, "(builder-load-2)") && !strings.Contains(line, "(builder-load-3)") {
			want = append(want, line)
		}
	}
	for _, part := range []string{
		strings.Join(want, "\n"),
		"The folder of the trysm plugin is `" + c.root + "`: it is what the skills write as `<plugin>`.",
		"`trysm` in a command, as in what a hook says, is that folder's `bin/trysm`, which Codex does not put on the PATH.\n",
		"\n# The wiki: docs/trysm/README.md\n\n# The wiki of the test\n",
	} {
		if !strings.Contains(out, part) {
			t.Errorf("the output does not hold %q:\n%s", part, out)
		}
	}
}

// Codex has no options of a plugin and no driven session, so none of them changes what is printed.
func TestCodexSessionStartHasNoLanguageQuestionNoOptionsAndNoDrivenSession(t *testing.T) {
	c := newCodexInstall(t)
	writeFile(t, filepath.Join(c.project, "AGENTS.md"), "Build mode: builder\n")
	plain := c.start()

	got := c.start("CLAUDE_PLUGIN_OPTION_LANGUAGE=Spanish", "CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=off",
		"CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS=auto", "PLAYBOOK_DRIVEN_BY=driver")

	if got != plain {
		t.Errorf("an option or a driven session changed the output:\n%s", got)
	}
	for _, gone := range []string{"Spanish", "language to reply in", "This session is driven", "Clean sessions", "trysm option"} {
		if strings.Contains(got, gone) {
			t.Errorf("the output says %q", gone)
		}
	}
	if _, err := os.Stat(filepath.Join(c.data, "language-asked")); err == nil {
		t.Error("a language record was kept")
	}
}

// The mode is read from the AGENTS.md at the root of the repository, else from that of CODEX_HOME, and the
// session start and the two inline hooks agree.
func TestTheCodexHooksReadTheBuildModeFromTheAgentsFiles(t *testing.T) {
	for name, tc := range map[string]struct {
		project, user, mode string
		// elsewhere are files that Codex does not read, which say builder.
		elsewhere bool
	}{
		"no line":                        {mode: "main"},
		"the project says builder":       {project: "# P\n\nBuild mode: builder\n", mode: "builder"},
		"the user says builder":          {user: "- Build mode: builder  \r\n", mode: "builder"},
		"the project wins with main":     {project: "* Build mode: main\n", user: "Build mode: builder\n", mode: "main"},
		"the project wins with builder":  {project: "Build mode: builder\n", user: "Build mode: main\n", mode: "builder"},
		"the first valid line":           {project: "Build mode: main\nBuild mode: builder\n", mode: "main"},
		"not the whole line":             {project: "Build mode: builder, please\n  Build mode: builder\n1. Build mode: builder\n", mode: "main"},
		"no line in the project's file":  {project: "# P\n", user: "Build mode: builder\n", mode: "builder"},
		"what Claude Code reads is not ": {elsewhere: true, mode: "main"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCodexInstall(t)
			var extra []string
			if tc.project != "" {
				writeFile(t, filepath.Join(c.project, "AGENTS.md"), tc.project)
			}
			if tc.user != "" {
				writeFile(t, filepath.Join(c.codex, "AGENTS.md"), tc.user)
			}
			if tc.elsewhere {
				other := t.TempDir()
				for _, path := range []string{filepath.Join(c.project, "CLAUDE.md"), filepath.Join(c.project, "CLAUDE.local.md"),
					filepath.Join(c.home, ".claude", "CLAUDE.md"), filepath.Join(other, "AGENTS.md"), filepath.Join(other, "CLAUDE.local.md")} {
					writeFile(t, path, "Build mode: builder\n")
				}
				extra = []string{"CLAUDE_PROJECT_DIR=" + other, "CLAUDE_CONFIG_DIR=" + filepath.Join(c.home, ".claude")}
			}

			c.wantMode(c.start(extra...), tc.mode)

			line := string(codexPlanned(t)["hooks/builder-mode.md"].Content)
			got := c.shell(c.inline("builder-mode.md"), "startup", "s-1", c.env(extra...))
			if want := map[string]string{"builder": line, "main": ""}[tc.mode]; got != want {
				t.Errorf("the builder-mode hook printed %q, want %q", got, want)
			}
		})
	}
}

// Without CODEX_HOME the user's file is that of ~/.codex.
func TestTheCodexHooksFallBackToTheCodexFolderOfTheHome(t *testing.T) {
	c := newCodexInstall(t)
	writeFile(t, filepath.Join(c.home, ".codex", "AGENTS.md"), "Build mode: builder\n")
	writeFile(t, filepath.Join(c.home, ".codex", "rules", "trysm.rules"), "x\n")
	env := slices.DeleteFunc(c.env(), func(v string) bool { return strings.HasPrefix(v, "CODEX_HOME=") })

	c.wantMode(c.shell(codexSessionStartCommand, "startup", "s-1", env), "builder")

	if got := c.record("s-1"); got != "present\n" {
		t.Errorf("the record is %q, want present", got)
	}
}

// inline is the SessionStart command of hooks/shell.json that prints the file name.
func (c *codexInstall) inline(name string) string {
	c.t.Helper()
	var found []string
	for _, hook := range codexSessionStartHooks(c.t) {
		if command, _ := hook["command"].(string); strings.Contains(command, "/hooks/"+name) {
			found = append(found, command)
		}
	}
	if len(found) != 1 {
		c.t.Fatalf("%d commands of shell.json print %s", len(found), name)
	}
	return found[0]
}

func codexSessionStartHooks(t *testing.T) []map[string]any {
	t.Helper()
	var file struct {
		Hooks map[string][]struct{ Hooks []map[string]any }
	}
	if err := json.Unmarshal(codexPlanned(t)["hooks/shell.json"].Content, &file); err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	for _, entry := range file.Hooks["SessionStart"] {
		out = append(out, entry.Hooks...)
	}
	return out
}

func TestTheCodexAskFirstHookLooksInTheAgentsFileOfTheUser(t *testing.T) {
	c := newCodexInstall(t)
	rule := string(codexPlanned(t)["hooks/ask-first.md"].Content)
	writeFile(t, filepath.Join(c.home, ".claude", "CLAUDE.md"), rule)
	ask := c.inline("ask-first.md")

	if got := c.shell(ask, "startup", "s-1", c.env()); got != rule {
		t.Errorf("with the line in no file Codex reads, the hook printed %q", got)
	}
	writeFile(t, filepath.Join(c.codex, "AGENTS.md"), "- "+rule)
	if got := c.shell(ask, "startup", "s-1", c.env()); got != "" {
		t.Errorf("with the line in the user's AGENTS.md, the hook printed %q", got)
	}
}

// Codex loads AGENTS.override.md of the user's folder in place of AGENTS.md when it holds more than white
// space, so the hook looks in the one that is loaded.
func TestTheCodexAskFirstHookLooksInTheOverrideWhenCodexLoadsIt(t *testing.T) {
	for name, tc := range map[string]struct {
		override, agents string
		silent           bool
	}{
		"an override without the line":        {override: "# Mine\n", agents: "RULE"},
		"an override with the line":           {override: "RULE", silent: true},
		"an empty override, the line beside":  {override: "", agents: "RULE", silent: true},
		"a blank override, the line beside":   {override: " \n\t\r\n", agents: "RULE", silent: true},
		"a blank override, no line beside it": {override: "\n", agents: "# Mine\n"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCodexInstall(t)
			rule := string(codexPlanned(t)["hooks/ask-first.md"].Content)
			writeFile(t, filepath.Join(c.codex, "AGENTS.override.md"), strings.ReplaceAll(tc.override, "RULE", rule))
			writeFile(t, filepath.Join(c.codex, "AGENTS.md"), strings.ReplaceAll(tc.agents, "RULE", rule))

			got := c.shell(c.inline("ask-first.md"), "startup", "s-1", c.env())

			if want := map[bool]string{true: "", false: rule}[tc.silent]; got != want {
				t.Errorf("the hook printed %q, want %q", got, want)
			}
		})
	}
}

// readmeBudget is the number that pattern finds in a script of a session start: the budget of the README in
// that of Codex, and what the rules and the README share in that of the other plugin.
func readmeBudget(t *testing.T, script, pattern string) int {
	t.Helper()
	m := regexp.MustCompile(pattern).FindStringSubmatch(script)
	if m == nil {
		t.Fatalf("the script has no %s", pattern)
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Any README that loads in the other plugin loads here, in each mode, and the largest output fits the limit
// that the hook sets for itself.
func TestTheCodexSessionStartLoadsTheLargestReadmeWithinItsLimit(t *testing.T) {
	budget := readmeBudget(t, string(codexPlanned(t)["hooks/session-start.sh"].Content), `(?m)^budget=([0-9]+)$`)
	if other := readmeBudget(t, string(planned(t)["hooks/session-start.sh"].Content), `budget=\$\(\(([0-9]+) - size\)\)`); budget < other {
		t.Errorf("budget = %d, under the %d of the Claude Code plugin", budget, other)
	}
	limit := 0
	for _, hook := range codexSessionStartHooks(t) {
		if hook["command"] == codexSessionStartCommand {
			n, _ := hook["additionalContextLimit"].(float64)
			limit = int(n)
		}
	}
	for _, mode := range []string{"main", "builder"} {
		c := newCodexInstall(t)
		writeFile(t, filepath.Join(c.project, "AGENTS.md"), "Build mode: "+mode+"\n")
		readme := filepath.Join(c.project, "docs", "trysm", "README.md")
		full := strings.Repeat("x", budget-4) + "end\n"
		writeFile(t, readme, full)

		out := c.start()

		if !strings.Contains(out, full) {
			t.Errorf("%s: a README of %d bytes did not load", mode, len(full))
		}
		// Codex counts 4 bytes a token. The folder of the plugin may be as long as a path can be, and
		// a quarter of the limit is left as margin.
		largest := len(out) - len(c.root) + 4096
		if largest > limit*4*3/4 {
			t.Errorf("%s: the largest output is %d bytes, over three quarters of the limit of %d tokens", mode, largest, limit)
		}

		writeFile(t, readme, full+"x")
		out = c.start()
		if strings.Contains(out, full) || !strings.Contains(out, "\ndocs/trysm/README.md is over "+strconv.Itoa(budget)+" characters, too long to load with the rules: read it first, and shorten it.\n") {
			t.Errorf("%s: a README over the budget: %q", mode, out[max(0, len(out)-300):])
		}
	}
}

// record is what the record of the session holds, "" when there is none.
func (c *codexInstall) record(id string) string {
	c.t.Helper()
	data, err := os.ReadFile(filepath.Join(c.data, "command-rules", id))
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil {
		c.t.Fatal(err)
	}
	return string(data)
}

func (c *codexInstall) rules(there bool) {
	c.t.Helper()
	path := filepath.Join(c.codex, "rules", "trysm.rules")
	if there {
		writeFile(c.t, path, "x\n")
	} else if err := os.RemoveAll(path); err != nil {
		c.t.Fatal(err)
	}
}

func TestCodexSessionStartRecordsWhetherTheCommandRulesWereThere(t *testing.T) {
	for _, source := range []string{"startup", "resume", "clear", "fork"} {
		t.Run(source, func(t *testing.T) {
			c := newCodexInstall(t)
			run := func() { c.shell(codexSessionStartCommand, source, "0199-abc", c.env()) }
			for _, there := range []bool{false, true, false} {
				c.rules(there)
				run()
				if want := map[bool]string{true: "present\n", false: "absent\n"}[there]; c.record("0199-abc") != want {
					t.Errorf("rules there %v: the record is %q, want %q", there, c.record("0199-abc"), want)
				}
			}
		})
	}
	// An empty file gives Codex no rule.
	t.Run("an empty file", func(t *testing.T) {
		c := newCodexInstall(t)
		writeFile(t, filepath.Join(c.codex, "rules", "trysm.rules"), "")
		c.start()
		if got := c.record("s-1"); got != "absent\n" {
			t.Errorf("the record is %q, want absent", got)
		}
	})
	t.Run("never on compact", func(t *testing.T) {
		c := newCodexInstall(t)
		out := c.shell(codexSessionStartCommand, "compact", "s-1", c.env())
		if !strings.Contains(out, "The folder of the trysm plugin") || c.record("s-1") != "" {
			t.Errorf("a compaction with no record: record %q, output %q", c.record("s-1"), out)
		}
		c.start()
		c.rules(true)
		c.shell(codexSessionStartCommand, "compact", "s-1", c.env())
		if got := c.record("s-1"); got != "absent\n" {
			t.Errorf("after a compaction the record is %q, want absent", got)
		}
	})
}

func TestCodexSessionStartWritesNoRecordForAnIdThatIsNoSafeFileName(t *testing.T) {
	c := newCodexInstall(t)
	c.rules(true)
	for _, id := range []string{"", "..", "../up", "a/b", "a b", "a\nb", "a.b", "*"} {
		out := c.shell(codexSessionStartCommand, "startup", id, c.env())
		if !strings.Contains(out, "# Rules") {
			t.Errorf("id %q: no rules", id)
		}
	}
	entries, _ := os.ReadDir(filepath.Join(c.data, "command-rules"))
	if len(entries) != 0 {
		t.Errorf("records were written: %v", entries)
	}
	if _, err := os.Stat(filepath.Join(c.data, "up")); err == nil {
		t.Error("a file was written outside the records")
	}
}

func TestCodexSessionStartPrintsTheRulesWhenTheRecordCannotBeWritten(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes in a read-only folder")
	}
	t.Run("the data folder is a file", func(t *testing.T) {
		c := newCodexInstall(t)
		writeFile(t, c.data, "")
		if out := c.start(); !strings.Contains(out, "# Rules") || !strings.Contains(out, "# The wiki of the test") {
			t.Errorf("output %q", out)
		}
	})
	// Neither way of writing an old record may leave "present" after a start that found no rules.
	for name, lock := range map[string]func(records string) (string, os.FileMode){
		"a read-only folder": func(records string) (string, os.FileMode) { return records, 0o555 },
		"a read-only file":   func(records string) (string, os.FileMode) { return filepath.Join(records, "s-1"), 0o444 },
	} {
		t.Run(name, func(t *testing.T) {
			c := newCodexInstall(t)
			c.rules(true)
			c.start()
			c.rules(false)
			path, mode := lock(filepath.Join(c.data, "command-rules"))
			if err := os.Chmod(path, mode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(path, 0o755) })

			out := c.start()

			if !strings.Contains(out, "# Rules") || c.record("s-1") == "present\n" {
				t.Errorf("record %q, output of %d bytes", c.record("s-1"), len(out))
			}
		})
	}
}

func TestCodexSessionStartRemovesRecordsOlderThanThirtyDays(t *testing.T) {
	c := newCodexInstall(t)
	records := filepath.Join(c.data, "command-rules")
	age := func(name string, days int) {
		path := filepath.Join(records, name)
		writeFile(t, path, "present\n")
		at := time.Now().Add(-time.Duration(days)*24*time.Hour - time.Hour)
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	age("old", 31)
	age("recent", 29)
	age("s-1", 60)

	c.shell(codexSessionStartCommand, "compact", "s-2", c.env())
	if c.record("old") == "" {
		t.Error("a compaction, which writes no record, removed one")
	}
	c.shell(codexSessionStartCommand, "resume", "s-1", c.env())

	if c.record("old") != "" || c.record("recent") != "present\n" || c.record("s-1") != "absent\n" {
		t.Errorf("old %q, recent %q, current %q", c.record("old"), c.record("recent"), c.record("s-1"))
	}
}

// Codex shows the user nothing of the stderr of a hook that fails, so the download says its failure in the
// systemMessage of a hook that ends well.
func TestTheCodexDownloadSaysWhyItFailedWhereCodexShowsIt(t *testing.T) {
	c := newCodexInstall(t)
	release := "url http://127.0.0.1:1/\"quoted\"\n"
	for _, target := range plugingen.Targets {
		release += strings.Repeat("0", 64) + "  " + brand.EngineBinaryName + "-" + target + "\n"
	}
	writeFile(t, filepath.Join(c.root, ".codex-plugin", "engine.release"), release)

	// curl says its own error on stderr, which Codex drops, so only the status and stdout are judged.
	cmd := exec.Command("sh", filepath.Join(c.root, "hooks", "fetch-engine.sh"))
	cmd.Env = c.env()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %q", err, out)
	}

	var reply map[string]string
	if err := json.Unmarshal(out, &reply); err != nil {
		t.Fatalf("not JSON: %v: %q", err, out)
	}
	for _, want := range []string{"trysm: ", `"quoted"`, "without the engine"} {
		if len(reply) != 1 || !strings.Contains(reply["systemMessage"], want) {
			t.Errorf("reply %v does not say %q", reply, want)
		}
	}
}

// What each reason of a denial says, and no other does.
const (
	causeRules    = "no record of the command rules"
	causeNever    = "approval policy is `never`"
	causeNotPlain = "asks only for a plain command"
)

// askCommand is the command of hooks/shell.json that runs ask.sh.
func askCommand(t *testing.T) string {
	t.Helper()
	var file struct {
		Hooks map[string][]struct{ Hooks []struct{ Command string } }
	}
	if err := json.Unmarshal(codexPlanned(t)["hooks/shell.json"].Content, &file); err != nil {
		t.Fatal(err)
	}
	for _, entry := range file.Hooks["PreToolUse"] {
		for _, hook := range entry.Hooks {
			if strings.Contains(hook.Command, "/hooks/ask.sh") {
				return hook.Command
			}
		}
	}
	t.Fatal("no command of shell.json runs ask.sh")
	return ""
}

type askRun struct {
	stdout, stderr string
	status         int
}

// run gives the hook input, as Codex writes it, on stdin.
func (c *codexInstall) run(command, input string, env []string) askRun {
	c.t.Helper()
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = c.subfolder
	cmd.Env = env
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		c.t.Fatal(err)
	}
	return askRun{stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()}
}

// askInput is the input of the hook, with escaped as the command, already written as JSON writes it.
func askInput(mode, escaped string) string {
	return `{"session_id":"s-1","cwd":"/nowhere","hook_event_name":"PreToolUse","permission_mode":"` + mode +
		`","tool_name":"Bash","tool_input":{"command":"` + escaped + `"}}`
}

func jsonEscaped(t *testing.T, command string) string {
	t.Helper()
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(command); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(b.String()), `"`), `"`)
}

// ask is the cause the hook denies the command with, "" when it says nothing.
func (c *codexInstall) ask(command, mode, escaped string) string {
	c.t.Helper()
	r := c.run(command, askInput(mode, escaped), c.env())
	if r.status != 0 || r.stderr != "" {
		c.t.Fatalf("%q: exit %d, stderr %q", escaped, r.status, r.stderr)
	}
	if r.stdout == "" {
		return ""
	}
	var reply struct {
		HookSpecificOutput struct{ HookEventName, PermissionDecision, PermissionDecisionReason string }
	}
	if err := json.Unmarshal([]byte(r.stdout), &reply); err != nil {
		c.t.Fatalf("%q: not JSON: %v: %q", escaped, err, r.stdout)
	}
	out := reply.HookSpecificOutput
	if out.HookEventName != "PreToolUse" || out.PermissionDecision != "deny" {
		c.t.Fatalf("%q: %q", escaped, r.stdout)
	}
	var causes []string
	for _, cause := range []string{causeRules, causeNever, causeNotPlain} {
		if strings.Contains(out.PermissionDecisionReason, cause) {
			causes = append(causes, cause)
		}
	}
	if len(causes) != 1 {
		c.t.Fatalf("%q: the reason names %v: %q", escaped, causes, out.PermissionDecisionReason)
	}
	return causes[0]
}

// setRecord writes state as the record of the session s-1, or removes it.
func (c *codexInstall) setRecord(state string) {
	c.t.Helper()
	path := filepath.Join(c.data, "command-rules", "s-1")
	if err := os.RemoveAll(path); err != nil {
		c.t.Fatal(err)
	}
	if state != "" {
		writeFile(c.t, path, state)
	}
}

// claudeForms are the forms the detection of the shell hook is tested on in testdata/hooks_test.sh, escaped as
// JSON: those that deliver and those that do not.
func claudeForms(t *testing.T) (delivering, silent []string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(overlaytest.RepoRoot(t), "engine", "plugingen", "testdata", "hooks_test.sh"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	start := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "ask() {") })
	end := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "# When the hook cannot read") })
	if start < 0 || end < start {
		t.Fatal("hooks_test.sh has no lists of ask.sh")
	}
	for i := start + 1; i < end; i++ {
		line := lines[i]
		switch {
		case strings.HasPrefix(line, "for c in "):
			// The words of a for loop, which sh itself reads, unquoted.
			list := strings.TrimPrefix(line, "for c in ")
			for !strings.HasSuffix(list, "; do") {
				i++
				list += "\n" + lines[i]
			}
			out, err := exec.Command("sh", "-c", `printf '%s\0' `+strings.TrimSuffix(list, "; do")).Output()
			if err != nil {
				t.Fatal(err)
			}
			words := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
			if strings.HasPrefix(lines[i+1], "  case ") {
				delivering = append(delivering, words...)
			} else {
				silent = append(silent, words...)
			}
		case strings.HasSuffix(line, "<<'CASES'"):
			to := &silent
			if strings.HasPrefix(lines[i-1], "  case ") {
				to = &delivering
			}
			for i++; lines[i] != "CASES"; i++ {
				*to = append(*to, lines[i])
			}
		}
	}
	if len(delivering) < 100 || len(silent) < 50 {
		t.Fatalf("%d delivering and %d silent forms", len(delivering), len(silent))
	}
	return delivering, silent
}

func TestTheCodexHookDeniesEveryDeliveringFormThatIsNotPlain(t *testing.T) {
	delivering, silent := claudeForms(t)
	c := newCodexInstall(t)
	hook := askCommand(t)
	var passed []string
	for _, escaped := range delivering {
		c.setRecord("absent\n")
		if got := c.ask(hook, "default", escaped); got != causeRules {
			t.Errorf("no rules, %q: %q", escaped, got)
		}
		c.setRecord("present\n")
		switch got := c.ask(hook, "default", escaped); got {
		case "":
			passed = append(passed, escaped)
		case causeNotPlain:
		default:
			t.Errorf("with rules, %q: %q", escaped, got)
		}
	}
	want := []string{`git push origin main`, `cd x && git push`, `gh pr create --fill`, `gh release create v1`,
		`echo hi\ngit push`, `gh release upload v1 a.tgz`}
	if !slices.Equal(passed, want) {
		t.Errorf("with rules these pass:\n%q\nwant\n%q", passed, want)
	}
	for _, escaped := range silent {
		for _, record := range []string{"absent\n", "present\n"} {
			c.setRecord(record)
			if got := c.ask(hook, "default", escaped); got != "" {
				t.Errorf("record %q, %q: %q", record, escaped, got)
			}
		}
	}
}

func TestTheCodexHookLetsAPlainDeliveryThroughOnlyWithRulesAndAnApprovalPolicyThatAsks(t *testing.T) {
	c := newCodexInstall(t)
	hook := askCommand(t)
	plain := []string{
		"git push", "git push origin main", "git push -u origin HEAD:main", "git 'push' origin \"main\"",
		"git pu\"sh\" origin", "git push origin main;", "git status --short && git push origin main",
		"git fetch || git push", "git add -A; git commit -m 'a $x `y` \\z > f # no'; git push",
		"git commit -m \"line one\nline two (x) # & ; | > \" && git push", "cd sub/folder\ngit push\n",
		"git push origin main | tail -n 1", "git push &&\ngh pr create --fill |\n cat", "\n\ngh pr merge 3 --squash\n\n",
		"gh pr create --title='A title' --body-file /tmp/body.md", "gh release create v1.2.0 --notes 'ñ é'",
		"gh release edit v1 --draft=false", "gh release delete v1 --yes", "gh release delete-asset v1 a.tgz",
		"gh release upload v1 a.tgz b,c@d+e%f", "gh pr view 1; git push", "git log --format=%H && git push",
	}
	for _, command := range plain {
		escaped := jsonEscaped(t, command)
		for _, s := range []struct{ record, mode, want string }{
			{"present\n", "default", ""},
			{"present\n", "bypassPermissions", causeNever},
			{"", "default", causeRules},
			{"absent\n", "default", causeRules},
			{"garbage\n", "default", causeRules},
			{"present\nabsent\n", "default", causeRules},
			{"absent\n", "bypassPermissions", causeRules},
		} {
			c.setRecord(s.record)
			if got := c.ask(hook, s.mode, escaped); got != s.want {
				t.Errorf("record %q, %s, %q: %q, want %q", s.record, s.mode, command, got, s.want)
			}
		}
	}
}

// What the grammar does not know to be plain is denied, though the rules are there.
func TestTheCodexHookDeniesWhatItsGrammarDoesNotKnow(t *testing.T) {
	c := newCodexInstall(t)
	hook := askCommand(t)
	c.setRecord("present\n")
	for _, command := range []string{
		"git -C dir push", "git push > push.log", "git push 2>&1", "git push < in", "B=main; git push origin $B",
		"git push origin $(git branch --show-current)", "git push origin `git branch --show-current`",
		"git push origin \"$B\"", "git push origin \"`x`\"", "git push origin \"a\\b\"", "git push origin a\\ b",
		"git push origin m*", "git push origin ma?n", "git push origin [m]ain", "git push origin {a,b}",
		"git push origin HEAD~1", "git push origin ^a", "git push origin =a", "git push origin ma=in {",
		"git push origin ñ", "git push # done", "git push &", "git push & git push", "git push |& cat",
		"git push;;", "; git push", "git push\n&& ls", "git push &&", "git push ||", "git push |", "git push; ;",
		"git push 'unclosed", "git push \"unclosed", "FOO=1 git push", "FOO=1; git push", "ls; FOO+=1; git push",
		"'git' push", "\"git\" push", "gi't' push", "if true; then git push; fi", "for x in a; do git push; done",
		"while true; do git push; done", "export A; git push", "unset A; git push", "declare -a x; git push",
		"local x; git push", "unsetenv x; git push", "readonly x; git push", "typeset x; git push", "time git push", "! git push",
		"{ git push; }", "(git push)", "[ -d x ] && git push", "[[ -d x ]] && git push", "function f; git push",
		"select x in a; do git push; done", "case x in a) git push;; esac",
		"git push\r\n", "git push x\x01", "git push x\x0c", "git push x\x08",
		"cat <<EOF\nx\nEOF\ngit push", "git push <<< x",
		"git --no-pager push", "git -c a=b push", "/usr/bin/git push", "env git push", "bash -c 'git push'",
		"git push && git -C dir push", "ls | xargs git push", "gh -R o/r pr merge 3", "gh pr --repo o/r merge 3",
		"gh api -X PUT repos/o/r/pulls/5/merge", "git push; gh api repos/o/r/pulls -f title=x",
	} {
		if got := c.ask(hook, "default", jsonEscaped(t, command)); got != causeNotPlain {
			t.Errorf("%q: %q, want the denial of what is not plain", command, got)
		}
	}
}

// Every form of the list, which U5 writes command rules from, passes as it is.
func TestTheCodexHookKnowsEveryFormOfTheListOfRules(t *testing.T) {
	want := []string{"git push", "gh pr create", "gh pr merge", "gh release create", "gh release edit",
		"gh release delete", "gh release delete-asset", "gh release upload"}
	var got []string
	for _, form := range plugingen.CodexRuleForms {
		got = append(got, strings.Join(form, " "))
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the forms are %q, want %q", got, want)
	}
	c := newCodexInstall(t)
	hook := askCommand(t)
	c.setRecord("present\n")
	for _, form := range got {
		if cause := c.ask(hook, "default", form+" x"); cause != "" {
			t.Errorf("%q: %q", form, cause)
		}
		c.setRecord("")
		if cause := c.ask(hook, "default", form+" x"); cause != causeRules {
			t.Errorf("%q with no record: %q", form, cause)
		}
		c.setRecord("present\n")
	}
}

// Codex lets a call go on when a hook ends with anything but 0 or 2, so a hook that fails ends with 2 and a
// text on stderr.
func TestTheCodexHookBlocksTheCallWhenItFails(t *testing.T) {
	tool := func(t *testing.T, dir, name string) {
		t.Helper()
		path, err := exec.LookPath(name)
		if err != nil {
			t.Skipf("no %s on PATH", name)
		}
		if err := os.Symlink(path, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	withPath := func(c *codexInstall, dir string) []string {
		return append(c.env(), "PATH="+dir)
	}
	remove := func(t *testing.T, c *codexInstall, rel string) []string {
		t.Helper()
		if err := os.Remove(filepath.Join(c.root, rel)); err != nil {
			t.Fatal(err)
		}
		return c.env()
	}
	for name, breaks := range map[string]func(t *testing.T, c *codexInstall) []string{
		"awk is missing": func(t *testing.T, c *codexInstall) []string {
			dir := t.TempDir()
			tool(t, dir, "sh")
			tool(t, dir, "cat")
			return withPath(c, dir)
		},
		"awk fails": func(t *testing.T, c *codexInstall) []string {
			dir := t.TempDir()
			tool(t, dir, "sh")
			tool(t, dir, "cat")
			if err := os.WriteFile(filepath.Join(dir, "awk"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			return withPath(c, dir)
		},
		"lib.sh is missing": func(t *testing.T, c *codexInstall) []string { return remove(t, c, "hooks/lib.sh") },
		"lib.sh is empty": func(t *testing.T, c *codexInstall) []string {
			writeFile(t, filepath.Join(c.root, "hooks", "lib.sh"), "")
			return c.env()
		},
		"ask.sh is missing": func(t *testing.T, c *codexInstall) []string { return remove(t, c, "hooks/ask.sh") },
	} {
		t.Run(name, func(t *testing.T) {
			c := newCodexInstall(t)
			c.setRecord("present\n")
			env := breaks(t, c)

			r := c.run(askCommand(t), askInput("default", "git -C dir push"), env)

			denied := r.status == 0 && strings.Contains(r.stdout, `"permissionDecision":"deny"`)
			blocked := r.status == 2 && strings.TrimSpace(r.stderr) != ""
			if !denied && !blocked {
				t.Errorf("the call goes on: exit %d, stdout %q, stderr %q", r.status, r.stdout, r.stderr)
			}
		})
	}
}

// An awk that reads the input and fails on the command leaves a command the hook cannot read.
func TestTheCodexHookDeniesACommandItsDetectionCannotRead(t *testing.T) {
	c := newCodexInstall(t)
	c.setRecord("present\n")
	awk, err := exec.LookPath("awk")
	if err != nil {
		t.Skip("no awk on PATH")
	}
	dir := t.TempDir()
	// The detection is the awk that gets the variable want.
	stub := "#!/bin/sh\ncase \"$*\" in *want=*) exit 2 ;; esac\nexec '" + awk + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "awk"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}

	r := c.run(askCommand(t), askInput("default", "ls"), append(c.env(), "PATH="+dir+":"+os.Getenv("PATH")))

	if r.status != 0 || !strings.Contains(r.stdout, `"permissionDecision":"deny"`) {
		t.Errorf("exit %d, stdout %q, stderr %q", r.status, r.stdout, r.stderr)
	}
}

// reason is the reason of the denial of an input, "" when the hook says nothing.
func (c *codexInstall) reason(input string) string {
	c.t.Helper()
	r := c.run(askCommand(c.t), input, c.env())
	if r.status != 0 || r.stderr != "" {
		c.t.Fatalf("%q: exit %d, stderr %q", input, r.status, r.stderr)
	}
	if r.stdout == "" {
		return ""
	}
	var reply struct {
		HookSpecificOutput struct{ PermissionDecisionReason string }
	}
	if err := json.Unmarshal([]byte(r.stdout), &reply); err != nil {
		c.t.Fatalf("%q: not JSON: %v: %q", input, err, r.stdout)
	}
	return reply.HookSpecificOutput.PermissionDecisionReason
}

// Codex matches no rule of a script with an argument that is empty and made of several quoted parts, which
// tree-sitter reads as one empty concatenation (review 16d3d2a74689-3/F1).
func TestTheCodexHookDeniesAnEmptyArgumentOfSeveralQuotedParts(t *testing.T) {
	c := newCodexInstall(t)
	hook := askCommand(t)
	c.setRecord("present\n")
	for command, want := range map[string]string{
		"git push origin main \"\"''":       causeNotPlain,
		"git push ''''":                     causeNotPlain,
		"echo ''\"\"; git push origin main": causeNotPlain,
		"git push origin main \"\" ''":      "",
		"git push origin \"\"a ''\"b\"":     "",
	} {
		if got := c.ask(hook, "default", jsonEscaped(t, command)); got != want {
			t.Errorf("%q: %q, want %q", command, got, want)
		}
	}
}

// What holds no command to read is blocked (review 16d3d2a74689-3/F2).
func TestTheCodexHookBlocksAnInputWithNoCommandToRead(t *testing.T) {
	c := newCodexInstall(t)
	c.setRecord("present\n")
	failingCat := t.TempDir()
	if err := os.WriteFile(filepath.Join(failingCat, "cat"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	broken := append(c.env(), "PATH="+failingCat+":"+os.Getenv("PATH"))
	for name, tc := range map[string]struct {
		input string
		env   []string
	}{
		"empty stdin":  {"", c.env()},
		"no command":   {`{"session_id":"s-1","permission_mode":"default","tool_input":{}}`, c.env()},
		"an empty one": {askInput("default", ""), c.env()},
		"cat fails":    {askInput("default", "git -C dir push"), broken},
	} {
		if r := c.run(askCommand(t), tc.input, tc.env); r.status != 2 || strings.TrimSpace(r.stderr) == "" || r.stdout != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", name, r.status, r.stdout, r.stderr)
		}
	}
}

// No gh pr or gh release command does all that gh api does, so the reason says who runs the rest
// (review 16d3d2a74689-3/F4).
func TestTheCodexHookSaysWhoRunsAGhAPICallThatHasNoOtherForm(t *testing.T) {
	c := newCodexInstall(t)
	input := askInput("default", "gh api repos/o/r/pulls/5/comments/1/replies -f body=done")
	for record, want := range map[string]string{
		"present\n": "In place of gh api, use the gh pr or gh release command that does the same; when none does, the person runs it.",
		"":          "a gh api call that delivers is denied even then: use the gh pr or gh release command that does the same, and when none does, the person runs it.",
	} {
		c.setRecord(record)
		if got := c.reason(input); !strings.Contains(got, want) {
			t.Errorf("record %q: the reason %q does not say %q", record, got, want)
		}
	}
}

// A backslash that the command holds is no escape of a control character, and only the command is looked at
// (review 16d3d2a74689-3/F5).
func TestTheCodexHookReadsALiteralBackslashAsOne(t *testing.T) {
	c := newCodexInstall(t)
	c.setRecord("present\n")
	for _, command := range []string{
		`git commit -m ` + `'a \b \f \r \u C:\users' && git push`, `git push origin main -o ` + `'\\u\'`,
	} {
		if got := c.reason(askInput("default", jsonEscaped(t, command))); got != "" {
			t.Errorf("%q: %q", command, got)
		}
	}
	input := strings.Replace(askInput("default", "git push"), "/nowhere", `/a\\u\\r`, 1)
	if got := c.reason(input); got != "" {
		t.Errorf("a backslash in cwd: %q", got)
	}
	for _, escaped := range []string{`git push x\r`, `git push x\b`, `git push x\f`, `git push x\u0001`, `git push x \\\r`} {
		if got := c.reason(askInput("default", escaped)); !strings.Contains(got, causeNotPlain) {
			t.Errorf("%q: %q", escaped, got)
		}
	}
}

// Only the approval policy that Codex calls default can ask (review 16d3d2a74689-3/F6).
func TestTheCodexHookDeniesAPermissionModeItDoesNotKnow(t *testing.T) {
	c := newCodexInstall(t)
	hook := askCommand(t)
	c.setRecord("present\n")
	for _, mode := range []string{"", "plan", "acceptEdits", "Default"} {
		if got := c.ask(hook, mode, "git push"); got != causeNever {
			t.Errorf("mode %q: %q", mode, got)
		}
	}
	missing := strings.Replace(askInput("default", "git push"), `"permission_mode":"default",`, "", 1)
	if got := c.reason(missing); !strings.Contains(got, causeNever) {
		t.Errorf("no permission_mode: %q", got)
	}
}
