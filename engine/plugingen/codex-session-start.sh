#!/bin/sh
# SessionStart of the plugin for Codex (trysm-codex-14): prints the rules, the folder of the plugin, where its
# command is, and the README of the project's wiki, and records whether the command rules of trysm were there.
#
# The build mode is the line "Build mode: builder" or "Build mode: main" (a whole line, or a list item with no
# indentation, "- " or "* " before it; trailing spaces or a CR allowed) in AGENTS.md at the root of the
# repository, else in ${CODEX_HOME:-$HOME/.codex}/AGENTS.md; the project's line wins, and with no line or no
# file the mode is main. The two rules of rules.md that end in (builder-load-2) and (builder-load-3) are
# printed only in builder. With the argument build-mode the script prints the mode and nothing else, for the
# hook of hooks/shell.json that names the builder, so that both read it alike.
#
# The record: the file ${CLAUDE_PLUGIN_DATA}/command-rules/<session_id>, one line, "present" or "absent":
# whether ${CODEX_HOME:-$HOME/.codex}/rules/trysm.rules was there, a file that is not empty, when Codex read its
# command rules for the session, so it is written on source startup, resume, clear and fork, and never on compact. A reader takes
# no file, and anything but "present", as absent. Records older than 30 days are removed as one is written.
#
# budget is the largest README that is printed, in bytes; a longer one is named instead. It is above what the
# rules leave a README in the plugin for the other program, so any that loads there loads here. The hook's
# additionalContextLimit in hooks/shell.json, in tokens of 4 bytes, has to hold the rules, this budget and the
# folder of the plugin; a test pins the two.
budget=9000
# shellcheck disable=SC1091 # lib.sh is sourced at run time.
. "${CLAUDE_PLUGIN_ROOT}/hooks/lib.sh"
codex=${CODEX_HOME:-$HOME/.codex}
# The wiki and AGENTS.md live at the root of the repository, also for a session started in one of its folders.
dir=$(project_dir)
root=$(git -C "$dir" rev-parse --show-toplevel 2>/dev/null) || root=$dir

# build_mode: builder or main, from the first of the two files with a valid line.
build_mode() {
  for f in "$root/AGENTS.md" "$codex/AGENTS.md"; do
    [ -f "$f" ] || continue
    m=$(grep -E '^([-*][[:space:]]+)?Build mode: (builder|main)[[:space:]]*$' "$f" | head -n 1 | sed -E 's/^[-*][[:space:]]+//')
    case $m in
      'Build mode: builder'*) echo builder; return ;;
      'Build mode: main'*) echo main; return ;;
    esac
  done
  echo main
}
mode=$(build_mode)
if [ "${1:-}" = build-mode ]; then
  echo "$mode"
  exit 0
fi

record() {
  case $(field source) in startup|resume|clear|fork) ;; *) return ;; esac
  id=$(field session_id)
  case $id in ''|*[!A-Za-z0-9-]*) return ;; esac
  [ -n "${CLAUDE_PLUGIN_DATA:-}" ] || return
  records=$CLAUDE_PLUGIN_DATA/command-rules
  state=absent
  [ -f "$codex/rules/trysm.rules" ] && [ -s "$codex/rules/trysm.rules" ] && state=present
  mkdir -p "$records"
  # Removed first, so that no older "present" outlives a write that fails; where the folder does not let it
  # be removed, the write replaces what it holds.
  rm -f "$records/$id"
  printf '%s\n' "$state" > "$records/$id"
  find "$records" -type f -mtime +30 ! -name "$id" -exec rm -f {} +
}
# A record that cannot be written does not stop what follows.
record 2>/dev/null

if [ "$mode" = builder ]; then
  cat "${CLAUDE_PLUGIN_ROOT}/rules.md"
else
  grep -v -e '(builder-load-2)' -e '(builder-load-3)' "${CLAUDE_PLUGIN_ROOT}/rules.md"
fi
# shellcheck disable=SC2016 # the backticks are text for the agent
printf '\nThe folder of the trysm plugin is `%s`: it is what the skills write as `<plugin>`.' "$CLAUDE_PLUGIN_ROOT"
# Codex puts no bin/ of a plugin on the PATH, and what a hook says names the command (trysm-codex-19).
# shellcheck disable=SC2016 # the backticks are text for the agent
printf ' `trysm` in a command, as in what a hook says, is that folder'"'"'s `bin/trysm`, which Codex does not put on the PATH.\n'
# shellcheck disable=SC1091 # wiki-dir.sh is sourced at run time.
. "${CLAUDE_PLUGIN_ROOT}/scripts/wiki-dir.sh"
wiki=$(wiki_dir "$root")
readme=$root/$wiki/README.md
if [ -f "$readme" ]; then
  if [ "$(wc -c < "$readme" | tr -d ' ')" -le "$budget" ]; then
    printf '\n# The wiki: %s/README.md\n\n' "$wiki"
    cat "$readme"
  else
    printf '\n%s/README.md is over %s characters, too long to load with the rules: read it first, and shorten it.\n' "$wiki" "$budget"
  fi
fi
