package plugingen

// The texts of the plugin for Codex (trysm-codex-11, -12): those of the Claude Code plugin with what is of
// Claude Code replaced or cut. A passage that is not where the table says stops the generator, so that a
// reworded source never ships a Claude Code text unseen.

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workspec"
)

// codexPassage replaces old, which the file at path holds exactly once, with new. With tail, everything
// from old to the end of the file is replaced, and tail is the SHA-256 of that: a section added there would
// otherwise be cut unseen (U2b review e29cea2864c1-2/F2).
type codexPassage struct {
	path, old, new, tail string
}

// codexWord replaces old everywhere in the skills, the agents and rules.md, or with path only in that file; at least
// one of them holds it. The hooks are not among them: their scripts are changed by other units.
type codexWord struct{ old, new, path string }

// agentList is the names of the agents, each written with join between the plugin's name and its own.
func agentList(join string) string {
	names := make([]string, len(Agents))
	for i, a := range Agents {
		names[i] = "`" + brand.Name + join + a + "`"
	}
	return strings.Join(names, ", ")
}

// pluginFolderNote goes into each SKILL.md whose skill writes <plugin>, since Codex replaces no variable in
// a skill (trysm-codex-12), or runs the command, which Codex does not put on the PATH as it does not with any
// bin/ of a plugin (U2b review 9b54cd1cd348-2/F3); commandNote is added to it for the latter.
const (
	pluginFolderNote = "\n`<plugin>` stands for the folder of the " + brand.Name + " plugin, two folders above the folder of this SKILL.md, whose path Codex gives; write that absolute path in its place in commands."
	commandNote      = " `" + brand.Name + "` in a command is `<plugin>/bin/" + brand.Name + "`: Codex does not put it on the PATH."
)

// codexDelivery is what hooks/ask.sh of Codex does with a delivery, in the place of the question of Claude
// Code, which a hook of Codex cannot ask (trysm-codex-15). Its @FORMS@ are CodexRuleForms.
//
//go:embed codex-ask.sh
var codexDelivery string

// ruleForms writes CodexRuleForms with each form between two quotes, and join between them.
func ruleForms(quote, join string) string {
	forms := make([]string, len(CodexRuleForms))
	for i, form := range CodexRuleForms {
		forms[i] = quote + strings.Join(form, " ") + quote
	}
	return strings.Join(forms, join)
}

// runsCommand finds the command in code, at the start of a span or of a line.
var runsCommand = regexp.MustCompile("(?m)(?:`|^)" + brand.Name + " [a-z-]")

// How Claude Code and Codex write the name of a skill, before its own.
const (
	slash  = "/" + brand.Name + ":"
	dollar = "$" + brand.Name + ":"
)

var codexWords = []codexWord{
	// Codex has no tool that asks and waits, so the skills ask in text.
	{old: "Ask it with `AskUserQuestion` when available, one question per dialog, recommended option first; ask in text a question that has no options to offer. Its `header` is the question's type, one of",
		new: "Ask it in text, in your reply, with its options numbered and the recommended one first; ask with no options a question that has none to offer. Start the question with its type, one of"},
	{old: "ask with `AskUserQuestion` whether", new: "ask whether"},
	{old: "`~/.claude/CLAUDE.md`", new: "`~/.codex/AGENTS.md`"},
	{old: "`CLAUDE.md`, `.claude/rules/`", new: "`AGENTS.md` files"},
	{old: "`CLAUDE.md` or `.claude/rules/`", new: "`AGENTS.md`"},
	{old: "`CLAUDE.md`", new: "`AGENTS.md`"},
	{old: slash, new: dollar},
	{old: agentList(":") + " here. Launch those, not an agent of the same name from another plugin.",
		new: agentList("-") + " here. Launch those, not another agent of the same role."},
	{old: "${CLAUDE_PLUGIN_ROOT}", new: "<plugin>"},
	// The security audit's headings name a role of its own, under the name of a parameter of Claude Code.
	{old: "subagent_type:", new: "agent role:"},
	// inception-pipeline is a skill of neither plugin; the schemas, which no agent follows, keep its name.
	{path: codexContracts, old: "`inception-pipeline`", new: "the inception pipeline"},
	{path: codexContracts, old: "inception-pipeline", new: "the inception pipeline"},
}

