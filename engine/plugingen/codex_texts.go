package plugingen

// The texts of the plugin for Codex (trysm-codex-11, -12): those of the Claude Code plugin with what is of
// Claude Code replaced or cut. A passage that is not where the table says stops the generator, so that a
// reworded source never ships a Claude Code text unseen.

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// codexPassage replaces old, which the file at path holds exactly once, with new. With rest, everything
// from old to the end of the file is replaced.
type codexPassage struct {
	path, old, new string
	rest           bool
}

// codexWord replaces old everywhere in the skills and in rules.md; at least one of them holds it. The hooks
// are not among them: their scripts are changed by other units.
type codexWord struct{ old, new string }

// How Claude Code and Codex write the name of a skill, before its own.
const (
	slash  = "/" + brand.Name + ":"
	dollar = "$" + brand.Name + ":"
)

var codexWords []codexWord

const (
	codexAudit      = "skills/audit/SKILL.md"
	codexFirstRun   = "skills/audit/references/first-run.md"
	codexAuditSteps = "skills/audit/references/steps.md"
	codexLearning   = "skills/audit-learning/SKILL.md"
	codexLearnSteps = "skills/audit-learning/references/steps.md"
	codexCloseSteps = "skills/close/references/steps.md"
	codexDefine     = "skills/define/references/steps.md"
)

