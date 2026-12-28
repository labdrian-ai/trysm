#!/bin/sh
# PreToolUse: asks before delivery (R14): a push, a pull request created or
# merged, a release created, edited, deleted, or uploaded to, and a gh api call
# that writes to an endpoint of pull requests, merges, or releases, or that
# holds a GraphQL mutation (ask-gh-api-1). The "if" filters of hooks.json also
# let through commands that hold $(), backticks, or $VAR, so this hook asks only
# when the command itself delivers. When it cannot read the command, such as
# when awk fails, it asks too (basics-23).
# shellcheck disable=SC1091,SC2034 # lib.sh is sourced at run time and reads $command.
. "${CLAUDE_PLUGIN_ROOT}/hooks/lib.sh"
command=$(field command)
reason='R14: push, pull requests, merges, and releases are the owner'"'"'s decisions. Confirm this one.'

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

found=1
for words in 'git push' 'gh pr create' 'gh pr merge' 'gh release create' 'gh release edit' \
  'gh release delete' 'gh release delete-asset' 'gh release upload'; do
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
[ "$found" -eq 1 ] && exit 0
[ "$found" -eq 0 ] || reason='R14: the hook could not read this command. Confirm that it does not push, open or merge a pull request, publish a release, or call gh api to do so.'
printf '{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"%s"}}\n' "$reason"
