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
  printf '%s\n' "$command" | LC_ALL=C awk -v forms='@FORMS@' -v q="'" '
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
