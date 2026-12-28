package plugingen_test

// The table of texts of the plugin for Codex (trysm-codex-12): what ships names nothing of Claude Code and
// sends the agent to nothing that is not shipped, but for the exceptions below, each with its reason.

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

// exception lets one file hold one text that a rule forbids.
type exception struct{ path, text, reason string }

// claudeNames are what only Claude Code has. A rule with a group forbids the group.
var claudeNames = []*regexp.Regexp{
	// The product, the agent, its command, CLAUDE.md, ~/.claude, .claude-plugin and every CLAUDE_* variable.
	regexp.MustCompile(`(?i)claude[a-z0-9_]*`),
	regexp.MustCompile(`AskUserQuestion|multiSelect|SendMessage|subagent_type`),
	regexp.MustCompile(`/trysm:`),
	// An agent is trysm-<name>; $trysm:sweeper is the skill of that name.
	regexp.MustCompile(`(?:^|[^$\w-])(trysm:(?:auditor|builder|reviewer|sweeper|verifier))`),
	regexp.MustCompile("(?:^|[\\s`\"'(])(/(?:config|plugins?|reload-plugins|skill-doctor|context|skills))(?:$|[^\\w/-])"),
	regexp.MustCompile(`settings(?:\.local)?\.json|skillOverrides|MEMORY\.md|auto memory`),
	regexp.MustCompile(`(?i)\b(opus|sonnet|haiku)\b|output[ -]styles?`),
	// Its tools, the variable of a skill's argument, its folder for scratch files and its questions.
	regexp.MustCompile("\\$ARGUMENTS|run_in_background|\\bBash tool\\b|\\bRead tool\\b|\\bGlob\\b|\\bGrep\\b|`Agent`|scratchpad"),
	// The generator of this repository, which a user of the plugin does not have.
	regexp.MustCompile(`gadu-generate`),
}

// notShipped finds a reference to a skill, a part of a skill or a script. A rule with a group is judged by
// whether what the group names is shipped; a rule without one names what never is.
var notShipped = []*regexp.Regexp{
	regexp.MustCompile(`\$trysm:([a-z][a-z-]*)`),
	regexp.MustCompile("(?i)\\bskills? `([a-z][a-z-]*)`"),
	regexp.MustCompile("`(permissions|update|presets)`"),
	regexp.MustCompile(`\b([a-z][a-z0-9_-]*\.(?:sh|sed))\b`),
	regexp.MustCompile(`(?i)permissions wizard|\b(?:setup|tools) (?:part|explorer)\b|answered dialogs|dialogs\.jsonl`),
}

// shippedNames are the skills and the files of texts, which a reference may name.
func shippedNames(texts map[string]string) map[string]bool {
	out := map[string]bool{}
	for path := range texts {
		out[filepath.Base(path)] = true
		if rest, ok := strings.CutPrefix(path, "skills/"); ok {
			skill, _, _ := strings.Cut(rest, "/")
			out[skill] = true
		}
	}
	return out
}

