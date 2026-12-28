package plugingen_test

// The session start of the plugin for Codex (trysm-codex-14): a script of its own, run here as the hook of
// hooks/shell.json runs it, with a HOME, a CODEX_HOME and a data folder of the test.

import (
	"encoding/json"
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
