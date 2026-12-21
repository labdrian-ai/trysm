#!/bin/sh
# PostToolUse of AskUserQuestion: stores each answered dialog (dialog-learning-2).
# It appends one line to $CLAUDE_PLUGIN_DATA/dialogs.jsonl: the UTC time and the
# hook's input as it arrived, with raw newlines removed (in valid JSON they are
# only whitespace). It parses nothing, but before writing it covers what looks
# like a secret with [redacted] (review-5-8-1) through scripts/redact.sed, which
# keeps the line valid JSON and is shared with import-dialogs.sh. The filter is
# best-effort: a secret of an unknown shape is kept. If the filter file is
# missing or sed fails, it writes nothing, since a line with a secret is worse
# than a missing line. With no data folder it writes nothing.
# With the variable PLAYBOOK_CAPTURE exactly `off` (set in the env key of a
# settings file) it writes nothing, not even the data folder, and exits 0
# before it reads the input (review-5-8-3); any other value or none keeps it on.
# It always exits 0 and prints nothing, so it never blocks an answer. Two
# sessions answering at the same moment may interleave a long line (dialog-learning-8).
[ "${PLAYBOOK_CAPTURE:-}" = off ] && exit 0
dir=${CLAUDE_PLUGIN_DATA:-}
filter=$(dirname "$0")/../scripts/redact.sed
[ -r "$filter" ] || filter=${CLAUDE_PLUGIN_ROOT:-}/scripts/redact.sed
if [ -n "$dir" ] && mkdir -p "$dir" 2>/dev/null; then
  input=$(tr -d '\n\r')
  if [ -r "$filter" ]; then
    input=$(printf '%s' "$input" | LC_ALL=C sed -E -f "$filter" 2>/dev/null)
  else
    input=
  fi
  time=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  [ -n "$input" ] && printf '{"time":"%s","input":%s}\n' "$time" "$input" >> "$dir/dialogs.jsonl" 2>/dev/null
fi
exit 0