const (
	codexAudit      = "skills/audit/SKILL.md"
	codexFirstRun   = "skills/audit/references/first-run.md"
	codexAuditSteps = "skills/audit/references/steps.md"
	codexLearning   = "skills/audit-learning/SKILL.md"
	codexLearnSteps = "skills/audit-learning/references/steps.md"
	codexCloseSteps = "skills/close/references/steps.md"
	codexDefine     = "skills/define/references/steps.md"
	codexProcedure  = "skills/procedure-learning/SKILL.md"
	codexReading    = "skills/procedure-learning/references/reading.md"
	codexContracts  = "skills/_shared/pre-sdd-contracts.md"
	codexAsk        = "hooks/ask.sh"
	codexAuditor    = "agents/auditor.md"
	codexBuilder    = "agents/builder.md"
	codexReviewer   = "agents/reviewer.md"
	codexVerifier   = "agents/verifier.md"
)

// codexBuilderStop asks of a brief what the guard does (engine/workspec, ParseCitation, documentShape and
// Decide), also to fix ledger ids, for which the guard has no other case.
const codexBuilderStop = "Your brief needs exactly one line `" + workspec.SpecLine + "`: the path, which may be absolute, ends so, with `<wiki>` `" +
	brand.OldWikiDir + "` or `" + brand.WikiDir + "`, the folder of the project's wiki, and more units may follow, each after `, `. Each unit " +
	"cited must be exactly one row of the `## Units` table of that spec. Otherwise do no work: change nothing and return the envelope with " +
	"status `blocked`, saying that the brief needs that line. A launch that fixes confirmed ledger ids needs it too."

