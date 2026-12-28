#!/bin/sh
# SessionStart: inside a git repository, recommends $trysm:audit while the
# project has no trysm wiki, or its wiki has no line "Last audit:". The
# message goes out as a systemMessage, which the person sees, and as context
# for the agent. Outside a git repository it prints nothing.
# shellcheck disable=SC1091 # lib.sh is sourced at run time.
. "${CLAUDE_PLUGIN_ROOT}/hooks/lib.sh"
dir=$(project_dir)
root=$(git -C "$dir" rev-parse --show-toplevel 2>/dev/null) || exit 0
# shellcheck disable=SC1091 # wiki-dir.sh is sourced at run time.
. "${CLAUDE_PLUGIN_ROOT}/scripts/wiki-dir.sh"
readme=$root/$(wiki_dir "$root")/README.md
if [ ! -f "$readme" ]; then
  message='No trysm wiki: run $trysm:audit to adopt this project, or $trysm:define to start a new one.'
elif ! grep -q '^Last audit:' "$readme"; then
  message='This trysm wiki has no audit yet: run $trysm:audit.'
else
  exit 0
fi
printf '{"systemMessage":"%s","hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"%s"}}\n' "$message" "$message"
