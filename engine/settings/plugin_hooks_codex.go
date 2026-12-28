package settings

import (
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// The hooks of the plugin for Codex CLI, plugins/trysm-codex/ (trysm-codex-10): those of PluginHooks, in one
// file for the hooks that run a shell script or print a file and one for those that run the engine, so that
// the two are worked on apart. Codex reads no "if" and no "onFailure", and has no tool Skill, Read or
// AskUserQuestion (baseline.md of the work trysm-codex, rows 1 and 12).

// codexAbsentMatchers are the matchers of the entries whose hooks never run in Codex.
var codexAbsentMatchers = map[string]bool{"Skill|Read": true, "AskUserQuestion": true}

// codexSessionStartLimit is how many tokens of the output of the session start Codex gives the model, 2,500 by
// default: over the rules, the largest README the script prints and the folder of the plugin, with margin
// (trysm-codex-14). Codex counts 4 bytes a token.
const codexSessionStartLimit = 8000

// codexAskFirstCommand is pluginAskFirstCommand with the file Codex loads for the user: AGENTS.override.md of
// its folder when that is a file with more than white space, else AGENTS.md.
func codexAskFirstCommand() string {
	file := `"` + pluginRoot + "/" + PluginAskFirstFile + `"`
	return `d=${CODEX_HOME:-$HOME/.codex}; f=$d/AGENTS.override.md; [ -f "$f" ] && grep -qs '[^[:space:]]' "$f" || f=$d/AGENTS.md; ` +
		`grep -qsF -f ` + file + ` "$f" || cat ` + file
}

// codexBuilderModeCommand is pluginBuilderModeCommand with the mode as the session start of Codex reads it.
func codexBuilderModeCommand() string {
	return `[ "$(sh "` + pluginShellHookDir + `session-start.sh" build-mode)" = builder ] && cat "` + pluginRoot + "/" + PluginBuilderModeFile + `" || true`
}

// codexAskCommand is the hook that denies a delivery. Codex reads no "onFailure" and lets the call go on when
// a hook ends with a status other than 0 or 2, so the command ends with 2, which blocks, when the script does
// not end well (trysm-codex-15).
func codexAskCommand() string {
	return commandOf(shellHook("ask.sh", "", false)) +
		` || { echo '` + brand.Name + `: the hook that judges a delivery failed, so this command is blocked.' >&2; exit 2; }`
}

// codexSpawnMatcher stands for the matcher Agent: the launch of an agent in both versions, whatever namespace
// the user gives the second (trysm-codex-17). Codex reads it as a regular expression, over the tool's name.
const codexSpawnMatcher = "spawn_agent$"

// codexBuilderGuardCommand is pluginBuilderGuardCommand with the launch of Codex's builder told apart in its
// hook input, which is one line. Only agent_type inside tool_input names the agent launched: the one at the top
// level is that of the subagent that calls. The tool's name is read so that an MCP tool is left alone.
func codexBuilderGuardCommand() string {
	builder := brand.Name + "-builder"
	// White space in the text of a JSON string, as it is or escaped.
	space := `([[:space:]]|\\[tnrf])*`
	return builderGuardCommand(builder,
		`! printf '%s' "$in" | grep -q '"tool_name"[[:space:]]*:[[:space:]]*"mcp__' || exit 0`,
		`printf '%s' "$in" | grep -qE '"tool_input"[[:space:]]*:.*"agent_type"[[:space:]]*:[[:space:]]*"`+
			space+builder+space+`"' || exit 0`)
}

// codexFolder names the folder of the project in a command by that of the hook, which Codex sets to the
// session's: it sets no CLAUDE_PROJECT_DIR, and one of a session of Claude Code that started it would name
// another project (trysm-codex-19).
var codexFolder = strings.NewReplacer("${CLAUDE_PROJECT_DIR:-.}", ".", "${CLAUDE_PROJECT_DIR:-$PWD}", "$PWD")

// ownForCodex makes of hook, one of the Claude Code plugin, the one of the plugin for Codex, where the two
// differ in more than the fields Codex does not read.
func ownForCodex(hook map[string]interface{}) {
	switch commandOf(hook) {
	case commandOf(shellHook("ask.sh", "", false)):
		hook["command"] = codexAskCommand()
	case pluginAskFirstCommand():
		hook["command"] = codexAskFirstCommand()
	case pluginBuilderModeCommand():
		hook["command"] = codexBuilderModeCommand()
	case pluginBuilderGuardCommand():
		hook["command"] = codexBuilderGuardCommand()
	case commandOf(shellHook("session-start.sh", "", false)):
		hook["additionalContextLimit"] = codexSessionStartLimit
	}
	hook["command"] = codexFolder.Replace(commandOf(hook))
}

// forCodex is hooks as Codex can run them: no entry on a tool it has not, no field it does not read, and one
// hook in an entry for each command, where Claude Code has one for each filter. It changes hooks.
func forCodex(hooks map[string][]interface{}) map[string][]interface{} {
	out := map[string][]interface{}{}
	for event, entries := range hooks {
		for _, e := range entries {
			entry := e.(map[string]interface{})
			switch matcher, _ := entry["matcher"].(string); {
			case codexAbsentMatchers[matcher]:
				continue
			case matcher == "Agent":
				entry["matcher"] = codexSpawnMatcher
			}
			var kept []interface{}
			seen := map[string]bool{}
			for _, h := range entry["hooks"].([]interface{}) {
				hook := h.(map[string]interface{})
				if command := commandOf(hook); !seen[command] {
					seen[command] = true
					delete(hook, "if")
					delete(hook, "onFailure")
					ownForCodex(hook)
					kept = append(kept, hook)
				}
			}
			entry["hooks"] = kept
			out[event] = append(out[event], entry)
		}
	}
	return out
}

// CodexPluginHooks are the contents of the plugin's hooks/shell.json and hooks/engine.json.
func CodexPluginHooks() (shell, engine []byte, err error) {
	run, err := pluginEngineHooks()
	if err != nil {
		return nil, nil, err
	}
	if shell, err = hooksFile(forCodex(pluginScriptHooks())); err != nil {
		return nil, nil, err
	}
	if engine, err = hooksFile(forCodex(run)); err != nil {
		return nil, nil, err
	}
	return shell, engine, nil
}