var codexPassages = []codexPassage{
	{path: "rules.md", old: "in `~/.claude/CLAUDE.md` and a project's own rules, in its `CLAUDE.md` or `.claude/rules/`, add to these and win over them; the hooks that ask before heavy actions ask anyway.",
		new: "in `~/.codex/AGENTS.md` and a project's own rules, in its `AGENTS.md` files, add to these and win over them; they never lift the question before a heavy action."},
	// A hook of Codex cannot ask, and no permission rule of Codex is written by the plugin.
	{path: "rules.md", old: "The hook `ask` asks before a push, pull request, merge, or release, also through `gh api`; the `deny` rules of `permissions` keep secrets; R24 covers another machine.",
		new: "Ask before a push, pull request, merge, or release, also through `gh api`, and run it as a plain command, so that Codex's command rules and " + brand.Name + "'s hook can see it; R24 covers another machine."},
	{path: "rules.md", old: "in `~/.claude/CLAUDE.md` or `CLAUDE.local.md`; the local line wins,",
		new: "in `~/.codex/AGENTS.md` or the project's `AGENTS.md`; the project's line wins,"},
	{path: "rules.md", old: "for the project's `CLAUDE.md`, `.claude/rules/`, or a skill,",
		new: "for the project's `AGENTS.md`, an `AGENTS.md` in the folder of that part of the code, or a skill,"},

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
		new: "- Suggest; the owner decides.\n- What belongs to the project changes on the owner's yes. What belongs to the user's level, such as `~/.codex/AGENTS.md`, is only reported, and changed only when the owner asks for it explicitly (one-audit-5).\n"},
	{path: codexAudit, old: "- The check's result, the one table of findings (contradictions, definitions missing, limits passed, on-demand proposals, skills never used, memory orders, tools that collide, servers that do not connect, plugin behind, automatic update off), a note for each part that failed,",
		new: "- The check's result, the one table of findings (contradictions, definitions missing), a note when the explorer failed,"},
	{path: codexAudit, old: "\n- The table of categories from `/context` when the setup part ran; otherwise the advice to run `/context`.\n- A first run ends with the offer of the permissions wizard and the owner's answer.", new: ""},

	{path: codexFirstRun, old: "`CLAUDE.md`, nested ones too; `AGENTS.md`; `.claude/rules/` and `.claude/skills/`; records of decisions, such as `docs/adr/`; the rules or memory files of other coding tools.",
		new: "`AGENTS.md`, nested ones too; `.agents/skills/`; the `.claude/skills/` of another tool; records of decisions, such as `docs/adr/`; the rules or memory files of other coding tools, such as `CLAUDE.md` and `.claude/rules/`."},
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
		new: "Launch the `auditor` agent once (one-audit-8). Its brief copies the steps of the explorer below, with `<plugin>` and `<wiki>` already replaced by their paths, and asks"},
	{path: codexAuditSteps, old: "file and line, and the number or the limit.", new: "file and line."},
	{path: codexAuditSteps, old: "Each brief also says: read the files of the part with", new: "The brief also says: read the files with"},
	{path: codexAuditSteps, old: " The brief of the setup explorer also asks it to return the table of `/context` verbatim, apart from the findings: it is not a finding. Wait until all of them have ended.",
		new: " Wait until it has ended."},
	{path: codexAuditSteps, old: "the explorers do not read decisions,", new: "the explorer does not read decisions,"},
	{path: codexAuditSteps, old: "When an explorer failed, say so, go on with the others' findings, and offer to run that part again.",
		new: "When the explorer failed, say so and offer to run it again."},
	{path: codexAuditSteps, old: "every finding: the part, the quote or quotes with file and line, the number or the limit,", new: "every finding: the quote or quotes with file and line,"},
	{path: codexAuditSteps, old: " After the table, when the setup part ran, show its table of categories from `/context`; when the setup part did not run, or its `/context` failed, advise the owner to run `/context` (context-measure-1).", new: ""},
	{path: codexAuditSteps, old: "one at a time, as the part says.", new: "one at a time, as below."},
	{path: codexAuditSteps, old: "When the wiki part ran (no argument, `wiki`, or a first run), write in", new: "Write in"},
	{path: codexAuditSteps, old: "\n   On a first run, after writing the line \"Last audit\", offer the permissions wizard once with `AskUserQuestion`: run `" + slash + "permissions` now (recommended), or not. On a yes, follow the skill `permissions`. Later audits do not offer it: the first run happens only once, since it writes the \"Last audit\" line (permissions-wizard-4).", new: ""},
	{path: codexAuditSteps, old: "\n## Wiki part\n", new: "\n## The explorer and its findings\n"},
	{path: codexAuditSteps, old: "\n\n## Setup part\n", new: "\n",
		tail: "578b17a1fc4dfd32839069df03f0259e8645261dd1c55aaee343486dd44f0947"},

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
	{path: codexLearnSteps, old: "any line of `CLAUDE.md`, `.claude/rules/`, or a skill", new: "any line of an `AGENTS.md` or of a skill"},
	{path: codexLearnSteps, old: ", since a line of `CLAUDE.md` lost to the plugin's rule before (clean-sessions-switch-1)", new: ""},
	{path: codexLearnSteps, old: "say so in one line and go on to step 7.", new: "say so in one line and stop."},
	{path: codexLearnSteps, old: "A rule in `CLAUDE.md`, or in `.claude/rules/<topic>.md` with `paths:` when it holds for one part of the code",
		new: "A rule in `AGENTS.md`, in the folder of that part of the code when it holds for one part of it"},
	{path: codexLearnSteps, old: "| A command or a path that a permission rule can match | An `ask` or `deny` rule in the project's `.claude/settings.json`, written with `settings-write.sh`, where the skill `permissions` writes them (permissions-wizard-3): `ask` when the line says to ask first or to take care, `deny` when it says never |",
		new: "| A command or a path that a permission rule could match | Nothing to write: a decision with the counts that quotes the line and names as the cause that nothing but a line of text holds it |"},
	{path: codexLearnSteps, old: "its date, and the dates of the decisions; the exact rule (such as `Bash(git push *--force*)`) and the file `.claude/settings.json` when it is a permission rule, or the decision to record, with its counts and cause, when nothing is written.",
		new: "its date, the dates of the decisions, and the decision to record, with its counts and cause."},
	{path: codexLearnSteps, old: " A permission rule is written only on the yes, with `sh \"${CLAUDE_PLUGIN_ROOT}/scripts/settings-write.sh\" rule \"$(git rev-parse --show-toplevel 2>/dev/null || pwd)/.claude/settings.json\" ask|deny RULE`, the rule exactly as shown in the question.", new: ""},
	{path: codexLearnSteps, old: "\n\n7. Read the answered dialogs", new: "\n",
		tail: "c49cbb4887234677d5333682680c3d45d380053845fa2d427bbf1a64252433e3"},

	// audit-learning stops when no work is pending, so handing over to it would only repeat that.
	{path: codexProcedure, old: "say so in one line and hand over to `audit-learning`.", new: "say so in one line and stop."},

	{path: codexCloseSteps, old: "over quoted paths that Glob or an earlier result listed; if its output is cut or it ends with an error, read what it did not print with the Read tool. Send independent calls in ONE message (several tool calls in one turn).",
		new: "over quoted paths that an earlier result listed; if its output is cut or it ends with an error, print the rest with another command. Send independent calls in ONE message (several tool calls in one turn)."},
	{path: codexCloseSteps, old: ", with the Bash tool's `timeout` at 600000, its limit of 10 minutes", new: ""},
	{path: codexCloseSteps, old: "When the call stops before the checks end there is no `exit=` line: run the same command again in the background, with `run_in_background` set, which keeps it running until the command ends, and read its output when the session is told it ended.",
		new: "When the shell tool answers before the checks end there is no `exit=` line yet: wait on the same running command, not on a new one, until it prints it."},
	{path: codexCloseSteps, old: "in the scratchpad and give", new: "in a temporary folder and give"},
	{path: codexCloseSteps, old: "the project rules to check, since it does not read CLAUDE.md.", new: "the project rules to check."},
	{path: codexCloseSteps, old: "each finding Claude should have known", new: "each finding the agent should have known"},
	{path: codexCloseSteps, old: "- `.claude/rules/<topic>.md` with `paths:`, for one part of the code;",
		new: "- an `AGENTS.md` in the folder of that part of the code, for one part of it;"},
	{path: codexCloseSteps, old: "Ask with one `AskUserQuestion` dialog whether", new: "Ask with one question whether"},

	{path: "skills/define/SKILL.md", old: "architecture that Claude can read.", new: "architecture that the agent can read."},
	{path: codexDefine, old: " (it does not read CLAUDE.md, hence the rules)", new: ""},
	{path: codexDefine, old: "the line `Build mode:` of `CLAUDE.local.md`, else the one of `~/.claude/CLAUDE.md` (build-mode-2).",
		new: "the line `Build mode:` of the project's `AGENTS.md`, else the one of `~/.codex/AGENTS.md` (build-mode-2)."},
	{path: codexDefine, old: "ask once, in one dialog (header `Setup`), the mode (`main` or `builder`) and where to write it (`~/.claude/CLAUDE.md` for every project, or `CLAUDE.local.md` for this one)",
		new: "ask once, in one question (type `Setup`), the mode (`main` or `builder`) and where to write it (`~/.codex/AGENTS.md` for every project, or the project's `AGENTS.md` for this one)"},
	{path: codexDefine, old: "ask once, in one dialog (header `Setup`), whether to switch", new: "ask once, in one question (type `Setup`), whether to switch"},
	{path: codexDefine, old: "in the project's `CLAUDE.local.md`, replacing any `Build mode:` line already there, never in `~/.claude/CLAUDE.md`",
		new: "in the project's `AGENTS.md`, replacing any `Build mode:` line already there, never in `~/.codex/AGENTS.md`"},
	{path: codexDefine, old: "`/clear`, `/model sonnet`, and build", new: "`/clear`, `/model` to choose a cheaper model, and build"},

	{path: "skills/judgment-day/SKILL.md", old: "judge A on the agent file's model (`opus`), judge B on a different per-launch `model` (`sonnet`),",
		new: "judge A on the agent's own model, judge B on another model that the launch offers,"},
	{path: "skills/judgment-day/references/prompts-and-formats.md", old: "from its CLAUDE.md and .claude/rules/; the judge does not read CLAUDE.md",
		new: "from its AGENTS.md files"},
	{path: codexReading, old: "any line of `CLAUDE.md`, `.claude/rules/` or a skill", new: "any line of an `AGENTS.md` or of a skill"},
	{path: codexReading, old: "Grep the folder that holds those works for each subject and kept hint, and search `CLAUDE.md`, `.claude/rules/`, `skills/` and `.claude/skills/`",
		new: "Search the folder that holds those works for each subject and kept hint, and search every `AGENTS.md` of the project, `skills/` and `.agents/skills/`"},
	{path: "skills/release/SKILL.md", old: "Take the version from `$ARGUMENTS`,", new: "Take the version from the owner's request,"},
	{path: "skills/role-chain/SKILL.md", old: "; neither reads CLAUDE.md.", new: "."},
	// Codex lists no skill that it may not invoke, so the agent reads this one by its path.
	{path: "skills/role-chain/SKILL.md", old: "load the `sweeper` skill.", new: "read the skill `sweeper` at `<plugin>/skills/sweeper/SKILL.md` and follow it."},
	// The models of Claude, and the table the generator of this repository reads them from.
	{path: "skills/role-chain/references/models.md", old: " Claude alias `opus`.", new: ""},
	{path: "skills/role-chain/references/models.md", old: " Claude alias `sonnet`.", new: ""},
	{path: "skills/role-chain/references/models.md", old: " Claude alias `haiku`.", new: ""},
	{path: "skills/role-chain/references/models.md", old: "\n\n## Tier table\n", new: "\n",
		tail: "39d22366468aa54d4923e6b2e9e1d9cc1141cb8213fc5e0844658e4174f5aa76"},
	{path: "skills/role-chain/references/worktrees.md", old: "or the scratchpad;", new: "or a temporary folder;"},
	{path: "skills/security-audit/SKILL.md", old: "The only adaptation: the upstream\n`SKILL.md` body moved, byte for byte, to `WORKFLOW.md`,",
		new: "Two adaptations: the headings of this copy say `agent role`, and the upstream\n`SKILL.md` body moved to `WORKFLOW.md`,"},
	{path: "skills/suggest/SKILL.md", old: "Ask with `AskUserQuestion` when available, one question at a time, with the `header` word `Clarify` (copied as it is, no recommended option) for a missing fact and `Delivery` for the send;",
		new: "Ask in text, one question at a time, starting with the type word `Clarify` (copied as it is, no recommended option) for a missing fact and `Delivery` for the send;"},
	{path: "skills/suggest/references/steps.md", old: "/.claude-plugin/plugin.json", new: "/.codex-plugin/plugin.json"},
	{path: "skills/suggest/references/steps.md", old: "`### Claude Code version` (`claude --version`)", new: "`### Codex version` (`codex --version`)"},
	// The repository's form has no field for Codex.
	{path: "skills/suggest/references/steps.md", old: "into the form's field of the same name.", new: "into the form's field of the same name; the form has no field for Codex, so put the text of `### Codex version` in its field `Claude Code version`, as `codex-cli <version>`."},
	{path: "skills/_shared/anti-generic-design.md", old: "matches `subagent_type` against the", new: "matches the name of the launched agent against the"},
	{path: "skills/_shared/minimalism-contract.md", old: "(the PreToolUse `Agent` hook)", new: "(the PreToolUse hook on the launch of an agent)"},

	{path: "bin/" + brand.Name, old: ", which Claude Code puts on the PATH of its Bash tool. It runs\n# the engine", new: ". It runs\n# the engine"},
	{path: "bin/" + brand.Name, old: "<config>/plugins/cache/", new: "<CODEX_HOME>/plugins/cache/"},
	// Codex sets no variable for the folder a session started in; the input of a hook always has "cwd".
	{path: "hooks/lib.sh", old: "# project_dir: the folder the session works in. The input's \"cwd\" follows\n# Claude, while CLAUDE_PROJECT_DIR keeps the folder the session started in after\n# /cd (session-cwd-1), so it is used only when \"cwd\" is missing or no folder.\n",
		new: "# project_dir: the folder the session works in: the input's \"cwd\", and the hook's\n# own, which is the session's, when \"cwd\" is missing or no folder.\n"},
	{path: "hooks/lib.sh", old: "folder=${CLAUDE_PROJECT_DIR:-.}", new: "folder=."},
	{path: "hooks/lib.sh", old: "comments, command substitutions, whose commands it reads too, and heredocs,\n# whose body it drops unless a shell reads it. It looks through the wrappers\n# Claude Code drops before matching a rule (permissions.md): timeout, time,\n# nice, nohup, stdbuf, command, builtin, noglob, and xargs; through env and\n# sudo; and into the command a shell runs, as in bash -c \"git push\". The \"if\" filters of hooks.json are best-effort:\n# Claude Code runs a hook for any command holding $(), backticks, or $VAR, so\n# each hook checks the command itself.\n",
		new: "comments, command substitutions, whose commands it reads too, and heredocs,\n# whose body it drops unless a shell reads it. It looks through the wrappers\n# that run the command they are given: timeout, time, nice, nohup, stdbuf,\n# command, builtin, noglob, and xargs; through env and sudo; and into the command\n# a shell runs, as in bash -c \"git push\". Codex runs a hook on every shell\n# command, so each hook checks the command itself.\n"},
	{path: "hooks/commit-check.sh", old: "# PreToolUse: for a git commit (an \"if\" filter of hooks.json matched, and the\n# command itself commits).\n", new: "# PreToolUse: for a git commit, a command that itself commits.\n"},
	{path: "hooks/commit-check.sh", old: "as Claude often writes it", new: "as an agent often writes it"},
	// A hook of Codex cannot ask: it denies, but for a plain delivery Codex asks for (trysm-codex-15).
	{path: codexAsk, old: "# PreToolUse: asks before delivery (R14): a push, a pull request created or\n# merged, a release created, edited, deleted, or uploaded to, and a gh api call\n# that writes to an endpoint of pull requests, merges, or releases, or that\n# holds a GraphQL mutation (ask-gh-api-1). The \"if\" filters of hooks.json also\n# let through commands that hold $(), backticks, or $VAR, so this hook asks only\n# when the command itself delivers. When it cannot read the command, such as\n# when awk fails, it asks too (basics-23).\n# shellcheck disable=SC1091,SC2034 # lib.sh is sourced at run time and reads $command.\n",
		new: "# PreToolUse: before delivery (R14): a push, a pull request created or merged, a\n# release created, edited, deleted, or uploaded to, and a gh api call that writes\n# to an endpoint of pull requests, merges, or releases, or that holds a GraphQL\n# mutation (ask-gh-api-1). A hook of Codex cannot ask, so it denies what\n# delivers, or what it cannot read (basics-23), and says nothing only of a plain\n# command whose deliveries each have a command rule, which makes Codex ask, in a\n# session that read the rules and can ask (" + brand.Name + "-codex-15). When it cannot read\n# its input, such as when awk fails, it blocks the call with status 2.\n# shellcheck disable=SC1091,SC2034,SC2154 # lib.sh is sourced at run time, sets $input and reads $command.\n"},
	{path: codexAsk, old: "command=$(field command)\nreason='R14: push, pull requests, merges, and releases are the owner'\"'\"'s decisions. Confirm this one.'\n",
		new: "command=$(field command) || command=\n[ -n \"$command\" ] || { echo '" + brand.Name + ": the hook could not read a command in its input, so this call is blocked.' >&2; exit 2; }\n"},
	{path: codexAsk, old: "found=1\nfor words in 'git push' 'gh pr create' 'gh pr merge' 'gh release create' 'gh release edit' \\\n  'gh release delete' 'gh release delete-asset' 'gh release upload'; do\n",
		new: "# delivers: succeeds when $command delivers; 1 when it does not; else it cannot be read.\ndelivers() {\nfound=1\nfor words in " + ruleForms("'", " ") + "; do\n"},
	{path: codexAsk, old: "[ \"$found\" -eq 1 ] && exit 0\n", new: "  return \"$found\"\n}\n" + strings.Replace(codexDelivery, "@FORMS@", ruleForms("", "|"), 1),
		tail: "dddff96c585d72c9f6f8deeceeab606f97f0e8ea559b7610c8016ab9376b683d"},
	// Codex drops the stderr of a hook that fails, and shows the systemMessage of one that ends well.
	{path: "hooks/fetch-engine.sh",
		old: "# Exit 2 makes Claude Code show the message to the user; the session goes on.\nfail() {\n\tif [ -x \"$engine\" ]; then\n\t\techo \"" + brand.Name + ": $1; the engine that was there stays\" >&2\n\telse\n\t\techo \"" + brand.Name + ": $1; without the engine the hooks of " + brand.Name + " that run it do nothing\" >&2\n\tfi\n\texit 2\n}\n",
		new: "# Codex shows the user nothing that a hook which fails wrote, and shows the systemMessage of one that ends\n# well, so the failure is said there and the session goes on.\nfail() {\n\tif [ -x \"$engine\" ]; then\n\t\tmessage=\"" + brand.Name + ": $1; the engine that was there stays\"\n\telse\n\t\tmessage=\"" + brand.Name + ": $1; without the engine the hooks of " + brand.Name + " that run it do nothing\"\n\tfi\n\t# The paths and addresses of a message are written as a JSON string takes them.\n\tprintf '{\"systemMessage\":\"%s\"}\\n' \"$(printf '%s' \"$message\" | tr '[:cntrl:]' ' ' | sed 's/[\\\\\"]/\\\\&/g')\"\n\texit 0\n}\n"},
	{path: "hooks/adopt.sh", old: "recommends " + slash + "audit while", new: "recommends " + dollar + "audit while"},
	{path: "hooks/adopt.sh", old: "# for Claude.", new: "# for the agent."},
	{path: "hooks/adopt.sh", old: "run " + slash + "audit to adopt this project, or " + slash + "define to start", new: "run " + dollar + "audit to adopt this project, or " + dollar + "define to start"},
	{path: "hooks/adopt.sh", old: "has no audit yet: run " + slash + "audit.", new: "has no audit yet: run " + dollar + "audit."},
	{path: codexContracts, old: "`inception-pipeline` is not one of them", new: "The inception pipeline is not one of them"},

	// The auditor reads the wiki only (trysm-codex-11), with the shell, which is how Codex reads.
	{path: codexAuditor, old: "of one part of the audit (wiki, setup, or tools). Use it from the skill `audit`, to read one part of what sets up Claude in a project and return",
		new: "of a project's wiki for the audit. Use it from the skill `audit`, to check the wiki against the code and return"},
	{path: codexAuditor, old: "You explore one part of the audit. The brief names the part (wiki, setup, or tools), the steps to follow, and the format of the findings.",
		new: "You explore the wiki for the audit. The brief gives the steps to follow and the format of the findings."},
	{path: codexAuditor, old: "Read the files of your part with ONE command", new: "Read the files with ONE command"},
	{path: codexAuditor, old: "read the whole part before you check anything. List files with the Glob tool and give the command only quoted paths that Glob or an earlier result listed",
		new: "read them all before you check anything. List the files with a command first, since the brief gives patterns such as `<wiki>/*.md` and not their paths, and give the command that reads only quoted paths that an earlier result listed"},
	{path: codexAuditor, old: "read what it did not print with the Read tool. Check statements against the code with one Grep tool call of several",
		new: "print the rest with another command. Check statements against the code with one search command of several"},
	{path: codexAuditor, old: "such as a limit passed, a definition missing, or a server that does not connect, gives its quote with file and line, and the number or the limit.",
		new: "such as a definition missing, gives its quote with file and line."},

	// The guard cannot read an encrypted launch, so the builder holds itself to the line (trysm-codex-8); and
	// Codex loads no skill for an agent.
	{path: codexBuilder, old: "Do the work yourself; never launch sub-agents.\n",
		new: "Do the work yourself; never launch sub-agents.\n" + codexBuilderStop + "\n"},
	{path: codexBuilder, old: "Follow the `test-first` skill and report", new: "Before your first change, read the skill `" + dollar + "test-first` and follow it. Report"},

	// Nothing keeps AGENTS.md from an agent of Codex, and the reviewer reads with the shell (trysm-codex-21).
	{path: codexReviewer, old: ", since it does not read CLAUDE.md)", new: ")"},
	{path: codexReviewer, old: ", since you do not read CLAUDE.md.", new: "."},
	{path: codexReviewer, old: "Never edit, run, or delegate.", new: "Never edit or delegate, and run only commands that read."},
	{path: codexVerifier, old: ", since it does not read CLAUDE.md)", new: ")"},
	// The guard of Codex cannot read an encrypted launch, and lets it go on (trysm-codex-8).
	{path: "hooks/builder-mode.md", old: "launch the agent `" + brand.Name + ":builder`, not the `builder` of another plugin:", new: "launch the agent `" + brand.Name + "-builder`, not another `builder`:"},
	{path: "hooks/builder-mode.md", old: "which denies a launch whose prompt lacks", new: "which denies a launch whose message it can read and that lacks"},
}

