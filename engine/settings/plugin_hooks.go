package settings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// The hooks of a plugin install: hooks.json of the plugin holds the entries an install puts in
// settings.json, built by the same families, so the two cannot drift apart. What differs is where
// things are: Claude Code expands CLAUDE_PLUGIN_DATA, where the engine is kept, and
// CLAUDE_PLUGIN_ROOT, where the plugin's skills are. The builder guard differs in its command too
// (pluginBuilderGuardCommand).

const (
	// pluginPlaceholder stands for the engine while the families build their entries: every one of
	// its characters is safe to the shell, so shellQuote leaves it as it is.
	pluginPlaceholder = "/@engine@"
	pluginEngine      = `"${CLAUDE_PLUGIN_DATA}/bin/` + brand.EngineBinaryName + `"`
	pluginRoot        = "${CLAUDE_PLUGIN_ROOT}"
)

// PluginHookFlag tells a hook that judges an Agent call by its agent that it is the plugin's: it then
// judges only the plugin's own agents, named <plugin>:<role> (trysm-launch-48).
const PluginHookFlag = "--plugin"

// agentVerbs are the engine's verbs that judge an Agent call by its agent and keep the command of an
// install, plus PluginHookFlag.
var agentVerbs = []string{" gate-task"}

// pluginBuilderGuardSeconds is how long the plugin's builder guard waits for the engine, which answers in
// hundredths of a second when it works.
const pluginBuilderGuardSeconds = 5

// pluginBuilderGuardCommand is the command of the plugin's builder guard. With no engine it does nothing, as the
// install's; when the engine is there and fails, is killed or does not answer in time, it denies a launch of the
// plugin's builder, which the engine would otherwise have judged (builder-guard-fail-closed-2). The hook runs on
// every Agent call, so the denial is decided here and not by Claude Code, and every other agent launches.
//
// The agent is read from the raw hook input only after the engine failed. The pattern holds unescaped quotes,
// which a prompt that quotes the same text cannot: JSON escapes them. A status of 124 is timeout's for an engine
// it stopped; one that ignores TERM is killed a second later and reads as status 137. Where there is no timeout
// that takes -k, the engine runs with no limit, so that a healthy engine still answers.
func pluginBuilderGuardCommand() string {
	builder := brand.Name + ":" + "builder"
	return builderGuardCommand(builder,
		`printf '%s' "$in" | grep -q '"subagent_type"[[:space:]]*:[[:space:]]*"`+builder+`"' || exit 0`)
}

// builderGuardCommand is the command that runs the builder guard of a plugin whose builder is named builder;
// ofBuilder are the steps that end the hook when the launch the engine failed on is not of it.
func builderGuardCommand(builder string, ofBuilder ...string) string {
	seconds := strconv.Itoa(pluginBuilderGuardSeconds)
	limit := `timeout -k 1 ` + seconds
	reply := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"` +
		brand.Name + ` builder guard: the guard could not run, because the ` + brand.Name + ` engine %s, so ` + builder +
		` was not launched. This is not a problem with the spec: tell the user, and launch it again when the engine works."}}\n`
	steps := []string{
		`command -v ` + pluginEngine + ` >/dev/null 2>&1 || exit 0`,
		`in=$(cat)`,
		`t=; ! ` + limit + ` true 2>/dev/null || t='` + limit + `'`,
		`out=$(printf '%s' "$in" | $t ` + pluginEngine + ` ` + BuilderGuardIdentity + ` ` + PluginHookFlag + `)`,
		`rc=$?`,
		`if [ "$rc" = 0 ]; then [ -z "$out" ] || printf '%s\n' "$out"; exit 0; fi`,
	}
	steps = append(steps, ofBuilder...)
	return strings.Join(append(steps,
		`why="failed with exit status $rc"`,
		`[ "$rc" != 124 ] || why="did not answer in `+seconds+` seconds"`,
		`printf '`+reply+`' "$why"`,
	), "; ")
}

// PluginDownloadScript is the path, under the plugin's root, of the script that downloads the engine,
// which the plugin carries and an install does not need. Its hook runs it at the start of a session. The
// hooks of one event run at the same time, so in the first session after an install or an update the
// other SessionStart hooks may find no engine, or the former one.
const PluginDownloadScript = "hooks/fetch-engine.sh"

// pluginDownloadSeconds bounds that hook, whose own download gives up sooner.
const pluginDownloadSeconds = 120

func pluginDownloadEntry() map[string]interface{} {
	return map[string]interface{}{"hooks": []interface{}{map[string]interface{}{
		"type":    "command",
		"command": `sh "` + pluginRoot + "/" + PluginDownloadScript + `"`,
		"timeout": pluginDownloadSeconds,
	}}}
}

