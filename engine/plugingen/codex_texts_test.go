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
	// Front matter keys of a skill that only Claude Code reads (U2b review 725dc7e35517-2/F1).
	regexp.MustCompile(`^(?:disable-model-invocation|argument-hint|background|allowed-tools|user-invocable):`),
}

// notShipped finds a reference to a skill, a part of a skill or a script. A rule with a group is judged by
// whether what the group names is shipped; a rule without one names what never is. The skills that are not
// shipped are those of the generator's lists (U2b review 725dc7e35517-2/F6).
func notShipped(t *testing.T) []*regexp.Regexp {
	t.Helper()
	left := slices.Clone(plugingen.LeftOutSkills)
	codex := shippedNames(contents(codexPlanned(t)))
	for path := range planned(t) {
		if rest, ok := strings.CutPrefix(path, "skills/"); ok {
			if skill, _, _ := strings.Cut(rest, "/"); !codex[skill] && !slices.Contains(left, skill) {
				left = append(left, skill)
			}
		}
	}
	slices.Sort(left)
	return []*regexp.Regexp{
		regexp.MustCompile(`\$trysm:([a-z][a-z-]*)`),
		regexp.MustCompile("(?i)\\bskills? `([a-z][a-z-]*)`"),
		regexp.MustCompile("(?i)\\bthe `([a-z][a-z-]*)` skill\\b"),
		regexp.MustCompile("`(" + strings.Join(left, "|") + ")`"),
		regexp.MustCompile(`([A-Za-z0-9_-]+/SKILL\.md)`),
		regexp.MustCompile(`\b([a-z][a-z0-9_-]*\.(?:sh|sed))\b`),
		// inception-pipeline is a skill that is in neither plugin and in no list of the generator.
		regexp.MustCompile(`(?i)permissions wizard|\b(?:setup|tools) (?:part|explorer)\b|answered dialogs|dialogs\.jsonl|inception-pipeline`),
	}
}

func contents(files map[string]plugingen.File) map[string]string {
	out := map[string]string{}
	for path, f := range files {
		out[path] = string(f.Content)
	}
	return out
}

