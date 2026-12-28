#!/bin/sh
# PreToolUse: before delivery (R14): a push, a pull request created or merged, a
# release created, edited, deleted, or uploaded to, and a gh api call that writes
# to an endpoint of pull requests, merges, or releases, or that holds a GraphQL
# mutation (ask-gh-api-1). A hook of Codex cannot ask, so it denies what
# delivers, or what it cannot read (basics-23), and says nothing only of a plain
# command whose deliveries each have a command rule, which makes Codex ask, in a
# session that read the rules and can ask (trysm-codex-15). When it cannot read
# its input, such as when awk fails, it blocks the call with status 2.
# shellcheck disable=SC1091,SC2034,SC2154 # lib.sh is sourced at run time, sets $input and reads $command.
. "${CLAUDE_PLUGIN_ROOT}/hooks/lib.sh"
command=$(field command) || command=
[ -n "$command" ] || { echo 'trysm: the hook could not read a command in its input, so this call is blocked.' >&2; exit 2; }

# gh_api_delivers: reads the words that argsof prints for each gh api call, and
# succeeds when one call delivers. A call delivers when it writes (a method
# other than GET, or a field or --input with no method) to an endpoint with a
# pulls, merge, merges, or releases segment, or when it is a graphql call with a
# mutation. What the hook cannot read counts as delivering (basics-23): a
# graphql query that is in a file (--input, query=@file) or comes from a
# substitution or a variable, and a write whose endpoint is missing or holds
# one. \002 marks such a value in the words (lib.sh).
gh_api_delivers() {
  sep=$(printf '\001'); val=$(printf '\002')
  reset_call
  while IFS= read -r w; do
    if [ "$w" = "$sep" ]; then
      call_delivers && return 0
      reset_call
      continue
    fi
    case $opt in
      method) method=$w; opt=; continue ;;
      field) opt=; field_value "$w"; continue ;;
      skip) opt=; continue ;;
    esac
    case $w in
      --method) opt=method ;;
      --method=*) method=${w#--method=} ;;
      --field|--raw-field) opt=field ;;
      --field=*|--raw-field=*) field_value "${w#*=}" ;;
      --input) input=1; mut=1; opt=skip ;;
      --input=*) input=1; mut=1 ;;
      --header|--jq|--template|--cache|--hostname|--preview) opt=skip ;;
      --*) ;;
      -?*) short_flags "${w#-}" ;;
      '') ;;
      *) if [ "$epseen" -eq 0 ]; then epseen=1; ep=${w%%\?*}; fi ;;
    esac
  done
  return 1
}

reset_call() { method=; fields=0; input=0; mut=0; ep=; epseen=0; opt=; }