// PluginAskFirstFile is the path, under the plugin's root, of the one rule the plugin adds to a session
// (trysm-ask-first-3). Its hook prints it with no engine, so that it reaches the session that downloads
// the engine too; what a SessionStart hook prints is added to the session.
const PluginAskFirstFile = "hooks/ask-first.md"

// pluginAskFirstCommand prints the rule unless the CLAUDE.md of the Claude directory the session reads holds
// it already, as the owner rules block of `trysm apply` does: an installation with both gets the line once
// (U4 of trysm-cleanup). The file is the pattern, so a block that words the line otherwise, or no CLAUDE.md,
// leaves the rule printed. Claude Code reads CLAUDE_CONFIG_DIR, else ~/.claude. The file is the pattern, so it
// holds exactly one line and no blank one, which would match any CLAUDE.md: the generator writes it from one
// line, and `plugin-generate --check` refuses a file that is not what it wrote.
func pluginAskFirstCommand() string {
	file := `"` + pluginRoot + "/" + PluginAskFirstFile + `"`
	return `grep -qsF -f ` + file + ` "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/CLAUDE.md" || cat ` + file
}

func pluginAskFirstEntry() map[string]interface{} {
	return map[string]interface{}{"hooks": []interface{}{map[string]interface{}{
		"type":    "command",
		"command": pluginAskFirstCommand(),
	}}}
}

// PluginBuilderModeFile is the path, under the plugin's root, of the line that tells a session with the build
// mode `builder` which builder to launch (trysm-first-use-1). With another plugin that has a `builder`
// installed too, the name is that of its agent, which the guard does not judge (trysm-cleanup-10).
const PluginBuilderModeFile = "hooks/builder-mode.md"

// pluginBuilderModeCommand prints the line only in the build mode `builder`. A mode is a line that holds nothing
// but `Build mode: <word>`, with or without a list marker; the last such line of the CLAUDE.md of the Claude
// directory and then of the CLAUDE.local.md of the project decides, so the local file wins, and a session
// with no such line, or in another mode, gets nothing. It runs no engine, as the ask-first hook, so it reaches
// the session that downloads the engine too.
func pluginBuilderModeCommand() string {
	file := `"` + pluginRoot + "/" + PluginBuilderModeFile + `"`
	return `[ "$(sed -n -E 's/^[[:space:]]*(([-*+]|[0-9]+\.)[[:space:]]+)?Build mode: ([a-z]+)[[:space:]]*$/\3/p' "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/CLAUDE.md" "${CLAUDE_PROJECT_DIR:-.}/CLAUDE.local.md" 2>/dev/null | tail -n 1)" = builder ] && cat ` + file + ` || true`
}

func pluginBuilderModeEntry() map[string]interface{} {
	return map[string]interface{}{"hooks": []interface{}{map[string]interface{}{
		"type":    "command",
		"command": pluginBuilderModeCommand(),
	}}}
}

// The hooks of the playbook layer, copied with its shell from andresfrei/playbook v5.11.5 (trysm-standalone-1, -2).
// They run no engine: each is a script of the plugin that sh runs, so they work in the session that downloads the
// engine too. A hook with an "if" runs only for a command that matches it; Claude Code lets through a command
// that holds $(), backticks or $VAR, and the script itself decides whether the command delivers (ask.sh).
const pluginShellHookDir = pluginRoot + "/hooks/"

// shellHook is a command hook that runs the script name of the plugin's hooks folder.
func shellHook(name string, filter string, block bool) map[string]interface{} {
	hook := map[string]interface{}{"type": "command", "command": `sh "` + pluginShellHookDir + name + `"`}
	if filter != "" {
		hook["if"] = "Bash(" + filter + ")"
	}
	if block {
		hook["onFailure"] = "block"
	}
	return hook
}

// shellAskFilters are the commands that ask.sh judges: a push, a pull request created or merged, a release
// created, edited, deleted or uploaded to, and a gh api call, each also with options before the verb. The script
// asks only when the command delivers (ask-gh-api-1).
var shellAskFilters = []string{
	"git push*", "git * push*",
	"gh pr create*", "gh pr merge*", "gh * pr create*", "gh * pr merge*",
	"gh release create*", "gh release edit*", "gh release delete*", "gh release upload*", "gh * release *",
	"gh api*", "gh * api*",
}

// shellCommitFilters are the commands that commit-check.sh judges.
var shellCommitFilters = []string{"git commit*", "git * commit*"}