// shippedNames are the skills and the files of texts, which a reference may name.
func shippedNames(texts map[string]string) map[string]bool {
	out := map[string]bool{}
	for path := range texts {
		out[filepath.Base(path)] = true
		if rest, ok := strings.CutPrefix(path, "skills/"); ok {
			skill, file, _ := strings.Cut(rest, "/")
			out[skill] = true
			if file == "SKILL.md" {
				out[skill+"/"+file] = true
			}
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
				for _, m := range matches(rule, line) {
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

// matches are the matches of rule in line, as FindAllStringSubmatchIndex gives them, but that the next one
// is looked for right after the group, so that two commands one space apart are both seen (U2b review
// 725dc7e35517-3/F6).
func matches(rule *regexp.Regexp, line string) [][]int {
	var out [][]int
	for from := 0; from < len(line); {
		m := rule.FindStringSubmatchIndex(line[from:])
		if m == nil {
			break
		}
		for i := range m {
			if m[i] >= 0 {
				m[i] += from
			}
		}
		out = append(out, m)
		next := m[1]
		if len(m) > 2 && m[3] >= 0 {
			next = m[3]
		}
		from = max(next, from+1)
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
	each("skills/audit/references/first-run.md", "the files of another tool, which adopting a project inventories", "`CLAUDE.md` and `.claude/rules/`", "`.claude/skills/` of another tool"),
	each("skills/suggest/references/steps.md", "the name of a field of the repository's issue form, which has none for Codex", "`Claude Code version`"),
)

const schema = "a description of a schema, which no agent follows"

var referencesAllowed = join(
	each("NOTICE", "the attribution says what was copied into the Claude Code plugin; it sends no agent there",
		"presets.sh", "startup-context.sh", "settings-write.sh", "dialog-table.sh", "import-dialogs.sh", "redact.sed"),
	each("skills/_shared/actuals-record.schema.json", schema, "inception-pipeline", "sdd-tasks/SKILL.md"),
	each("skills/_shared/entry-contract.schema.json", schema, "inception-pipeline"),
)

func TestTheCodexPluginNamesNothingOfClaudeCode(t *testing.T) {
	for _, problem := range findings(committedCodex(t), claudeNames, nil, namesAllowed) {
		t.Error(problem)
	}
}

func TestNoTextOfTheCodexPluginSendsTheAgentToWhatIsNotShipped(t *testing.T) {
	texts := committedCodex(t)
	for _, problem := range findings(texts, notShipped(t), shippedNames(texts), referencesAllowed) {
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
		"disable-model-invocation: true", `argument-hint: "[version]"`, "background: false", "allowed-tools: Read", "user-invocable: false",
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
	// The exception of one command does not hide the next one (U2b review 725dc7e35517-3/F6).
	two := findings(map[string]string{"a.md": "in /config /plugins now"}, claudeNames, nil, []exception{{"a.md", "/config", "why"}})
	if want := []string{`a.md:1: "/plugins"`}; !slices.Equal(two, want) {
		t.Errorf("two commands one space apart give %v, want %v", two, want)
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
	rules := notShipped(t)
	for _, bad := range []string{
		"$trysm:permissions", "the skill `update`", "the `deny` rules of `permissions`", "`presets`", "sh <plugin>/scripts/presets.sh",
		"with `settings-write.sh`", "redact.sed", "the permissions wizard", "the setup part", "the Tools part", "the answered dialogs",
		"load the `memory-plan` skill", "see `adhd-output`", "`chat-thread-analyzer`", "`trysm-plugin`", "see sdd-tasks/SKILL.md",
		"<plugin>/skills/_shared/SKILL.md", "since inception-pipeline 3.0.0",
	} {
		texts["a.md"] = bad
		if got := findings(texts, rules, shippedNames(texts), nil); len(got) == 0 {
			t.Errorf("%q gives no finding", bad)
		}
	}
	texts["a.md"] = "the `audit` skill, skills/audit/SKILL.md"
	if got := findings(texts, rules, shippedNames(texts), nil); len(got) != 0 {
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

// The table stops the generator, which says what to look at, when a source it needs changed in another way
// (U2b reviews e29cea2864c1-2/F2, 725dc7e35517-2/F4, -3/F7).
func TestCodexFilesFailsWhenASourceNoLongerFitsTheTable(t *testing.T) {
	edit := func(t *testing.T, root, rel string, change func(string) string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(rel))
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		changed := change(string(content))
		if changed == string(content) {
			t.Fatalf("%s: nothing changed", rel)
		}
		write(t, path, changed)
	}
	section := func(s string) string { return s + "\n## A section for every agent\n\nDo it.\n" }
	for name, c := range map[string]struct {
		change func(t *testing.T, root string)
		want   []string
	}{
		"a section added to a tail that is cut": {
			func(t *testing.T, root string) { edit(t, root, "skills/audit/references/steps.md", section) },
			[]string{"skills/audit/references/steps.md", "look at it again"},
		},
		"a step added to a tail that is cut": {
			func(t *testing.T, root string) { edit(t, root, "skills/audit-learning/references/steps.md", section) },
			[]string{"skills/audit-learning/references/steps.md", "look at it again"},
		},
		"a word that no source holds": {
			func(t *testing.T, root string) {
				dir := filepath.Join(root, "skills", "security-audit")
				entries, err := os.ReadDir(dir)
				if err != nil {
					t.Fatal(err)
				}
				for _, entry := range entries {
					path := filepath.Join(dir, entry.Name())
					if content, err := os.ReadFile(path); err == nil {
						write(t, path, strings.ReplaceAll(string(content), "subagent_type:", "kind:"))
					}
				}
			},
			[]string{`no skill and not rules.md holds the text "subagent_type:"`},
		},
		"a file of a passage that is gone": {
			func(t *testing.T, root string) {
				if err := os.Remove(filepath.Join(root, "skills", "role-chain", "references", "worktrees.md")); err != nil {
					t.Fatal(err)
				}
			},
			[]string{"skills/role-chain/references/worktrees.md is not a file of the plugin"},
		},
		"<plugin> in a folder with no SKILL.md": {
			func(t *testing.T, root string) {
				write(t, filepath.Join(root, "skills", "_shared", "extra.md"), "sh ${CLAUDE_PLUGIN_ROOT}/scripts/check-wiki.sh\n")
			},
			[]string{"skills/_shared/SKILL.md", "<plugin>"},
		},
		"<plugin> in a skill with no section": {
			func(t *testing.T, root string) {
				write(t, filepath.Join(root, "skills", "go-testing", "SKILL.md"), "sh ${CLAUDE_PLUGIN_ROOT}/scripts/check-wiki.sh\n")
			},
			[]string{"skills/go-testing/SKILL.md", "<plugin>"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			root, _ := repoWithAPlugin(t)
			c.change(t, root)

			_, err := plugingen.CodexFiles(root)

			for _, want := range c.want {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("CodexFiles = %v, want an error that says %q", err, want)
				}
			}
		})
	}
}

// Codex reads only the name, the description and the metadata of a skill, and takes from agents/openai.yaml
// that it is not to invoke one on its own (U2b review 725dc7e35517-2/F1). The list comes from the sources.
func TestACodexSkillHasNoClaudeCodeKeyAndSaysItIsNotInvokedImplicitly(t *testing.T) {
	const policy = "policy:\n  allow_implicit_invocation: false\n"
	claude, codex := planned(t), codexPlanned(t)
	manual := 0
	for path, f := range codex {
		skill, ok := strings.CutSuffix(path, "/SKILL.md")
		if !ok {
			continue
		}
		front, _, _ := strings.Cut(strings.TrimPrefix(string(f.Content), "---\n"), "\n---\n")
		for _, line := range strings.Split(front, "\n") {
			key, _, _ := strings.Cut(line, ":")
			if !strings.HasPrefix(line, " ") && !slices.Contains([]string{"name", "description", "license", "metadata"}, key) {
				t.Errorf("%s: front matter key %q", path, key)
			}
		}
		want := ""
		if strings.Contains(string(claude[path].Content), "\ndisable-model-invocation: true\n") {
			manual, want = manual+1, policy
		}
		if got := string(codex[skill+"/agents/openai.yaml"].Content); got != want {
			t.Errorf("%s/agents/openai.yaml = %q, want %q", skill, got, want)
		}
	}
	if manual == 0 {
		t.Fatal("no source has disable-model-invocation: true")
	}

	root, _ := repoWithAPlugin(t)
	source := filepath.Join(root, "skills", "go-testing", "SKILL.md")
	content, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	write(t, source, strings.Replace(string(content), "---\n", "---\ndisable-model-invocation: true\n", 1))
	files, err := plugingen.CodexFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(files, func(f plugingen.File) bool {
		return f.Path == "skills/go-testing/agents/openai.yaml" && string(f.Content) == policy
	}) {
		t.Error("a skill that gains the key gets no agents/openai.yaml")
	}
}

// Codex puts no bin/ of a plugin on the PATH (U2b reviews 9b54cd1cd348-2/F3, 725dc7e35517-3/F1).
func TestEachSkillThatRunsTheCommandSaysWhereItIs(t *testing.T) {
	const line = "`trysm` in a command is `<plugin>/bin/trysm`: Codex does not put it on the PATH."
	files := codexPlanned(t)
	runs := map[string]bool{}
	for path, f := range files {
		rest, ok := strings.CutPrefix(path, "skills/")
		if ok && regexp.MustCompile("(?m)(?:`|^)trysm [a-z-]").MatchString(strings.ReplaceAll(string(f.Content), line, "")) {
			skill, _, _ := strings.Cut(rest, "/")
			runs[skill] = true
		}
	}
	if !runs["sweeper"] || !runs["role-chain"] || !runs["skill-creator"] || runs["audit"] {
		t.Fatalf("skills that run the command: %v", runs)
	}
	for path, f := range files {
		skill, ok := strings.CutPrefix(path, "skills/")
		if skill, ok2 := strings.CutSuffix(skill, "/SKILL.md"); ok && ok2 {
			want := 0
			if runs[skill] {
				want = 1
			}
			if got := strings.Count(string(f.Content), line); got != want {
				t.Errorf("%s says it %d times, want %d", path, got, want)
			}
		}
	}
}

// What the reviews of U2b found wrong in single texts (U2b reviews 725dc7e35517-3/F4, 9b54cd1cd348-2/F1,
// e29cea2864c1-2/F3 to F7, -3/F6, 725dc7e35517-2/F5).
func TestTheTextsOfTheCodexPluginSayWhatHoldsInCodex(t *testing.T) {
	files := codexPlanned(t)
	for _, c := range []struct {
		path      string
		has, lack []string
	}{
		{"skills/audit/references/steps.md",
			[]string{"with `<plugin>` and `<wiki>` already replaced by their paths", "with its quote, file and line. The brief"},
			[]string{"the number or the limit"}},
		{"skills/suggest/references/steps.md",
			[]string{"put the text of `### Codex version` in its field `Claude Code version`, as `codex-cli <version>`"}, nil},
		{"skills/procedure-learning/SKILL.md",
			[]string{"With none pending, say so in one line and stop."},
			[]string{"say so in one line and hand over"}},
		{"skills/audit/SKILL.md",
			[]string{"such as `~/.codex/AGENTS.md`, is only reported, and changed only when the owner asks for it explicitly (one-audit-5)."},
			[]string{"checked and proposed for", "never changed"}},
		{"skills/audit/references/first-run.md",
			[]string{"`.agents/skills/`; the `.claude/skills/` of another tool;"}, nil},
		{"skills/audit-learning/references/steps.md",
			[]string{"its date, the dates of the decisions, and the decision to record, with its counts and cause.",
				"and names as the cause that nothing but a line of text holds it",
				"any line of an `AGENTS.md` or of a skill that already covers it"},
			[]string{"; and the decision", "lost to the plugin's rule before", "`AGENTS.md` files, or a skill"}},
		{"skills/procedure-learning/references/reading.md",
			[]string{"any line of an `AGENTS.md` or of a skill that already covers it"}, nil},
		{"skills/role-chain/SKILL.md",
			[]string{"read the skill `sweeper` at `<plugin>/skills/sweeper/SKILL.md` and follow it"},
			[]string{"load the `sweeper` skill"}},
	} {
		text := string(files[c.path].Content)
		for _, want := range c.has {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q", c.path, want)
			}
		}
		for _, gone := range c.lack {
			if strings.Contains(text, gone) {
				t.Errorf("%s says %q", c.path, gone)
			}
		}
	}
}

// rules.md is loaded with no folder of a skill to count from (U2b review 725dc7e35517-2/F3).
func TestRulesThatWriteThePluginFolderStopTheGenerator(t *testing.T) {
	err := plugingen.NotePluginFolder([]plugingen.File{{Path: "rules.md", Content: []byte("run <plugin>/scripts/check-wiki.sh")}})
	if err == nil || !strings.Contains(err.Error(), "rules.md writes <plugin>") {
		t.Errorf("err = %v, want one that says rules.md writes <plugin>", err)
	}
}

// A front matter the generator cannot read stops it, rather than shipping a skill that says something else in
// Codex than in Claude Code (U2b review, second fix round).
func TestCodexFilesFailsOnASkillWhoseFrontMatterItCannotRead(t *testing.T) {
	const skill = "skills/go-testing/SKILL.md"
	add := func(line string) func(string) string {
		return func(s string) string { return strings.Replace(s, "---\n", "---\n"+line+"\n", 1) }
	}
	for name, c := range map[string]struct {
		change func(string) string
		own    bool
		want   string
	}{
		"no front matter":          {change: func(s string) string { return strings.TrimPrefix(s, "---\n") }, want: skill},
		"front matter not closed":  {change: func(s string) string { return strings.Replace(s, "\n---\n", "\n", 1) }, want: skill},
		"a value with a comment":   {change: add("disable-model-invocation: true # x"), want: skill},
		"a value in capitals":      {change: add("disable-model-invocation: True"), want: skill},
		"a blank line":             {change: add(""), want: skill},
		"a line that is no key":    {change: add("# a comment"), want: skill},
		"a continuation of no key": {change: add("  more"), want: skill},
		"an openai.yaml of its own": {change: func(s string) string { return s }, own: true,
			want: "skills/go-testing/agents/openai.yaml"},
	} {
		t.Run(name, func(t *testing.T) {
			root, _ := repoWithAPlugin(t)
			source := filepath.Join(root, filepath.FromSlash(skill))
			content, err := os.ReadFile(source)
			if err != nil {
				t.Fatal(err)
			}
			write(t, source, c.change(string(content)))
			if c.own {
				write(t, filepath.Join(filepath.Dir(source), "agents", "openai.yaml"), "policy: {}\n")
			}

			_, err = plugingen.CodexFiles(root)

			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("CodexFiles = %v, want an error that names %s", err, c.want)
			}
		})
	}
}

// Spaces around the value do not change it, and false is what Codex does with no policy file.
func TestCodexFilesReadsTheValueOfDisableModelInvocation(t *testing.T) {
	for value, policy := range map[string]bool{"true ": true, "false": false} {
		t.Run(value, func(t *testing.T) {
			root, _ := repoWithAPlugin(t)
			source := filepath.Join(root, "skills", "go-testing", "SKILL.md")
			content, err := os.ReadFile(source)
			if err != nil {
				t.Fatal(err)
			}
			write(t, source, strings.Replace(string(content), "---\n", "---\ndisable-model-invocation: "+value+"\n", 1))

			files, err := plugingen.CodexFiles(root)
			if err != nil {
				t.Fatal(err)
			}

			got := slices.ContainsFunc(files, func(f plugingen.File) bool { return f.Path == "skills/go-testing/agents/openai.yaml" })
			if got != policy {
				t.Errorf("agents/openai.yaml written: %v, want %v", got, policy)
			}
		})
	}
}

// A word limited to one file says which one when it is not there.
func TestCodexFilesNamesTheFileOfAWordLimitedToIt(t *testing.T) {
	const rel = "skills/_shared/pre-sdd-contracts.md"
	root, _ := repoWithAPlugin(t)
	source := filepath.Join(root, filepath.FromSlash(rel))
	content, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	const kept = "`inception-pipeline` is not one of them"
	text := strings.ReplaceAll(string(content), kept, "\x00")
	text = strings.ReplaceAll(text, "inception-pipeline", "the pipeline")
	write(t, source, strings.ReplaceAll(text, "\x00", kept))

	_, err = plugingen.CodexFiles(root)

	want := rel + ` does not hold the text "inception-pipeline"`
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("CodexFiles = %v, want an error that says %q", err, want)
	}
}