// codexTexts applies the table to files, whose contents it replaces, and adds the note on <plugin>. It names
// every passage and word that is not where the table says, and every tail that is not the one that was cut.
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
		if p.tail != "" {
			end = len(text)
			if sum := fmt.Sprintf("%x", sha256.Sum256([]byte(text[start:]))); sum != p.tail {
				problems = append(problems, fmt.Errorf("%s: what is cut from %q to the end changed: look at it again, then write its SHA-256 %s in the table", p.path, p.old, sum))
			}
		}
		mark := fmt.Sprintf("\x00%d\x00", len(held[p.path]))
		held[p.path] = append(held[p.path], mark, p.new)
		files[i].Content = []byte(text[:start] + mark + text[end:])
	}
	for _, w := range codexWords {
		found := false
		for i, f := range files {
			if f.Path != "rules.md" && !strings.HasPrefix(f.Path, "skills/") && !strings.HasPrefix(f.Path, "agents/") || w.path != "" && f.Path != w.path {
				continue
			}
			if bytes.Contains(f.Content, []byte(w.old)) {
				found = true
				files[i].Content = bytes.ReplaceAll(f.Content, []byte(w.old), []byte(w.new))
			}
		}
		switch {
		case found:
		case w.path != "":
			problems = append(problems, fmt.Errorf("%s does not hold the text %q", w.path, w.old))
		default:
			problems = append(problems, fmt.Errorf("no skill, no agent and not rules.md holds the text %q", w.old))
		}
	}
	for path, pairs := range held {
		files[at[path]].Content = []byte(strings.NewReplacer(pairs...).Replace(string(files[at[path]].Content)))
	}
	if len(problems) > 0 {
		return fmt.Errorf("plugin: the table of texts for Codex does not fit its sources: %w", errors.Join(problems...))
	}
	return notePluginFolder(files, at)
}

