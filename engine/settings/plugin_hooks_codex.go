package settings

// The hooks of the plugin for Codex CLI, plugins/trysm-codex/ (trysm-codex-10): those of PluginHooks, in one
// file for the hooks that run a shell script or print a file and one for those that run the engine, so that
// the two are worked on apart. Codex reads no "if" and no "onFailure", and has no tool Skill, Read or
// AskUserQuestion (baseline.md of the work trysm-codex, rows 1 and 12).

// codexAbsentMatchers are the matchers of the entries whose hooks never run in Codex.
var codexAbsentMatchers = map[string]bool{"Skill|Read": true, "AskUserQuestion": true}

// forCodex is hooks as Codex can run them: no entry on a tool it has not, no field it does not read, and one
// hook in an entry for each command, where Claude Code has one for each filter. It changes hooks.
func forCodex(hooks map[string][]interface{}) map[string][]interface{} {
	out := map[string][]interface{}{}
	for event, entries := range hooks {
		for _, e := range entries {
			entry := e.(map[string]interface{})
			if matcher, _ := entry["matcher"].(string); codexAbsentMatchers[matcher] {
				continue
			}
			var kept []interface{}
			seen := map[string]bool{}
			for _, h := range entry["hooks"].([]interface{}) {
				hook := h.(map[string]interface{})
				if command := commandOf(hook); !seen[command] {
					seen[command] = true
					delete(hook, "if")
					delete(hook, "onFailure")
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
