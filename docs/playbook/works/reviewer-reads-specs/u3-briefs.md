# Briefs for the live runs of U3

The two briefs of U1, copied from the session that ran the baseline on 2026-12-23, so U3 sends the same text. `<spec-tree>` is a detached worktree at `335de220` and `<close-tree>` one at `50debcff`; both were under `~/labdrian-sdd-overlay-worktrees/` and no longer exist.

## Spec brief (3 runs)

```text
Work: trysm-standalone.

- <spec-tree>/docs/playbook/works/trysm-standalone/spec.md
- <spec-tree>/docs/playbook/works/trysm-standalone/decisions.md

Project rules the spec must follow:
- Every commit ends with a `Risk:` trailer; a commit with a risk item has a diff under 150000 bytes.
- A text for who installs the plugin names only what a plugin install has.
- The plugin requires nothing beside Claude Code.
- The check of a unit names what is counted and when, so its result needs no second reading.
```

## `close` brief (2 runs)

`.close.diff` is `git diff 50debcff^ 50debcff`, written to the root of the worktree.

```text
Spec: <close-tree>/docs/playbook/works/lighter-role-agents/spec.md

Diff: <close-tree>/.close.diff

Project rules to check:
- Every commit ends with a `Risk:` trailer.
- A text for who installs the plugin names only what a plugin install has.
- A change in behaviour comes with its tests.
- A unit that changes a rule searches the whole tree for the old wording.
```

## Bound diff and judge prompt (1 run each)

Both read `20f628f9` on its parent (31,175 bytes of diff). The bound diff takes its values from `trysm review bind`, and its rows `recall` and `readability` from `skills/role-chain/references/reviewer-rows.json`. The judge prompt is the one of `skills/judgment-day/references/prompts-and-formats.md`, with no hashes.

## What the runs must load

The installed plugin carries the old `reviewer` until a release, so a run loads the `plugins/trysm/` of this branch with `claude --plugin-dir`, in a `HOME` of its own with `CLAUDE_CONFIG_DIR` unset. Before counting a run, check that the agent it launched is the new one and that the brief reached it unchanged.