// pluginShellHooks are the entries of the playbook layer, by event. The SessionStart entry holds two hooks, as
// upstream's does; the PreToolUse one is one entry for Bash, whose hooks are filtered by "if".
func pluginShellHooks() map[string][]interface{} {
	var bash []interface{}
	for _, filter := range shellAskFilters {
		bash = append(bash, shellHook("ask.sh", filter, true))
	}
	for _, filter := range shellCommitFilters {
		bash = append(bash, shellHook("commit-check.sh", filter, false))
	}
	return map[string][]interface{}{
		"SessionStart": {map[string]interface{}{"hooks": []interface{}{shellHook("session-start.sh", "", false), shellHook("adopt.sh", "", false)}}},
		"PreToolUse":   {map[string]interface{}{"matcher": "Bash", "hooks": bash}},
		"PostToolUse":  {map[string]interface{}{"matcher": "AskUserQuestion", "hooks": []interface{}{shellHook("capture.sh", "", false)}}},
	}
}

// homeContract finds a shared contract an entry names under the home, quoted after $HOME or bare
// after a tilde.
var homeContract = regexp.MustCompile(`"?(?:\$HOME|~)/\.claude/(skills/_shared/[A-Za-z0-9._-]+)"?`)

// propagatedFile and propagatedEmbedded find the contract a propagate command writes into the registry: the
// file it reads, or the one the engine carries.
var (
	propagatedFile     = regexp.MustCompile(`--contract-file ("[^"]+")`)
	propagatedEmbedded = regexp.MustCompile(`--embedded-contract ([A-Za-z0-9-]+)`)
)

// pluginPropagate makes a propagate command name the plugin's copy of its contract in the row it writes. The
// row of a command that names none is the default path, skills/_shared/<contract>.md, which a project of a
// plugin install does not hold; the install's own command leaves it, since the contract is where the install
// puts it. The gate-task commands already name the plugin's copy.
func pluginPropagate(command string) string {
	if !strings.Contains(command, " propagate ") || strings.Contains(command, "--contract-path") {
		return command
	}
	if propagatedFile.MatchString(command) {
		return propagatedFile.ReplaceAllString(command, `--contract-file $1 --contract-path $1`)
	}
	return propagatedEmbedded.ReplaceAllString(command, `--embedded-contract $1 --contract-path "`+strings.ReplaceAll(pluginRoot, "$", "$$")+`/skills/_shared/$1.md"`)
}

// pluginCommand is command as the plugin writes it. The redirection "&>" is spelled the POSIX way,
// because a plain sh reads "&>" as running the command in the background.
func pluginCommand(command string) string {
	for _, verb := range agentVerbs {
		command = strings.ReplaceAll(command, pluginPlaceholder+verb, pluginPlaceholder+verb+" "+PluginHookFlag)
	}
	command = strings.ReplaceAll(command, pluginPlaceholder, pluginEngine)
	command = homeContract.ReplaceAllString(command, `"`+strings.ReplaceAll(pluginRoot, "$", "$$")+`/$1"`)
	command = pluginPropagate(command)
	return strings.ReplaceAll(command, "&>/dev/null", ">/dev/null 2>&1")
}

// PluginHooks is the content of the plugin's hooks/hooks.json.
func PluginHooks() ([]byte, error) {
	hooks := pluginScriptHooks()
	run, err := pluginEngineHooks()
	if err != nil {
		return nil, err
	}
	for event, entries := range run {
		hooks[event] = append(hooks[event], entries...)
	}
	return hooksFile(hooks)
}

// pluginScriptHooks are the plugin's hooks that run a shell script or print a file, by event.
func pluginScriptHooks() map[string][]interface{} {
	hooks := map[string][]interface{}{"SessionStart": {pluginDownloadEntry(), pluginAskFirstEntry(), pluginBuilderModeEntry()}}
	for event, entries := range pluginShellHooks() {
		hooks[event] = append(hooks[event], entries...)
	}
	return hooks
}

// pluginEngineHooks are the plugin's hooks that run the engine, by event.
func pluginEngineHooks() (map[string][]interface{}, error) {
	hooks := map[string][]interface{}{}
	for _, family := range installedFamilies {
		for _, spec := range family.specs {
			entry := family.build(pluginPlaceholder, spec)
			inner, ok := entry["hooks"].([]interface{})
			if !ok {
				return nil, fmt.Errorf("settings: the entry of %s holds no hooks", family.label(spec))
			}
			for _, h := range inner {
				hook, ok := h.(map[string]interface{})
				if !ok {
					return nil, fmt.Errorf("settings: a hook of %s is not an object", family.label(spec))
				}
				if family.identity == BuilderGuardIdentity {
					hook["command"] = pluginBuilderGuardCommand()
				} else {
					hook["command"] = pluginCommand(commandOf(hook))
				}
			}
			hooks[spec.event] = append(hooks[spec.event], entry)
		}
	}
	return hooks, nil
}

// hooksFile is the content of a hooks file that holds hooks.
func hooksFile(hooks map[string][]interface{}) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(map[string]interface{}{"hooks": hooks}); err != nil {
		return nil, fmt.Errorf("settings: marshal the plugin hooks: %w", err)
	}
	return out.Bytes(), nil
}
