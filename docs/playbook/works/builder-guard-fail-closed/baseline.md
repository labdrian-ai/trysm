# Baseline of builder-guard-fail-closed (U1)

Run on 2026-12-16 at commit `5ec3dfb1`, before any change to the hook, with the engine built from that commit. Result: **an engine that exits 1 or is killed lets a `trysm:builder` launch that cites no unit through, and an engine that hangs holds both a `trysm:builder` and an `Explore` launch until the script stops the hook at 30 s.**

## The command under test

The one command of `plugins/trysm/hooks/hooks.json` that runs `roles builder-guard`:

```sh
command -v "${CLAUDE_PLUGIN_DATA}/bin/trysm" >/dev/null 2>&1 && "${CLAUDE_PLUGIN_DATA}/bin/trysm" roles builder-guard --plugin || true
```

## The 10 cases

`denied` is a `permissionDecision` of `deny` on stdout or exit 2, `no answer` is a hook still running after 30 s, and `allowed` is anything else.

| Agent | Prompt cites | Engine | Result | Exit | Seconds |
|---|---|---|---|---|---|
| `trysm:builder` | no unit | healthy | denied | 0 | 0.01 |
| `trysm:builder` | no unit | missing | allowed | 0 | 0.00 |
| `trysm:builder` | no unit | exits 1 | allowed | 0 | 0.01 |
| `trysm:builder` | no unit | killed | allowed | 0 | 0.01 |
| `trysm:builder` | no unit | hangs | no answer | 124 | 30.01 |
| `trysm:builder` | a valid unit | healthy | allowed | 0 | 0.01 |
| `Explore` | no unit | healthy | allowed | 0 | 0.01 |
| `Explore` | no unit | missing | allowed | 0 | 0.01 |
| `Explore` | no unit | exits 1 | allowed | 0 | 0.01 |
| `Explore` | no unit | hangs | no answer | 124 | 30.01 |

The hook ran with `sh -c`, outside Claude Code, so what Claude Code does with a hook that has not answered is not measured.

## The command that ran it

Saved as a file and run as `bash baseline.sh` from the repository:

```bash
#!/usr/bin/env bash
# Runs the builder guard's hook command of the plugin over 10 cases and prints one table row for each.
# Usage, from anywhere inside the repository: bash baseline.sh
set -euo pipefail
repo=$(git rev-parse --show-toplevel)
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
stop=30 # seconds after which the script stops a hook that has not answered

(cd "$repo/engine" && go build -o "$dir/engine" ./cmd)
cmd=$(jq -r '.hooks.PreToolUse[].hooks[].command | select(contains(" roles builder-guard "))' \
  "$repo/plugins/trysm/hooks/hooks.json")

mkdir -p "$dir/home" "$dir/data/bin" "$dir/work/docs/playbook/works/f"
printf '# f\n\n## Units\n\n| Unit | What |\n|---|---|\n| U1 | one |\n' >"$dir/work/docs/playbook/works/f/spec.md"
env -i PATH=/usr/bin:/bin HOME="$dir/home" GIT_SSH_COMMAND=false git -C "$dir/work" init -q

none='Build it.'
valid='Spec: docs/playbook/works/f/spec.md, U1'

run() { # agent, what the prompt cites, prompt, state of the engine
  local bin="$dir/data/bin/trysm" rc=0 t0 t1 result
  rm -f "$bin"
  case $4 in
    healthy)   cp "$dir/engine" "$bin" ;;
    missing)   ;;
    'exits 1') printf '#!/bin/sh\nexit 1\n' >"$bin" ;;
    killed)    printf '#!/bin/sh\nkill -KILL $$\n' >"$bin" ;;
    hangs)     printf '#!/bin/sh\nexec sleep 600\n' >"$bin" ;;
  esac
  [ ! -e "$bin" ] || chmod 755 "$bin"
  jq -nc --arg cwd "$dir/work" --arg agent "$1" --arg prompt "$3" \
    '{hook_event_name:"PreToolUse",tool_name:"Agent",cwd:$cwd,tool_input:{description:"d",subagent_type:$agent,prompt:$prompt}}' >"$dir/in"
  t0=$(date +%s.%N)
  env -i PATH=/usr/bin:/bin HOME="$dir/home" GIT_SSH_COMMAND=false \
    CLAUDE_PLUGIN_DATA="$dir/data" CLAUDE_PLUGIN_ROOT="$repo/plugins/trysm" \
    timeout -k 2 "$stop" sh -c "$cmd" <"$dir/in" >"$dir/out" 2>"$dir/err" || rc=$?
  t1=$(date +%s.%N)
  if [ "$rc" = 124 ] || [ "$rc" = 137 ]; then result='no answer'
  elif [ "$rc" = 2 ] || grep -q '"permissionDecision":"deny"' "$dir/out"; then result=denied
  else result=allowed
  fi
  printf '| `%s` | %s | %s | %s | %s | %s |\n' "$1" "$2" "$4" "$result" "$rc" \
    "$(awk -v a="$t0" -v b="$t1" 'BEGIN { printf "%.2f", b - a }')"
}

printf 'commit %s\ncommand: %s\n\n' "$(git -C "$repo" rev-parse --short HEAD)" "$cmd"
echo '| Agent | Prompt cites | Engine | Result | Exit | Seconds |'
echo '|---|---|---|---|---|---|'
run trysm:builder 'no unit'      "$none"  healthy
run trysm:builder 'no unit'      "$none"  missing
run trysm:builder 'no unit'      "$none"  'exits 1'
run trysm:builder 'no unit'      "$none"  killed
run trysm:builder 'no unit'      "$none"  hangs
run trysm:builder 'a valid unit' "$valid" healthy
run Explore       'no unit'      "$none"  healthy
run Explore       'no unit'      "$none"  missing
run Explore       'no unit'      "$none"  'exits 1'
run Explore       'no unit'      "$none"  hangs
```