// findings names, by file and line, what rules find in texts and no exception covers, then every exception
// with no reason or that covers nothing. A match of a group that shipped holds is no finding.
func findings(texts map[string]string, rules []*regexp.Regexp, shipped map[string]bool, exceptions []exception) []string {
	var out []string
	used := make([]bool, len(exceptions))
	paths := make([]string, 0, len(texts))
	for path := range texts {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for _, path := range paths {
		for n, line := range strings.Split(texts[path], "\n") {
			for _, rule := range rules {
				for _, m := range rule.FindAllStringSubmatchIndex(line, -1) {
					start, end := m[0], m[1]
					if len(m) > 2 && m[2] >= 0 {
						if shipped[line[m[2]:m[3]]] {
							continue
						}
						start, end = m[2], m[3]
					}
					covered := false
					for i, e := range exceptions {
						if e.path == path && covers(line, e.text, start, end) {
							used[i], covered = true, true
						}
					}
					if !covered {
						out = append(out, fmt.Sprintf("%s:%d: %q", path, n+1, line[start:end]))
					}
				}
			}
		}
	}
	for i, e := range exceptions {
		if e.reason == "" {
			out = append(out, fmt.Sprintf("the exception %q of %s has no reason", e.text, e.path))
		}
		if !used[i] {
			out = append(out, fmt.Sprintf("the exception %q of %s matches nothing: delete it", e.text, e.path))
		}
	}
	return out
}

// covers reports whether an occurrence of text in line holds line[start:end].
func covers(line, text string, start, end int) bool {
	for from := 0; text != ""; {
		i := strings.Index(line[from:], text)
		if i < 0 {
			break
		}
		if at := from + i; at <= start && end <= at+len(text) {
			return true
		}
		from += i + 1
	}
	return false
}

// committedCodex are the texts of the committed plugin for Codex, the manifest written by hand among them.
func committedCodex(t *testing.T) map[string]string {
	t.Helper()
	root := filepath.Join(overlaytest.RepoRoot(t), filepath.FromSlash(plugingen.CodexDir))
	texts := map[string]string{}
	err := filepath.WalkDir(root, func(p string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		texts[filepath.ToSlash(rel)] = string(content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(texts) == 0 {
		t.Fatal("the plugin for Codex holds no file")
	}
	return texts
}

const (
	hookVariable = "Codex sets it for a hook of a plugin"
	u3           = "a hook in shell, whose paths, messages and options the unit U3 of trysm-codex changes"
	u4           = "a hook of the engine, which the unit U4 of trysm-codex changes"
	look         = "the name of the design look the contract forbids, not the agent"
)

// join is the lists in one.
func join(lists ...[]exception) []exception {
	var out []exception
	for _, list := range lists {
		out = append(out, list...)
	}
	return out
}

// each is one exception of path for every text.
func each(path, reason string, texts ...string) []exception {
	out := make([]exception, len(texts))
	for i, text := range texts {
		out[i] = exception{path, text, reason}
	}
	return out
}

var namesAllowed = join(
	// Codex sets these two for a hook's command and its script.
	each("hooks/adopt.sh", hookVariable, "CLAUDE_PLUGIN_ROOT"),
	each("hooks/ask.sh", hookVariable, "CLAUDE_PLUGIN_ROOT"),
	each("hooks/commit-check.sh", hookVariable, "CLAUDE_PLUGIN_ROOT"),
	each("hooks/fetch-engine.sh", hookVariable, "CLAUDE_PLUGIN_ROOT", "CLAUDE_PLUGIN_DATA"),
	each("hooks/session-start.sh", hookVariable, "CLAUDE_PLUGIN_ROOT", "CLAUDE_PLUGIN_DATA"),
	each("hooks/shell.json", hookVariable, "CLAUDE_PLUGIN_ROOT"),
	each("hooks/engine.json", hookVariable, "CLAUDE_PLUGIN_ROOT", "CLAUDE_PLUGIN_DATA"),
	// The rest of the hooks in shell and of the engine's, left as they are.
	each("hooks/commit-check.sh", u3, "Claude"),
	each("hooks/fetch-engine.sh", u3, "Claude"),
	each("hooks/lib.sh", u3, "Claude", "CLAUDE_PROJECT_DIR"),
	each("hooks/session-start.sh", u3, "Claude", "CLAUDE.md", "CLAUDE.local.md", ".claude", "CLAUDE_CONFIG_DIR",
		"CLAUDE_PLUGIN_OPTION_LANGUAGE", "CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS", "CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS",
		"AskUserQuestion", "/config", "settings.json", "SendMessage"),
	each("hooks/shell.json", u3, "CLAUDE.md", "CLAUDE.local.md", ".claude", "CLAUDE_CONFIG_DIR", "CLAUDE_PROJECT_DIR"),
	each("hooks/engine.json", u4, "CLAUDE_PROJECT_DIR", "subagent_type", "trysm:builder"),
	each("skills/anti-generic-design/SKILL.md", look, "Claude/SaaS look"),
	each("skills/anti-generic-design/references/example-output.md", look, "Claude/SaaS look"),
	each("skills/_shared/anti-generic-design.md", look, "Claude/SaaS look"),
	each("skills/security-audit/ATTACK-CLASSES.md", "a path of a web server under review, not the command", "`/config`"),
	each("skills/audit/references/first-run.md", "the files of another tool, which adopting a project inventories", "`CLAUDE.md` and `.claude/rules/`"),
)

var referencesAllowed = each("NOTICE", "the attribution says what was copied into the Claude Code plugin; it sends no agent there",
	"presets.sh", "startup-context.sh", "settings-write.sh", "dialog-table.sh", "import-dialogs.sh", "redact.sed")

func TestTheCodexPluginNamesNothingOfClaudeCode(t *testing.T) {
	for _, problem := range findings(committedCodex(t), claudeNames, nil, namesAllowed) {
		t.Error(problem)
	}
}

func TestNoTextOfTheCodexPluginSendsTheAgentToWhatIsNotShipped(t *testing.T) {
	texts := committedCodex(t)
	for _, problem := range findings(texts, notShipped, shippedNames(texts), referencesAllowed) {
		t.Error(problem)
	}
}

// The two tests above find something when there is something to find.
func TestTheNameCheckFindsAForbiddenNameAndAStaleOrUnreasonedException(t *testing.T) {
	for _, name := range []string{
		"${CLAUDE_PLUGIN_ROOT}", "CLAUDE_PROJECT_DIR", "CLAUDE.md", "CLAUDE.local.md", "~/.claude", ".claude/rules/",
		".claude-plugin", "Claude Code", "ask Claude", "`claude --version`", "AskUserQuestion", "multiSelect", "SendMessage",
		"subagent_type", "/trysm:audit", "`trysm:builder`", "in /config (", "`/plugin`", "/reload-plugins", "/skill-doctor",
		"`/context`", "the menu `/skills`,", "settings.json", "settings.local.json", "skillOverrides", "MEMORY.md", "opus",
		"`sonnet`", "Haiku", "output style", "$ARGUMENTS", "run_in_background", "the Bash tool", "the scratchpad",
	} {
		got := findings(map[string]string{"a.md": "first line\n" + name}, claudeNames, nil, nil)
		if len(got) == 0 || !strings.HasPrefix(got[0], "a.md:2: ") {
			t.Errorf("%q gives %v, want a finding at a.md:2", name, got)
		}
	}
	for _, fine := range []string{"$trysm:sweeper", "trysm-builder", "~/.codex/AGENTS.md", "<plugin>/skills/_shared", "local registry/config"} {
		if got := findings(map[string]string{"a.md": fine}, claudeNames, nil, nil); len(got) != 0 {
			t.Errorf("%q gives %v, want none", fine, got)
		}
	}
	texts := map[string]string{"a.md": "the Claude/SaaS look, by Claude"}
	got := findings(texts, claudeNames, nil, []exception{{"a.md", "Claude/SaaS look", "a look"}})
	if want := []string{`a.md:1: "Claude"`}; !slices.Equal(got, want) {
		t.Errorf("an exception covers more than its text: %v, want %v", got, want)
	}
	got = findings(map[string]string{"a.md": "opus"}, claudeNames, nil, []exception{{"a.md", "opus", ""}, {"a.md", "gone", "why"}, {"b.md", "opus", "why"}})
	want := []string{
		`the exception "opus" of a.md has no reason`,
		`the exception "gone" of a.md matches nothing: delete it`,
		`the exception "opus" of b.md matches nothing: delete it`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings = %v, want %v", got, want)
	}
}

func TestTheReferenceCheckFindsWhatIsNotShipped(t *testing.T) {
	texts := map[string]string{
		"skills/audit/SKILL.md": "$trysm:audit and the skill `audit`, sh check-wiki.sh",
		"scripts/check-wiki.sh": "",
	}
	for _, bad := range []string{
		"$trysm:permissions", "the skill `update`", "the `deny` rules of `permissions`", "`presets`", "sh <plugin>/scripts/presets.sh",
		"with `settings-write.sh`", "redact.sed", "the permissions wizard", "the setup part", "the Tools part", "the answered dialogs",
	} {
		texts["a.md"] = bad
		if got := findings(texts, notShipped, shippedNames(texts), nil); len(got) == 0 {
			t.Errorf("%q gives no finding", bad)
		}
	}
	delete(texts, "a.md")
	if got := findings(texts, notShipped, shippedNames(texts), nil); len(got) != 0 {
		t.Errorf("what is shipped gives %v", got)
	}
}

// A source that was reworded stops the generator, which names the file and the text it looked for.
func TestCodexFilesFailsWhenATextOfTheTableIsNotThereOnce(t *testing.T) {
	const passage = "judge A on the agent file's model"
	for name, change := range map[string]func(string) string{
		"reworded": func(s string) string { return strings.Replace(s, passage, "judge A on its own model", 1) },
		"twice":    func(s string) string { return s + s },
	} {
		t.Run(name, func(t *testing.T) {
			root, _ := repoWithAPlugin(t)
			source := filepath.Join(root, "skills", "judgment-day", "SKILL.md")
			content, err := os.ReadFile(source)
			if err != nil {
				t.Fatal(err)
			}
			write(t, source, change(string(content)))

			_, err = plugingen.CodexFiles(root)

			if err == nil || !strings.Contains(err.Error(), "skills/judgment-day/SKILL.md") || !strings.Contains(err.Error(), passage) {
				t.Errorf("CodexFiles = %v, want an error that names the file and %q", err, passage)
			}
		})
	}
}

// Every skill whose texts write the folder of the plugin as <plugin> says once how to find it.
func TestEachSkillThatWritesThePluginFolderSaysWhereItIs(t *testing.T) {
	const line = "`<plugin>` stands for the folder of the trysm plugin"
	files := codexPlanned(t)
	uses := map[string]bool{}
	for path, f := range files {
		rest, ok := strings.CutPrefix(path, "skills/")
		if ok && strings.Contains(string(f.Content), "<plugin>/") {
			skill, _, _ := strings.Cut(rest, "/")
			uses[skill] = true
		}
	}
	if !uses["audit"] || !uses["close"] {
		t.Fatalf("skills that use <plugin>: %v, want audit and close among them", uses)
	}
	for path, f := range files {
		skill, ok := strings.CutPrefix(path, "skills/")
		if skill, ok2 := strings.CutSuffix(skill, "/SKILL.md"); ok && ok2 {
			want := 0
			if uses[skill] {
				want = 1
			}
			if got := strings.Count(string(f.Content), line); got != want {
				t.Errorf("%s says it %d times, want %d", path, got, want)
			}
		}
	}
}

// A shell command of a skill works once <plugin> is the folder of the plugin.
func TestTheWikiCommandOfACodexSkillRuns(t *testing.T) {
	skill := string(codexPlanned(t)["skills/close/SKILL.md"].Content)
	command := regexp.MustCompile("`(sh -c '[^`]*wiki-dir[^`]*)`").FindStringSubmatch(skill)
	if command == nil {
		t.Fatal("the skill close holds no command that reads the wiki folder")
	}
	plugin := filepath.Join(overlaytest.RepoRoot(t), filepath.FromSlash(plugingen.CodexDir))
	out, err := runShell(t.TempDir(), strings.ReplaceAll(command[1], "<plugin>", plugin))
	if err != nil || strings.TrimSpace(out) != "docs/trysm" {
		t.Errorf("%s = %q, %v, want docs/trysm", command[1], out, err)
	}
}

// The build mode of a project is in its AGENTS.md and wins over the user's (trysm-codex-12).
func TestTheCodexRulesReadTheBuildModeFromAgentsMd(t *testing.T) {
	rules := string(codexPlanned(t)["rules.md"].Content)
	const want = "Build mode is the line `Build mode: main` or `Build mode: builder` in `~/.codex/AGENTS.md` or the project's `AGENTS.md`; the project's line wins"
	if !strings.Contains(rules, want) {
		t.Errorf("rules.md does not say: %s", want)
	}
}

func runShell(dir, command string) (string, error) {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir}
	out, err := cmd.CombinedOutput()
	return string(out), err
}
