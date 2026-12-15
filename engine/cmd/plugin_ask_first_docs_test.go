package main

// What the plugin's ask-first hook does, as README.md and docs/reference.md say it (trysm-ask-first-3).

import (
	"strings"
	"testing"
)

func TestTheDocsSayThePluginAddsTheAskFirstRule(t *testing.T) {
	readme := flatText(readRepositoryFile(t, "README.md"))
	reference := flatText(readRepositoryFile(t, "docs/reference.md"))
	for _, c := range []struct{ where, text, sentence string }{
		{"README.md (what it does)", readme, "**Asks before it writes code.** At the start of each session it adds one rule: before writing code the agent reads the repository, and when something that changes the result is still undefined, it asks and waits."},
		{"README.md (what it does not do)", readme, "What it does not do: it adds no other rule to your sessions, but one line when your build mode is `builder`, which says to launch `trysm:builder` and not `playbook:builder`; how the agent talks comes from playbook and your own `CLAUDE.md`."},
		{"README.md (without the engine)", readme, "without the engine they do nothing but add those two lines."},
		{"docs/reference.md (the builder-mode hook)", reference, "A third SessionStart hook runs no engine either: when the build mode is `builder`, it prints `hooks/builder-mode.md`, one line that says to launch `trysm:builder`, not `playbook:builder`, with the `Spec:` line the guard asks for; in any other mode it prints nothing. The mode is the last line that holds nothing but `Build mode: <word>` (a list marker may come first) in the `CLAUDE.local.md` of the project, else in the `CLAUDE.md` of the Claude directory, so the local file wins."},
		{"docs/reference.md (the hook)", reference, "Another SessionStart hook runs no engine: it prints `hooks/ask-first.md`, which Claude Code adds to the session when it starts, resumes, is cleared or is compacted."},
		{"docs/reference.md (its source)", reference, "The file is the ask-first line of instructions/owner-rules.md; the generator fails unless that file holds exactly one such line."},
		{"docs/reference.md (the line once)", reference, "The hook prints nothing when the `CLAUDE.md` of the Claude directory (`CLAUDE_CONFIG_DIR`, else `~/.claude`) already holds that line, as the owner rules block of `trysm apply` does, so a machine with both gets it once."},
		{"docs/reference.md (the registry row)", reference, "The two `propagate` hooks name the plugin's copy of their contract (`--contract-path`), so the row they write in `.atl/skill-registry.md` points at a file that exists: a project of a plugin install holds no `skills/_shared/`."},
		{"docs/development.md (the builder's skills)", flatText(readRepositoryFile(t, "docs/development.md")), "and `skills` for the builder, which preloads `test-first` because it is told to follow that skill and has no tool to load one."},
	} {
		if !strings.Contains(c.text, c.sentence) {
			t.Errorf("%s does not say: %s", c.where, c.sentence)
		}
	}
}