// notePluginFolder puts the note before the first section of each skill that needs it. It is an error when
// <plugin> is written where no note can explain it (U2b review 725dc7e35517-3/F5); a shared folder that only
// names the command has no SKILL.md and gets none.
func notePluginFolder(files []File, at map[string]int) error {
	folder, command := map[string]bool{}, map[string]bool{}
	var problems []error
	for _, f := range files {
		placeholder := bytes.Contains(f.Content, []byte("<plugin>/"))
		if f.Path == "rules.md" && placeholder {
			problems = append(problems, fmt.Errorf("%s writes <plugin>, and no note there says what it is", f.Path))
		}
		rest, ok := strings.CutPrefix(f.Path, "skills/")
		if !ok {
			continue
		}
		skill, _, _ := strings.Cut(rest, "/")
		if placeholder {
			folder[skill] = true
		}
		if runsCommand.Match(f.Content) {
			command[skill] = true
		}
	}
	noted := maps.Clone(folder)
	for skill := range command {
		if _, ok := at["skills/"+skill+"/SKILL.md"]; ok {
			noted[skill] = true
		}
	}
	skills := make([]string, 0, len(noted))
	for skill := range noted {
		skills = append(skills, skill)
	}
	slices.Sort(skills)
	for _, skill := range skills {
		path := "skills/" + skill + "/SKILL.md"
		i, ok := at[path]
		if !ok || !bytes.Contains(files[i].Content, []byte("\n## ")) {
			problems = append(problems, fmt.Errorf("%s is missing or has no section, for the note on <plugin>", path))
			continue
		}
		note := pluginFolderNote
		if command[skill] {
			note += commandNote
		}
		files[i].Content = bytes.Replace(files[i].Content, []byte("\n## "), []byte(note+"\n\n## "), 1)
	}
	return errors.Join(problems...)
}