var codexPassages = []codexPassage{
	// The audit keeps the wiki part and the first run: one explorer (trysm-codex-11).
	{path: codexAudit, old: "description: Audit what sets up Claude in a project, on the owner's request. On its first run it adopts the project; then `auditor` agents read the wiki, the setup and the tools, and one table of findings follows. Argument: wiki, setup, or tools.\nargument-hint: \"[wiki|setup|tools]\"\n",
		new: "description: Audit a project's wiki, on the owner's request. On its first run it adopts the project; then an `auditor` agent reads the wiki, and one table of findings follows.\n"},
	{path: codexAudit, old: "before a release, when `close` suggests it, or after installing or removing a tool (agent-runs-skills-1).\n- The argument picks the parts (one-audit-9): `wiki`, `setup`, or `tools` runs that part alone, with one explorer; with no argument, run all three.\n",
		new: "before a release, or when `close` suggests it (agent-runs-skills-1).\n"},
	{path: codexAudit, old: "The explorers are read-only; the owner is asked only when all of them have ended.",
		new: "The explorer is read-only; the owner is asked only when it has ended."},
	{path: codexAudit, old: "such as a broken link, and, when the wiki part ran, write the line \"Last audit\" without asking.",
		new: "such as a broken link, and write the line \"Last audit\" without asking."},
	{path: codexAudit, old: "- The wiki part reports only contradictions:", new: "- The audit reports only contradictions:"},
	{path: codexAudit, old: " Skip style and wording. The setup part also reports the limits of the documentation that a piece passes, and proposals to load content on demand.",
		new: " Skip style and wording."},
	{path: codexAudit, old: "- Suggest; the owner decides. Turn off or remove no tool unless the owner says so.\n- What belongs to the project changes on the owner's yes, with Claude Code's own commands and settings. The level of a piece is the one `startup-context.sh` gives: the project's `MEMORY.md` belongs to the project, though it lives under `~/.claude/projects/`. What belongs to the user's level, such as `~/.claude/CLAUDE.md` or `~/.claude/skills/`, is checked and proposed for, and changed only when the owner asks for it explicitly (one-audit-5).\n- Say nothing of a tool that does not collide, and keep no list of tools in the wiki: Claude Code knows what is on.\n",
		new: "- Suggest; the owner decides.\n- What belongs to the project changes on the owner's yes. What belongs to the user's level, such as `~/.codex/AGENTS.md`, is checked and proposed for, and changed only when the owner asks for it explicitly (one-audit-5).\n"},
	{path: codexAudit, old: "- The check's result, the one table of findings (contradictions, definitions missing, limits passed, on-demand proposals, skills never used, memory orders, tools that collide, servers that do not connect, plugin behind, automatic update off), a note for each part that failed,",
		new: "- The check's result, the one table of findings (contradictions, definitions missing), a note when the explorer failed,"},
	{path: codexAudit, old: "\n- The table of categories from `/context` when the setup part ran; otherwise the advice to run `/context`.\n- A first run ends with the offer of the permissions wizard and the owner's answer.", new: ""},

	{path: codexFirstRun, old: "`CLAUDE.md`, nested ones too; `AGENTS.md`; `.claude/rules/` and `.claude/skills/`; records of decisions, such as `docs/adr/`; the rules or memory files of other coding tools.",
		new: "`AGENTS.md`, nested ones too; `.agents/skills/`; records of decisions, such as `docs/adr/`; the rules or memory files of other coding tools, such as `CLAUDE.md` and `.claude/rules/`."},
	{path: codexFirstRun, old: "`~/.claude/CLAUDE.md` and the auto memory index. Change nothing of the user's level; the project's auto memory changes on the owner's yes (one-audit-1, one-audit-5).",
		new: "`~/.codex/AGENTS.md`. Change nothing of the user's level (one-audit-1, one-audit-5)."},
	{path: codexFirstRun, old: "For `CLAUDE.md`, `AGENTS.md`, and `.claude/rules/`, show per file",
		new: "For each `AGENTS.md`, and each rules file of another tool whose rules move into one, show per file"},
	{path: codexFirstRun, old: "cut what Claude can derive", new: "cut what the agent can derive"},
	{path: codexFirstRun, old: "of `SKILL.md`: the explorers read the new wiki against the code, the setup, and the tools.",
		new: "of [steps.md](steps.md): the explorer reads the new wiki against the code."},

	{path: codexAuditSteps, old: "before any explorer. It writes files, so no explorer does it. After it, go on with step 2 for all three parts, whatever the argument, so that the adoption leaves the tools in order too (one-audit-11).",
		new: "before the explorer. It writes files, so the explorer does not do it. After it, go on with step 2."},
	{path: codexAuditSteps, old: "Launch the `auditor` agent for each part chosen (one-audit-8): with no argument, the three in ONE message (wiki, setup, tools); with an argument, only that one. Each brief names the part, copies its steps from the part below, and asks",
		new: "Launch the `auditor` agent once (one-audit-8). Its brief copies the steps of the explorer below and asks"},
	{path: codexAuditSteps, old: "Each brief also says: read the files of the part with", new: "The brief also says: read the files with"},
	{path: codexAuditSteps, old: " The brief of the setup explorer also asks it to return the table of `/context` verbatim, apart from the findings: it is not a finding. Wait until all of them have ended.",
		new: " Wait until it has ended."},
	{path: codexAuditSteps, old: "the explorers do not read decisions,", new: "the explorer does not read decisions,"},
	{path: codexAuditSteps, old: "When an explorer failed, say so, go on with the others' findings, and offer to run that part again.",
		new: "When the explorer failed, say so and offer to run it again."},
	{path: codexAuditSteps, old: "every finding: the part, the quote or quotes", new: "every finding: the quote or quotes"},
	{path: codexAuditSteps, old: " After the table, when the setup part ran, show its table of categories from `/context`; when the setup part did not run, or its `/context` failed, advise the owner to run `/context` (context-measure-1).", new: ""},
	{path: codexAuditSteps, old: "one at a time, as the part says.", new: "one at a time, as below."},
	{path: codexAuditSteps, old: "When the wiki part ran (no argument, `wiki`, or a first run), write in", new: "Write in"},
	{path: codexAuditSteps, old: "\n   On a first run, after writing the line \"Last audit\", offer the permissions wizard once with `AskUserQuestion`: run `" + slash + "permissions` now (recommended), or not. On a yes, follow the skill `permissions`. Later audits do not offer it: the first run happens only once, since it writes the \"Last audit\" line (permissions-wizard-4).", new: ""},
	{path: codexAuditSteps, old: "\n## Wiki part\n", new: "\n## The explorer and its findings\n"},
	{path: codexAuditSteps, old: "\n\n## Setup part\n", new: "\n", rest: true},

	// audit-learning reads the works only, and writes no permission rule (trysm-codex-11).
	{path: codexLearning, old: "across the project's works and in the dialogs the owner answered, such as", new: "across the project's works, such as"},
	{path: codexLearning, old: " The answered dialogs are the capture hook's file in the plugin's data folder, not the skill's: the skill writes nothing into it except through the import (dialog-learning-2).", new: ""},
	{path: codexLearning, old: " This does not apply to the dialogs, which repeat inside one work and across projects (dialog-learning-6).", new: ""},
	{path: codexLearning, old: "Step 3 and step 10 say what to propose instead, by what the line covers; a permission rule is written only on the owner's yes, with the exact rule shown in the question.",
		new: "Step 3 says what to record instead, by what the line covers."},
	{path: codexLearning, old: "\n- The lines of the dialogs hold the text of questions and answers of every project: they stay on the machine, and no step copies them into a repository (dialog-learning-6).", new: ""},
	{path: codexLearning, old: "\n- The table of the answered dialogs shown, and each proposal from them with the owner's answer and what was written.", new: ""},
	{path: codexLearning, old: "- The lines that did not hold, from the works and from the dialogs: the line, its file and date, the counts (the two decisions and their dates, or the questions by project with the first and last day), the cause, the owner's answer, and what was written (a permission rule and its file, or only a decision).",
		new: "- The lines that did not hold: the line, its file and date, the two decisions and their dates, the cause, the owner's answer, and the decision recorded."},
	{path: codexLearnSteps, old: "say so in one line and go on to step 7.", new: "say so in one line and stop."},
	{path: codexLearnSteps, old: "A rule in `CLAUDE.md`, or in `.claude/rules/<topic>.md` with `paths:` when it holds for one part of the code",
		new: "A rule in `AGENTS.md`, in the folder of that part of the code when it holds for one part of it"},
	{path: codexLearnSteps, old: "| A command or a path that a permission rule can match | An `ask` or `deny` rule in the project's `.claude/settings.json`, written with `settings-write.sh`, where the skill `permissions` writes them (permissions-wizard-3): `ask` when the line says to ask first or to take care, `deny` when it says never |",
		new: "| A command or a path that a permission rule could match | Nothing to write: a decision with the counts and the rule the line states |"},
	{path: codexLearnSteps, old: "the exact rule (such as `Bash(git push *--force*)`) and the file `.claude/settings.json` when it is a permission rule, or the decision to record, with its counts and cause, when nothing is written.",
		new: "and the decision to record, with its counts and cause."},
	{path: codexLearnSteps, old: " A permission rule is written only on the yes, with `sh \"${CLAUDE_PLUGIN_ROOT}/scripts/settings-write.sh\" rule \"$(git rev-parse --show-toplevel 2>/dev/null || pwd)/.claude/settings.json\" ask|deny RULE`, the rule exactly as shown in the question.", new: ""},
	{path: codexLearnSteps, old: "\n\n7. Read the answered dialogs", new: "\n", rest: true},
}