# call_delivers: whether the call read so far delivers.
call_delivers() {
  case /$ep/ in
    /graphql/|*/graphql/) [ "$mut" -eq 1 ]; return ;;
  esac
  case $method in
    '') [ "$fields" -eq 1 ] || [ "$input" -eq 1 ] || return 1 ;;
    [Gg][Ee][Tt]) return 1 ;;
  esac
  case /$ep/ in
    //|*"$val"*) return 0 ;;
    */pulls/*|*/merge/*|*/merges/*|*/releases/*) return 0 ;;
  esac
  return 1
}

# short_flags <letters>: a group of short flags, such as iXPUT or if. X, f, and
# F take the rest of the group, or the next word, as their argument; so do H,
# q, t, and p, which the hook skips.
short_flags() {
  rest=$1
  while [ -n "$rest" ]; do
    c=${rest%"${rest#?}"}; rest=${rest#?}; rest=${rest#=}
    case $c in
      X) if [ -n "$rest" ]; then method=$rest; else opt=method; fi; return ;;
      f|F) if [ -n "$rest" ]; then field_value "$rest"; else opt=field; fi; return ;;
      H|q|t|p) if [ -z "$rest" ]; then opt=skip; fi; return ;;
    esac
  done
}

# field_value <key=value>: notes a field of a gh api call. A GraphQL mutation
# can be in any field, or in the query field when that comes from a file, a
# substitution, or a variable.
field_value() {
  fields=1
  key=${1%%=*}
  case $1 in
    *mutation*) mut=1 ;;
  esac
  case $key in
    *"$val"*) mut=1 ;;
    query) case ${1#*=} in @*|*"$val"*) mut=1 ;; esac ;;
  esac
}

# delivers: succeeds when $command delivers; 1 when it does not; else it cannot be read.
delivers() {
found=1
for words in 'git push' 'gh pr create' 'gh pr merge' 'gh release create' 'gh release edit' 'gh release delete' 'gh release delete-asset' 'gh release upload'; do
  # shellcheck disable=SC2086 # the words are separate arguments.
  has $words
  found=$?
  [ "$found" -eq 1 ] || break
done
if [ "$found" -eq 1 ]; then
  args=$(argsof gh api)
  found=$?
  if [ "$found" -eq 0 ]; then
    if printf '%s\n' "$args" | gh_api_delivers; then found=0; else found=1; fi
  fi
fi
  return "$found"
}
# The rest of hooks/ask.sh of Codex, after the function delivers: the table of codex_texts.go puts it there.
# shellcheck shell=sh disable=SC2154 # lib.sh sets $input, and the script this goes into sets $command.
delivers
[ $? -eq 1 ] && exit 0

# From here on the command delivers, or cannot be read: it is denied, but for a plain delivery that Codex is
# going to ask for. deny <what to do>: the text holds no double quote and no backslash.
deny() {
  printf '{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"R14: push, pull requests, merges, and releases are the owner'"'"'s decisions. %s"}}\n' "$1"
  exit 0
}

# The record that the session start wrote: whether the rules file of the plugin was there, and not empty, when
# Codex read its command rules. It does not say that Codex could read them.
id=$(field session_id)
state=
case $id in
  ''|*[!A-Za-z0-9-]*) ;;
  *) state=$(cat "${CLAUDE_PLUGIN_DATA:-}/command-rules/$id" 2>/dev/null) ;;
esac
[ "$state" = present ] ||
  deny "This session has no record of the command rules that make Codex ask for a delivery. Install them with the skill \$trysm:codex-setup, or start a new session if they were just installed; a gh api call that delivers is denied even then: use the gh pr or gh release command that does the same, and when none does, the person runs it."

# Codex names a policy that asks default, and never bypassPermissions; what else is not known to ask.
mode=$(field permission_mode)
[ "$mode" = default ] ||
  deny "This session cannot ask, since its approval policy is \`never\`, or one the hook does not know: the person runs the command, or starts a session that asks."

notplain="Codex asks only for a plain command, and this one is not. Run the delivery as one such as \`git push origin main\`: from the repository's folder, set as the working directory of the call and not with -C, options after the verb, no redirection, variable, substitution or assignment, and a long body in a file with --body-file. In place of gh api, use the gh pr or gh release command that does the same; when none does, the person runs it."

# plain_rest: succeeds when $command is made of simple commands of literal words joined by &&, ||, ;, | or a
# new line, and prints those that do not start with the words of a command rule. It is narrower than what Codex
# compares its rules with (shell-command/src/bash.rs): what is not listed here is not plain.
plain_rest() {
  printf '%s\n' "$command" | LC_ALL=C awk -v forms='git push|gh pr create|gh pr merge|gh release create|gh release edit|gh release delete|gh release delete-asset|gh release upload' -v q="'" '
    # word: ends the word being read. The name of a command is bare, and no reserved word of the shell.
    function word() {
      if (!inword) return
      # Codex reads adjacent quoted parts as one concatenation, and compares no rule when it is empty.
      if (cur == "" && quoted > 1) exit 1
      if (!nw) {
        if (quoted || cur !~ name || cur !~ /[A-Za-z]/ || cur in reserved) exit 1
        start = at
      }
      words[++nw] = cur; cur = ""; inword = 0; quoted = 0
    }
    # simple: ends the simple command that stops before the character "end".
    function simple(end,    i, j, n, f) {
      for (i = 1; i <= nf; i++) {
        n = split(form[i], f, " ")
        for (j = 1; j <= n && j <= nw && words[j] == f[j]; j++) ;
        if (j > n) break
      }
      if (i > nf) print substr(text, start, end - start)
      nw = 0; need = 0
    }
    BEGIN {
      # Strings, so that the slash needs no backslash: busybox reads one in brackets as a character of its own.
      name = "^[A-Za-z_./][A-Za-z0-9_./-]*$"; bare = "^[A-Za-z0-9_./:,@+%=-]$"
      nf = split(forms, form, "|")
      split("if then else elif fi for while until do done case esac in function select time coproc declare typeset export readonly local unset unsetenv", r, " ")
      for (i in r) reserved[r[i]] = 1
    }
    { text = text (NR > 1 ? "\n" : "") $0 }
    END {
      len = length(text)
      for (i = 1; i <= len; i++) {
        c = substr(text, i, 1)
        if (c ~ bare) {
          if (!inword) { if (c == "=") exit 1; inword = 1; at = i }
          cur = cur c
          continue
        }
        if (c == q || c == "\"") {
          j = index(substr(text, i + 1), c)
          if (!j) exit 1
          s = substr(text, i + 1, j - 1)
          if (c == "\"" && s ~ /[$`\\]/) exit 1
          if (!inword) { inword = 1; at = i }
          cur = cur s; quoted++; i += j
          continue
        }
        word()
        if (c == " " || c == "\t") continue
        if (c == "\n") { if (nw) simple(i); continue }
        op = substr(text, i, 2)
        if (op != "&&" && op != "||") { if (c != ";" && c != "|") exit 1; op = c }
        if (!nw) exit 1
        simple(i); need = (op != ";"); i += length(op) - 1
      }
      word()
      if (nw) simple(len + 1)
      if (need) exit 1
    }'
}

# field drops a \r and does not decode \b, \f and \u, so a command with one of them is not the one that runs.
# decodes: whether the command in the input holds none. A backslash of the command is written as two.
decodes() {
  printf '%s' "$input" | awk '
    { text = text $0 }
    END {
      key = "\"command\""
      i = index(text, key); if (!i) exit 1
      rest = substr(text, i + length(key)); sub(/^[ \t]*:[ \t]*"/, "", rest)
      for (j = 1; j <= length(rest); j++) {
        c = substr(rest, j, 1)
        if (c == "\"") exit 0
        if (c == "\\") { j++; if (index("bfru", substr(rest, j, 1))) exit 1 }
      }
    }'
}
decodes || deny "$notplain"
command=$(plain_rest) || deny "$notplain"
# What is left once the deliveries that have a rule are out must not deliver.
delivers
[ $? -eq 1 ] || deny "$notplain"