// codexKeys are the front matter keys of a skill that the plugin for Codex keeps: those Codex reads, and the
// license. Every other is Claude Code's.
var codexKeys = []string{"name", "description", "license", "metadata"}

// manualOnly is how a skill that Codex may not invoke on its own says so (U2b review 725dc7e35517-2/F1).
const manualOnly = "policy:\n  allow_implicit_invocation: false\n"

// frontMatterKey is a line that starts a key, as against a line that continues one.
var frontMatterKey = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_-]*):(.*)$`)

// codexFrontMatter cuts from each SKILL.md the keys Codex does not keep, and returns the files that say for
// Codex what disable-model-invocation says for Claude Code. What it cannot read is an error: guessing would
// ship, unseen, a skill that Codex may invoke on its own and Claude Code may not.
func codexFrontMatter(files []File) ([]File, error) {
	own := map[string]bool{}
	for _, f := range files {
		own[f.Path] = true
	}
	var added []File
	var problems []error
	for i, f := range files {
		folder, isSkill := strings.CutSuffix(f.Path, "/SKILL.md")
		if !isSkill {
			continue
		}
		if path := folder + "/agents/openai.yaml"; own[path] {
			problems = append(problems, fmt.Errorf("%s is a file of the skill, where the generator writes what Codex is to do with it", path))
		}
		rest, fenced := bytes.CutPrefix(f.Content, []byte("---\n"))
		front, body, closed := bytes.Cut(rest, []byte("\n---\n"))
		if !fenced || !closed {
			problems = append(problems, fmt.Errorf("%s has no front matter between two --- lines", f.Path))
			continue
		}
		var kept []string
		key, keep := "", false
		for _, line := range strings.Split(string(front), "\n") {
			// An indented line goes with the key above it.
			if m := frontMatterKey.FindStringSubmatch(line); m != nil {
				key = m[1]
				keep = slices.Contains(codexKeys, key)
				if key == "disable-model-invocation" {
					switch strings.Trim(m[2], " ") {
					case "true":
						added = append(added, File{Path: folder + "/agents/openai.yaml", Content: []byte(manualOnly)})
					case "false":
					default:
						problems = append(problems, fmt.Errorf("%s: %q is neither true nor false", f.Path, line))
					}
				}
			} else if key == "" || !strings.HasPrefix(line, " ") || strings.TrimSpace(line) == "" {
				problems = append(problems, fmt.Errorf("%s: the front matter line %q is no key and continues none", f.Path, line))
			}
			if keep {
				kept = append(kept, line)
			}
		}
		files[i].Content = []byte("---\n" + strings.Join(kept, "\n") + "\n---\n" + string(body))
	}
	if err := errors.Join(problems...); err != nil {
		return nil, fmt.Errorf("plugin: the front matter of a skill cannot be written for Codex: %w", err)
	}
	return added, nil
}