// codexTexts applies the table to files, whose contents it replaces. It names
// every passage and word that is not where the table says.
func codexTexts(files []File) error {
	at := map[string]int{}
	for i, f := range files {
		at[f.Path] = i
	}
	var problems []error
	// A passage is put back after the words, which so leave what it wrote alone.
	held := map[string][]string{}
	for _, p := range codexPassages {
		i, ok := at[p.path]
		if !ok {
			problems = append(problems, fmt.Errorf("%s is not a file of the plugin, for the text %q", p.path, p.old))
			continue
		}
		text := string(files[i].Content)
		if n := strings.Count(text, p.old); n != 1 {
			problems = append(problems, fmt.Errorf("%s holds %d times, not once, the text %q", p.path, n, p.old))
			continue
		}
		start := strings.Index(text, p.old)
		end := start + len(p.old)
		if p.rest {
			end = len(text)
		}
		mark := fmt.Sprintf("\x00%d\x00", len(held[p.path]))
		held[p.path] = append(held[p.path], mark, p.new)
		files[i].Content = []byte(text[:start] + mark + text[end:])
	}
	for _, w := range codexWords {
		found := false
		for i, f := range files {
			if f.Path != "rules.md" && !strings.HasPrefix(f.Path, "skills/") {
				continue
			}
			if bytes.Contains(f.Content, []byte(w.old)) {
				found = true
				files[i].Content = bytes.ReplaceAll(f.Content, []byte(w.old), []byte(w.new))
			}
		}
		if !found {
			problems = append(problems, fmt.Errorf("no skill and not rules.md holds the text %q", w.old))
		}
	}
	for path, pairs := range held {
		files[at[path]].Content = []byte(strings.NewReplacer(pairs...).Replace(string(files[at[path]].Content)))
	}
	if len(problems) > 0 {
		return fmt.Errorf("plugin: the table of texts for Codex does not fit its sources: %w", errors.Join(problems...))
	}
	return nil
}
