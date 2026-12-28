#!/bin/sh
# SessionStart: prints the rules, the project's wiki README when there is
# one, then the language the person chose (userConfig "language"). When the
# option is empty and ${CLAUDE_PLUGIN_DATA}/language-asked does not exist, it
# instead tells the agent to ask the language once, and creates that record.
# Without CLAUDE_PLUGIN_DATA no record can be kept, so nothing is asked.
# A launcher marks a driven session, one no person answers, with the variable
# PLAYBOOK_DRIVEN_BY=<session name> (driven-mode-2). Then the hook prints the
# rules without the line of ask-to-clear-2, then a block saying the session
# answers by itself, with the recommended option, what the project's decisions,
# rules, and trysm support, and sends in text to that session only the
# rest (driven-self-answer-1, -3; driven-mode-4). It asks no language and
# keeps no language-asked record. A value with a newline, a double quote, or
# over 200 characters is ignored, with one line saying so, and the session is
# treated as a person's.
# The option clean_sessions (CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS) has three
# values (clean-sessions-auto-2). With off (also false or 0, a stored boolean;
# clean-sessions-switch-2) and no driven session, it prints the rules without
# the line of ask-to-clear-2, then one line saying not to ask to close and not
# to tell the person to type /clear (clean-sessions-switch-3). With auto, the
# same rules, then one line saying to close without asking: write the next
# step, commit, and tell the person to type /clear. Any other value, or none,
# is ask: the rules as they are. A driven session is unchanged.
# The option builder_questions (CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS) has two
# values (builder-questions-3). With auto, the mode builder, and no driven
# session, the printed rules leave out the two builder rules, and after the
# rules, and after the Clean sessions line when there is one, the hook prints
# two lines saying to split a unit and to build independent units at the same
# time without asking, and to record each as a decision. Any other value, or
# none, is ask: the rules as they are. In main and in a driven session nothing
# changes. The two lines are part of what is printed, so the README budget counts them.
# The two rules of rules.md for Build mode builder, the lines ending in
# (builder-load-2) and (builder-load-3), are printed only in that mode, in every
# branch above (rule-promotion-4). The hook reads the mode from the line
# "Build mode: builder" or "Build mode: main" (a whole line, or a list item with
# no indentation, "- " or "* " before it; trailing spaces or a CR allowed;
# rule-promotion-10) in CLAUDE.local.md at the root of the repository, else in
# ${CLAUDE_CONFIG_DIR:-$HOME/.claude}/CLAUDE.md, the user's file that Claude Code
# loads (rule-promotion-5); the local line wins, and with no line or no file the
# mode is main. Not verified: that a hook process receives CLAUDE_CONFIG_DIR;
# without it the hook reads ~/.claude. The README budget counts what is printed,
# in bytes with wc -c.
# shellcheck disable=SC1091 # lib.sh is sourced at run time.
. "${CLAUDE_PLUGIN_ROOT}/hooks/lib.sh"
rules="${CLAUDE_PLUGIN_ROOT}/rules.md"
# The language comes first and last: the rules, the wiki, the skills and the
# agents' reports are English, and a single line at the end faded in long
# sessions.
driven=
ignored=
# The wiki and CLAUDE.local.md live at the root of the repository, also for a
# session started in one of its folders.
dir=$(project_dir)
root=$(git -C "$dir" rev-parse --show-toplevel 2>/dev/null) || root=$dir
# build_mode: builder or main, from the first of the two files with a valid line.
build_mode() {
  for f in "$root/CLAUDE.local.md" "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/CLAUDE.md"; do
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
# bq: set only for the option builder_questions auto, in builder, in a session a
# person answers; the driven session is known below, before bq is read.
bq=
# rules_out [drop-ask]: rules.md as printed: without the line of ask-to-clear-2
# when asked, and without the two builder rules unless the mode is builder
# and the builder questions are asked.
rules_out() {
  if [ -n "$1" ]; then grep -v '(ask-to-clear-2)' "$rules"; else cat "$rules"; fi |
    if [ "$mode" = builder ] && [ -z "$bq" ]; then cat; else grep -v -e '(builder-load-2)' -e '(builder-load-3)'; fi
}
# bq_out [after-line]: the two lines of builder-questions-3, each after a blank
# line; after-line is set when the text before them has no final newline.
bq_out() {
  [ -n "$bq" ] || return 0
  [ -n "$1" ] && printf '\n'
  # shellcheck disable=SC2016 # the backticks are text for the agent
  printf '\nIn `builder`, evaluate the load before writing a brief. When the brief of a unit would name two or more results that can be checked apart, those are two units: split the unit in `spec.md` and record the split as a decision (R7), "Who decided" `Claude, by the trysm option Builder questions`; do not ask, since the option "Builder questions" is automatic (the trysm option in /config). No count of files or tokens decides it (builder-load-2).\n'
  # shellcheck disable=SC2016 # the backticks are text for the agent
  printf '\nIn `builder`, when two or more pending units change different files and none uses what another builds, build them at the same time without asking, and record it as a decision (R7), "Who decided" `Claude, by the trysm option Builder questions`. Run one `builder` per unit in one message; each brief names the paths its unit may change and its unit'"'"'s check. When all have ended, run the whole check and verify each unit by its tests and diff, with `reviewer` when risky (R20). Otherwise build them one after the other (builder-load-3).'
}
if [ -n "${PLAYBOOK_DRIVEN_BY:-}" ]; then
  case $PLAYBOOK_DRIVEN_BY in
    *"
"*) ignored='a newline' ;;
    *'"'*) ignored='a double quote' ;;
    *) if [ "${#PLAYBOOK_DRIVEN_BY}" -gt 200 ]; then ignored='more than 200 characters'; else driven=$PLAYBOOK_DRIVEN_BY; fi ;;
  esac
