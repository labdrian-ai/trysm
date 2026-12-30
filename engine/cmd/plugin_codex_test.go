package main

// plugin-generate covers the plugin for Codex CLI too, and docs/reference.md says so (trysm-codex-10).

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

func TestPluginGenerateCheckNamesBothPlugins(t *testing.T) {
	p := newCapturedProcess()
	d := testDeps()
	d.getenv = environmentOf(map[string]string{"OVERLAY_DIR": overlaytest.RepoRoot(t)})

	run(p.process, d, []string{"plugin-generate", "--check"})

	const want = "plugin-generate: OK (plugins/trysm and plugins/trysm-codex match their sources)\n"
	if len(p.exits) != 0 || p.err.Len() != 0 || p.out.String() != want {
		t.Errorf("exits %v, stdout %q, stderr %q, want stdout %q", p.exits, p.out.String(), p.err.String(), want)
	}
}

// The marketplace Codex reads takes the plugin from the branch stable, so a release neither writes it nor
// needs it changed (trysm-codex-28).
func TestTheMarketplaceOfCodexTakesThePluginFromStable(t *testing.T) {
	var got map[string]any
	if err := json.Unmarshal([]byte(readRepositoryFile(t, ".agents/plugins/marketplace.json")), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"name": "trysm",
		"plugins": []any{map[string]any{
			"name": "trysm",
			"source": map[string]any{
				"source": "git-subdir",
				"url":    "https://github.com/labdrian-ai/trysm.git",
				"path":   "plugins/trysm-codex",
				"ref":    "stable",
			},
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("marketplace = %v, want %v", got, want)
	}
}

// Who installs the plugin for Codex learns from the README what was not tested, how to install and update it,
// what it lacks and where its question before a delivery does not reach (trysm-codex-4, -11, -21, -28).
func TestTheREADMESaysHowToUseTrysmInCodex(t *testing.T) {
	readme := flatText(readRepositoryFile(t, "README.md"))
	for _, sentence := range []string{
		"## Codex CLI (experimental)",
		"It is experimental: it was tested against a simulated model on codex-cli 0.167.0, some of what this section says of Codex was only read in its source, and no run with a real model has been made. Linux only (amd64 or arm64).",
		"codex plugin marketplace add labdrian-ai/trysm codex plugin add trysm@trysm",
		"1. Trust the plugin's hooks with `/hooks`. 2. Run the skill `$trysm:codex-setup`.",
		"codex plugin marketplace upgrade trysm codex plugin add trysm@trysm",
		"The first command alone installs a new version only when the branch `main` of this repository has moved since your last upgrade. Codex also runs it by itself as it starts, so the plugin can change with no command of yours.",
		"1. Trust the hooks again with `/hooks`. 2. Run `$trysm:codex-setup` again: nothing tells that the files it wrote are old. 3. Start a new session.",
		"Until the hooks are trusted none runs, so only the plain forms of a delivery ask, and only once the rules are installed.",
		"Codex has no way back to an earlier version: each install takes the newest one published.",
		"run `$trysm:codex-setup` and ask it to remove its files, while the plugin, which holds its script, is still installed",
		"codex plugin remove trysm@trysm codex plugin marketplace remove trysm",
		"the skills `permissions`, `presets` and `update`;",
		"in `audit`, the parts `setup` and `tools`; in `audit-learning`, the reading of your dialogs;",
		"an output style.",
		"the builder guard cannot read it and lets the launch go on with a warning",
		"`reviewer`, `verifier` and `auditor` are kept from editing only by their text, and they get the project's `AGENTS.md`.",
		"The builder gets one of the two contracts, the minimalism or the anti-generic-design one, and which one can change from one launch to the next; when its message cannot be read, it gets neither.",
		"`coproc git push` and `exec git push` are not recognised as a delivery and run unasked.",
		"Under the approval policy `never` Codex cannot ask, so the hook denies every delivery and you run it yourself.",
		"It leaves, and names, a file you changed by hand or that it did not write: delete by hand the ones you do not want, since Codex keeps loading them.",
		"Text written to a shell that is already open reaches no hook.",
		"In a shell other than sh, bash or zsh, no rule is compared, so a plain delivery runs unasked.",
		"A rules file that does not parse makes Codex drop your rules, while trysm still counts them as present, so a plain delivery runs unasked.",
		"A `rules/trysm.rules` that the setup left alone, changed by hand or your own, counts as present too, so a plain delivery it has no rule for runs unasked.",
		"A `prompt` rule asks the reviewer you configured in Codex, which may not be you.",
	} {
		if !strings.Contains(readme, sentence) {
			t.Errorf("README.md does not say: %s", sentence)
		}
	}
}

func TestTheDocsSayWhatPluginGenerateWritesForCodex(t *testing.T) {
	reference := flatText(readRepositoryFile(t, "docs/reference.md"))
	for _, sentence := range []string{
		"It also writes plugins/trysm-codex/, the plugin for Codex CLI, which is experimental, from the same sources; --check covers both folders.",
		"Its texts are those of the Claude Code plugin with one table applied, `engine/plugingen/codex_texts.go`: what is of Claude Code is replaced or cut, and the generator fails when a text of the table is not where the table says.",
		"It also fails when the end of a file that the table cuts is not the one that was cut.",
		"Of the front matter of a skill it keeps `name`, `description`, `license` and `metadata`; a skill with `disable-model-invocation: true` gets `agents/openai.yaml`, so that Codex does not invoke it on its own.",
		"It fails too on a front matter that is not closed, holds a blank line or a comment, or gives that key another value than `true` or `false`, and on a skill with an `agents/openai.yaml` of its own.",
		"`audit` keeps the wiki part and the first run, and `audit-learning` the reading of the works.",
		"Its manifest is `.codex-plugin/plugin.json`, written by hand like that of the other plugin, and names two hooks files that the generator writes: `hooks/shell.json`, for the hooks that run a shell script or print a file, and `hooks/engine.json`, for those that run the engine.",
		"It leaves out the output style, the skills `permissions`, `presets` and `update`, `skills/_shared/SKILL.md`, the hooks on `Skill`, `Read` and `AskUserQuestion`, `hooks/capture.sh`, and the scripts that served only what is cut (`presets.sh`, `settings-write.sh`, `startup-context.sh`, `import-dialogs.sh`, `dialog-table.sh` and `redact.sed`); a hook has no `if` and no `onFailure`, and a script is one entry.",
		"It has no `agents/`, since a plugin of Codex cannot carry agents: it holds them as files of Codex under `setup/`.",
		"Its `hooks/fetch-engine.sh` reads `.codex-plugin/engine.release`.",
		"The marketplace `.agents/plugins/marketplace.json`, which Codex reads before `.claude-plugin/marketplace.json`, names it with the branch `stable` as its `ref`, so `codex plugin add trysm@trysm`, after `codex plugin marketplace add labdrian-ai/trysm`, installs the newest version published.",
		"A release writes in the plugin the version and `.codex-plugin/engine.release`.",
		"It writes the same version into plugins/trysm-codex/.codex-plugin/plugin.json, which keeps its other keys, and the same engine.release beside it.",
		"It reads both manifests and the marketplace before it changes the first file, so it writes nothing and exits 1 when one of them cannot be read, on anything else in --checksums, on a version or a URL of another form, or without all three flags.",
		"It writes no .agents/plugins/marketplace.json.",
		"The `ref` of that file is the branch `stable`, which each release moves, so no release has to change it.",
		// The agents and the command rules (trysm-codex-21).
		"Under `setup/` it writes what a plugin of Codex cannot carry, which the skill `codex-setup` installs: `setup/agents/trysm-<name>.toml` for each of the agents `auditor`, `builder`, `reviewer`, `sweeper` and `verifier`, from `agents/<name>.md` with the same table applied, and `setup/rules/trysm.rules`, one `prompt` rule for each form in `CodexRuleForms`.",
		"An agent file holds `name`, `description`, `developer_instructions` and, where the source has `effort`, `model_reasoning_effort`; it names no model, so it takes that of the session, and has no `sandbox_mode` and no list of tools.",
		"Codex enforces no read-only limit on these agents: `reviewer`, `verifier` and `auditor` are kept from editing by their text alone, and each agent gets the project's `AGENTS.md`.",
		"The text of `trysm-builder` tells it to do no work when its brief has no `Spec:` line that cites a unit, which is all that holds an encrypted launch.",
		"The generator fails on a front matter key of an agent that it neither writes nor cuts on purpose (`model`, `tools` and `omitClaudeMd` are cut), on a value it cannot read as one plain line, on an effort other than `low`, `medium`, `high`, `xhigh` or `max`, on a skill of `skills` that the text for Codex does not send the agent to read, and on a source that is not UTF-8.",
		// The setup (trysm-codex-22).
		"It has one skill the other plugin has not, `codex-setup`, from `engine/plugingen/codex-setup-skill.md`, and its script `scripts/codex-setup.sh`, from `engine/plugingen/codex-setup.sh`.",
		"The script takes `status`, `install` or `remove`, and any other argument is a usage error, exit 2; its target is `${CODEX_HOME:-$HOME/.codex}`, which has to exist.",
		"`status` writes nothing and says for each file what `install` and `remove` do with it, and tells a file as the plugin has it that the record does not name.",
		"`install` makes the files equal to those under `setup/` of its plugin, so an update is the same command and no version is compared.",
		"It records what it wrote, a SHA-256 and a path for each file, in `trysm-setup.sha256` of the Codex home, which an uninstall of the plugin does not take.",
		"A file that is absent or as recorded is written, one equal to the plugin's is only recorded, and anything else, a file changed by hand, one the setup did not write or a symbolic link, is left as it is and named, the others go on and the exit status is 1.",
		"A recorded file that the plugin no longer ships is removed when it is as recorded.",
		"`remove` deletes what is as recorded, or equal to the plugin's at a recorded path, and the record; the folders stay. It leaves a file as the plugin has it that the record does not name, since the record is what says a file is the setup's: it names it, says to run `install`, which records it, and then `remove`, and exits 1.",
		"Of the record it acts only on `agents/trysm-<name>.toml` and `rules/trysm.rules`. It reads and changes the record with the shell alone and compares files by their `sha256sum`; a `sha256sum` that fails ends the run before it acts on its answer.",
		"Each file is written to a temporary file in its folder and renamed, so a write that fails leaves the old file whole; it is named, and the record does not claim it.",
		"The skill shows the status, waits for the user's yes in text, and runs the script asking Codex to run it outside the sandbox, with `sandbox_permissions: \"require_escalated\"`, since the Codex home is not writable inside it; where Codex cannot ask, as under the approval policy `never`, it gives the user the command of what was asked, `install` or `remove`.",
		"Codex reads agents and command rules only as a session starts, so a new session is needed after an install.",
		"`remove` has to run before the plugin is uninstalled, since the script goes with it; with the plugin still installed and no rules, the hook denies each delivery of a session started after it.",
		// The session start (trysm-codex-12, -14).
		"Its `hooks/session-start.sh` is a script of its own, `engine/plugingen/codex-session-start.sh`: it prints the rules, the folder of the plugin, which the skills write as `<plugin>`, and the README of the project's wiki, with no language question, no option and no driven session.",
		"The build mode is the line `Build mode: main` or `Build mode: builder` in the `AGENTS.md` at the root of the repository, else in `${CODEX_HOME:-$HOME/.codex}/AGENTS.md`, and `main` with no line; the hook that names the builder reads it with the same script.",
		"The hook that asks first looks for its line in the file Codex loads for the user: `AGENTS.override.md` of that folder when it holds more than white space, else `AGENTS.md`.",
		"A README of up to 9,000 bytes is printed, and a longer one is named to be read first; the hook sets `additionalContextLimit` to 8000 tokens, since Codex keeps 2,500 by default.",
		"It records in `${CLAUDE_PLUGIN_DATA}/command-rules/<session_id>` one line, `present` or `absent`: whether `${CODEX_HOME:-$HOME/.codex}/rules/trysm.rules` was there, a file that is not empty.",
		"It writes it on `startup`, `resume`, `clear` and `fork`, never on `compact`, only for a `session_id` of letters, digits and hyphens, and removes records older than 30 days; a reader takes no record, and anything but `present`, as absent.",
		// The denial of a delivery (trysm-codex-15).
		"Its `hooks/ask.sh` cannot ask, since a hook of Codex cannot: it is that of the other plugin, with what it does with a delivery from `engine/plugingen/codex-ask.sh`, and it says nothing of a command that does not deliver.",
		"A command that delivers, or that it cannot read, it denies, but when the record says `present`, `permission_mode` is `default`, the command is plain, and each delivery in it starts with the words of a command rule.",
		"An argument that is empty and made of several quoted parts is not plain either.",
		"For a `gh api` call the reason says also that the person runs it when no `gh pr` or `gh release` command does the same.",
		"A rules file that does not parse makes Codex drop the user's rules and only warn, while the record says `present`, so the hook says nothing of a plain delivery that then asks nobody.",
		"A `prompt` rule asks the reviewer the user configured, who may not be the person.",
		"A plain command is made of simple commands of literal words, quoted or not, joined by `&&`, `||`, `;`, a pipe or a new line, with no redirection, variable, substitution, glob, backslash, assignment, comment, reserved word or lone `&`.",
		"The words of the command rules are `git push`, `gh pr create`, `gh pr merge` and `gh release create`, `edit`, `delete`, `delete-asset` or `upload`, listed in `CodexRuleForms`; a `gh api` call that delivers is always denied.",
		"The reason of the denial says the first of these that holds: there is no record `present`, so install the rules with the skill `codex-setup` or start a new session; the approval policy is `never`, so the person runs the command; or the command is not plain.",
		"A hook of Codex that ends with a status other than 0 or 2 lets the call go on, so the command in `hooks/shell.json` ends with 2, which blocks, when the script fails, and the script does so when it cannot read its input, such as with no `awk`.",
		"Known limits: text written to a shell that is already open reaches no hook, and Codex compares no rule for a shell other than sh, bash or zsh.",
		"A download that fails is said in the `systemMessage` of the hook, which ends well, since of a hook that fails Codex shows only `hook exited with code N` and drops what the hook wrote.",
		// The launch of an agent (trysm-codex-8, -17).
		"In `hooks/engine.json` the three entries on `Agent` have the matcher `spawn_agent$`, so they run on a launch of either version, a namespace the user configured included.",
		"A launch is a tool whose name ends in `spawn_agent` and does not start with `mcp__`, of the second version when the name has something before `spawn_agent`; the agent is `agent_type`, without the white space around it, and the brief is `message`.",
		"The matcher selects a tool of an MCP server of that name too, which the guard and `gate-task` let through untouched, whatever its size.",
		"The builder there is `trysm-builder`, and a denial names the skill `$trysm:define`.",
		"A message of the second version that is one unbroken token with no white space cannot be read, since the hook input does not say whether it is encrypted: the launch goes on with a warning that the builder stops by itself when its brief has no `Spec:` line. In the first version the same token is denied.",
		"A launch of the first version that has `items` in place of `message` is judged on the text of its items.",
		"`gate-task` rewrites `message` and gives back every other field as it came; it leaves alone a message that cannot be read and a launch with `items`, which so get no contract and no memory instructions.",
		"When the engine fails, the hook denies every launch of `trysm-builder`, whatever its message, reading `agent_type` inside `tool_input`, so that a launch the builder makes of another agent is not taken for one of it.",
		"That is weaker than in Claude Code: an encrypted brief is not checked.",
		// An edit and the stop (trysm-codex-19).
		"An edit in Codex is the tool `apply_patch`, matched exactly, whose `tool_input.command` is a patch.",
		"Its files are the paths of its header lines, cleaned and without a tab or a CR inside, which Codex drops, read as Codex reads them: without the white space around a header, but inside an `Update File` only without that at its end, so a line of context or an added line that spells a header names no file.",
		"`skills guard-hook` denies a patch that adds, updates or moves to an approval record, in any of its files; one that only deletes it goes on.",
		"A patch that is malformed or cut short, which Codex refuses, is judged by what its headers name.",
		"The projection gate of a paused workflow denies `apply_patch` as it does `Write`, and like it lets through an input over 1 MiB.",
		"The matchers on an edit are those of the other plugin, since Codex gives `apply_patch` the aliases `Write` and `Edit`.",
		"No command of `hooks/engine.json` reads `CLAUDE_PROJECT_DIR`: Codex sets none, and one inherited from a session of Claude Code would name another project, so the folder is that of the hook.",
		"`review stop-hook` is the same in both: Codex gives `stop_hook_active` and reads its block.",
		"Known limit: an `apply_patch` run inside a shell command reaches the hooks as `Bash`, whose files no hook reads, as with any write of a shell in Claude Code.",
		"The session start also says that `trysm` in a command is the plugin's `bin/trysm`, which Codex does not put on the `PATH`.",
		// The same in the sections of the verbs.
		"In the plugin for Codex CLI the paused gate denies `apply_patch`, the tool that edits there, too.",
		"In the plugin for Codex CLI it also denies a patch (`apply_patch`) that adds, updates or moves to a `.approval.json`, in any of its files; a patch that only deletes one, and lines of a patch that spell a header or the name, are not denied. An `apply_patch` inside a shell command is a `Bash` call, whose files it does not read.",
		"The plugin for Codex CLI runs it the same way: Codex gives the input `stop_hook_active` and reads the block, and the `trysm` its reason names is the plugin's `bin/trysm`, which the session start says.",
	} {
		if !strings.Contains(reference, sentence) {
			t.Errorf("docs/reference.md does not say: %s", sentence)
		}
	}
}