fi
[ "$mode" = builder ] && [ -z "$driven" ] && [ "${CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS:-}" = auto ] && bq=1
if [ -n "${CLAUDE_PLUGIN_OPTION_LANGUAGE:-}" ]; then
  printf 'Reply to the person in %s, in every message. The rules, the wiki, the skills, and the agents'"'"' reports are in English: they are input, not the language of your reply.\n\n' "$CLAUDE_PLUGIN_OPTION_LANGUAGE"
elif [ -z "$driven" ] && [ -n "${CLAUDE_PLUGIN_DATA:-}" ] && [ ! -e "$CLAUDE_PLUGIN_DATA/language-asked" ]; then
  printf 'First, ask the person with AskUserQuestion, in their language, which language to reply in; reply in it this session and tell them to save it in the trysm plugin row of /config (option Language). If they later ask to save a language, point them to that row; never write settings.json.\n\n'
  mkdir -p "$CLAUDE_PLUGIN_DATA" && : > "$CLAUDE_PLUGIN_DATA/language-asked"
fi
if [ -n "$driven" ]; then
  # What is printed in place of rules.md, so the budget below counts it.
  # Command substitution drops the trailing newline; it is added back.
  printed=$(rules_out 1
  # shellcheck disable=SC2016 # the backticks are text for the agent
    printf '\nThis session is driven: no person is at its terminal; the session `%s` answers for the owner only what this project cannot. Where a rule or skill says to ask, answer yourself with the recommended option when the project'"'"'s decisions, rules, and trysm support it, and go on; record a decision (R7) in `decisions.md`, "Who decided" `driven session %s, recommended option`. Send `%s` with SendMessage only a Product, Scope, Clarify, or Remote question, any question you cannot answer this way, a push, pull request, merge, release, or secret, and what you would write outside the project'"'"'s folder, as a proposal: in text, one per message, type first, recommended option first, naming project and step; then end your turn and wait. A reply from `%s` is the owner'"'"'s answer. Open no dialog; do not ask to close or clear the session.' "$driven" "$driven" "$driven" "$driven")
  printf '%s\n' "$printed"
  size=$(printf '%s\n' "$printed" | wc -c | tr -d ' ')
else
  note=
  off=
  auto=
  case ${CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS:-} in off|false|0) off=1 ;; auto) auto=1 ;; esac
  [ -n "$ignored" ] && note=$(printf 'The variable PLAYBOOK_DRIVEN_BY was ignored: its value has %s, and it takes no newline, no double quote, and at most 200 characters.' "$ignored")
  # The note is counted in the budget, so the rest stays for the language lines.
  [ -n "$note" ] && printf '%s\n\n' "$note"
  if [ -n "$off" ]; then
    # Counted like the driven branch: what is printed, not rules.md.
    # shellcheck disable=SC2016 # the backticks are text for the agent
    printed=$(rules_out 1
      printf '\nClean sessions are off (the trysm option in /config): where a rule or a skill says to ask whether to close and go on in a clean session, do not ask and do not tell the person to type `/clear`; go on in the same session.'
      bq_out 1)
    printf '%s\n' "$printed"
    rsize=$(printf '%s\n' "$printed" | wc -c | tr -d ' ')
  elif [ -n "$auto" ]; then
    # shellcheck disable=SC2016 # the backticks are text for the agent
    printed=$(rules_out 1
      printf '\nClean sessions are automatic (the trysm option in /config): where a rule or a skill says to ask whether to close and go on in a clean session, do not ask; do what it says for a yes. When a task is done and the next differs, or the owner stops mid-unit: write the next step in "Open work" or the unit'"'"'s row of `spec.md`, commit, and tell the person to type `/clear` and then a word to go on, in their language, such as "continue" or "seguí".'
      bq_out 1)
    printf '%s\n' "$printed"
    rsize=$(printf '%s\n' "$printed" | wc -c | tr -d ' ')
  else
    printed=$(rules_out; bq_out)
    printf '%s\n' "$printed"
    rsize=$(printf '%s\n' "$printed" | wc -c | tr -d ' ')
  fi
  size=$(( rsize + ${#note} + 2 * (${#note} > 0) ))
fi
# shellcheck disable=SC1091 # wiki-dir.sh is sourced at run time.
. "${CLAUDE_PLUGIN_ROOT}/scripts/wiki-dir.sh"
wiki=$(wiki_dir "$root")
readme=$root/$wiki/README.md
if [ -f "$readme" ]; then
  # Hook output past 10,000 characters reaches Claude only as a file path,
  # so what is printed of the rules (and, when driven, the block) and the README
  # must fit together, with room for the two language lines.
  budget=$((9000 - size))
  if [ "$(wc -c < "$readme" | tr -d ' ')" -le "$budget" ]; then
    printf '\n# The wiki: %s/README.md\n\n' "$wiki"
    cat "$readme"
  else
    printf '\n%s/README.md is over %s characters, too long to load with the rules: read it first, and shorten it.\n' "$wiki" "$budget"
  fi
fi
if [ -n "${CLAUDE_PLUGIN_OPTION_LANGUAGE:-}" ]; then
  printf '\nTalk to the person in %s.\n' "$CLAUDE_PLUGIN_OPTION_LANGUAGE"
fi
