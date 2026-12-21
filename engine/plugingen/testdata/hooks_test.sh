#!/bin/sh
# Tests of the hooks of plugins/trysm, adapted from tests/hooks_test.sh of andresfrei/playbook v5.11.5 (MIT; trysm-standalone-1):
# the plugin id and the names in what the hooks print follow trysm, and the plugin and the repository come from the
# environment (PLUGIN_ROOT, REPO_ROOT). Run by hooks_suite_test.go.
# shellcheck disable=SC2015,SC2016
real=${REPO_ROOT:?}
CLAUDE_PLUGIN_ROOT=${PLUGIN_ROOT:?}; export CLAUDE_PLUGIN_ROOT
hooks=$CLAUDE_PLUGIN_ROOT/hooks
# The hooks read their input from stdin; a run with no input gets an empty one.
exec </dev/null
tmp=$(mktemp -d) || exit 1
trap 'rm -rf "$tmp"' EXIT
# The owner's ~/.claude/CLAUDE.md and this repository's CLAUDE.local.md hold
# "Build mode: builder", so no case reads them: each runs with a home folder and
# a project folder of the test, and CLAUDE_CONFIG_DIR unset (rule-promotion-4).
mkdir -p "$tmp/home/.claude" "$tmp/project"
HOME=$tmp/home; export HOME
unset CLAUDE_CONFIG_DIR CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS
cd "$tmp/project" || exit 1
# This repository's README, in a repository of the test, in Build mode builder:
# the mode this repository uses and the one with the least room for the README.
thisrepo=$tmp/thisrepo
mkdir -p "$thisrepo/docs/playbook"
cp "$real/docs/playbook/README.md" "$thisrepo/docs/playbook/README.md"
printf 'Build mode: builder\n' > "$thisrepo/CLAUDE.local.md"
# main_rules: rules.md as the hook prints it without Build mode builder.
main_rules() { grep -v -e '(builder-load-2)' -e '(builder-load-3)' "$CLAUDE_PLUGIN_ROOT/rules.md"; }
failed=0
ok() { printf 'ok %s\n' "$1"; }
bad() { printf 'not ok %s: %s\n' "$1" "$2"; failed=1; }

# A repository with a valid wiki, committed.
repo=$tmp/repo
mkdir -p "$repo/docs/playbook/works/a"
printf '# W\n' > "$repo/docs/playbook/README.md"
printf '| ID | Date | Decision | Who | Their words |\n|---|---|---|---|---|\n| a-1 | d | x | O | "yes" |\n' > "$repo/docs/playbook/works/a/decisions.md"
git -C "$repo" init -q && git -C "$repo" add -A && git -C "$repo" -c user.name=t -c user.email=t@t commit -qm init

commit() { # commit <cwd> <command>
  printf '{"cwd":"%s","tool_input":{"command":"%s"}}' "$1" "$2" | sh "$hooks/commit-check.sh"
}

out=$(commit "$repo" "git commit -m x")
[ -z "$out" ] && ok "clean wiki: silent" || bad "clean wiki" "$out"

printf '[x](gone.md)\n' >> "$repo/docs/playbook/README.md"
out=$(commit "$repo" "git commit -m x")
case $out in *'"deny"'*gone.md*) ok "broken wiki: deny" ;; *) bad "broken wiki" "$out" ;; esac

out=$(commit "$tmp" "cd repo && git commit -m x")
case $out in *'"deny"'*) ok "cd <dir>: found" ;; *) bad "cd <dir>" "$out" ;; esac

out=$(commit "/" "git -C $repo commit -m x")
case $out in *'"deny"'*) ok "git -C <dir>: found" ;; *) bad "git -C <dir>" "$out" ;; esac

out=$(commit "$repo" "git -C $repo commit -m \\\"fix: push\\\"")
case $out in *'"deny"'*) ok "broken wiki, commit message naming push: deny" ;; *) bad "commit message naming push" "$out" ;; esac

# A quoted folder, as Claude often writes it, and a folder with a space.
cp -R "$repo" "$tmp/my repo"
for c in "cd 'repo' && git commit -m x" "cd '$repo' && git commit -m x" 'cd \"repo\" && git commit -m x' \
  "cd 'my repo' && git commit -m x" 'cd my\\ repo && git commit -m x' "git -C 'my repo' commit -m x" \
  "cd '$tmp' && git -C 'my repo' commit -m x"; do
  case $(commit "$tmp" "$c") in *'"deny"'*) ok "broken wiki: $c" ;; *) bad "broken wiki: $c" "no deny" ;; esac
done

# A value with a quote inside it, and a folder the hook cannot resolve.
for c in "git -c user.name='Andres Frei' commit -m x" "sh -c 'git add -A && git commit -m x'" \
  "# Don't stage the lockfile\\ngit add src && git commit -m x\\n# now it's safe" 'git -C \"$(git rev-parse --show-toplevel)\" commit -m x' \
  'git -C \"$root\"/. commit -m x'; do
  case $(commit "$repo" "$c") in *'"deny"'*) ok "broken wiki: $c" ;; *) bad "broken wiki: $c" "no deny" ;; esac
done

out=$(commit "$repo" 'for f in $(ls); do cat $f; done')
[ -z "$out" ] && ok "broken wiki, not a commit: silent" || bad "broken wiki, not a commit" "$out"

out=$(commit "$tmp" "git commit -m x")
[ -z "$out" ] && ok "not a repository: silent" || bad "not a repository" "$out"

# ask.sh asks only for a command that delivers. The "if" filters also let
# through any command with $(), backticks, or $VAR.
ask() { printf '{"tool_input":{"command":"%s"}}' "$1" | sh "$hooks/ask.sh"; }
for c in 'git push origin main' 'cd x && git push' 'git -C ../a push -u origin b' 'gh pr create --fill' \
  'gh -R o/r pr merge 3' 'gh release create v1' 'echo hi\ngit push' 'gh release upload v1 a.tgz' \
  'timeout 120 git push origin main' 'timeout -s KILL 5m git push' 'nohup git push' 'nice -n 10 git push' \
  'stdbuf -oL git push' 'command git push' 'echo main | xargs git push origin' 'git --no-pager push' \
  'git -c push.default=current push' 'FOO=1 git push' 'if git push; then echo ok; fi' \
  "git -C 'my repo' push" 'git -C \"my own repo\" push origin main' 'git -C my\\ repo push' "gh -R 'o/r' pr merge 3" \
  'gh api repos/o/r/pulls -f title=x' 'gh api -X PUT repos/o/r/pulls/5/merge' 'gh api repos/o/r/releases -f tag_name=v1' \
  'gh api --method POST repos/o/r/pulls' 'gh api repos/o/r/merges -f base=main' \
  "gh api graphql -f query='mutation { mergePullRequest(input: {pullRequestId: 1}) }'" \
  'gh api -XPUT repos/o/r/pulls/5/merge' 'gh api --method=POST repos/o/r/releases' 'gh -R o/r api repos/o/r/pulls -f title=x' \
  'gh api -H \"Accept: x\" repos/o/r/pulls/5/merge -X PUT' 'gh api repos/o/r/pulls --input body.json' \
  'gh api graphql --input q.json' 'gh api graphql -F query=@m.graphql' 'gh api repos/o/r/labels; gh api repos/o/r/pulls -f title=x' \
  'bash -c \"gh api repos/o/r/releases -f tag_name=v1\"' 'gh api repos/o/r/pulls?draft=1 -f title=x'; do
  case $(ask "$c") in *'"permissionDecision":"ask"'*) ok "ask: $c" ;; *) bad "ask: $c" "did not ask" ;; esac
done
for c in 'for f in $(ls); do cat $f; done' 'git status --porcelain' 'echo git push' 'gh release view v1' \
  'cat "$f" | grep push' 'git log -n 3' 'git stash push -u -m wip' 'git commit -m \"fix: ask before push\"' \
  'command -v git' 'gh issue create --title \"pr create\"' 'git log --grep push' "git -C 'my repo' stash push" \
  'gh api repos/o/r/pulls' 'gh api repos/o/r/releases/latest' 'gh api repos/o/r/issues/1/labels -f labels[]=bug' \
  "gh api graphql -f query='query { viewer { login } }'" 'gh api -X GET repos/o/r/pulls -f state=open' \
  'gh api -X GET repos/o/r/pulls -F per_page=5' 'gh api repos/o/r/issues -f title=x' 'gh api user' \
  'gh api repos/o/r/issues/1/comments -f body=\"see pulls/5\"' 'gh api repos/o/r/pulls | jq .' \
  'echo gh api repos/o/r/pulls -f title=x' 'gh api graphql -f query=\"query { viewer { login } }\"'; do
  out=$(ask "$c")
  [ -z "$out" ] && ok "silent: $c" || bad "silent: $c" "$out"
done

# Quotes, substitutions, and heredocs; one command a line, escaped as JSON.
while IFS= read -r c; do
  case $(ask "$c") in *'"permissionDecision":"ask"'*) ok "ask: $c" ;; *) bad "ask: $c" "did not ask" ;; esac
done <<'CASES'
git -C \"$repo\"/sub push origin main
gh -R \"$owner\"/repo pr merge 3
git -C 'R&D docs' push
git -C 'my repo (old)' push
git -C 'my repo ' push
git -c http.extraheader=\"AUTHORIZATION: basic x\" push
git --git-dir='my repo/.git' push
GIT_SSH_COMMAND='ssh -i key' git push
git -C \"$(pwd)\" push
git -C \"$(git rev-parse --show-toplevel)\" push -u origin b
echo \"$(git push)\"
echo `git push`
{ git push; }
(cd x && git push)
git \\\n  push origin main
git commit -m \"$(cat <<'EOF'\ndon't stop (yet\nEOF\n)\" && git push
cat <<EOF > notes.txt\nit's here\nEOF\ngit push
git commit -m \"it's done && git push
bash -c \"cd repo && git push origin main\"
sh -c 'git add -A && git commit -m x && git push'
bash -lc 'eval \"gh pr merge 3 --squash\"'
env GIT_TERMINAL_PROMPT=0 git push origin main
env -u GIT_DIR git push
sudo -u deploy git push
git tag -l 'v*' | xargs -n 1 git push origin
git branch --format='%(refname:short)' | xargs -I{} git push origin {}
bash <<'EOF'\ncd repo\ngit push\nEOF
ssh host bash -s <<EOF\ngit push origin main\nEOF
# Let's ship it\ngit push origin main\n# that's all
/usr/bin/git push
git push>/dev/null
git push 2>&1 | tail -3
timeout \"$T\" git push
time -p git push
command -p git push
gh api graphql -f query='\n  mutation { mergePullRequest(input: {pullRequestId: 1}) }'
gh api graphql -f query=\"$(cat <<'EOF'\nmutation { mergePullRequest(input: {}) }\nEOF\n)\"
gh api graphql -f query=\"$(cat m.graphql)\"
gh api graphql -f query=\"$Q\"
gh api graphql -f query=$Q
gh api graphql -f query=`cat m.graphql`
gh api -X PUT \"$ep\"
gh api \"$ep\" -f x=1
gh api repos/$o/$r/issues/1 -X PUT
xargs gh api -X PUT
echo repos/o/r/pulls/5/merge | xargs gh api -X PUT
gh api -iXPUT repos/o/r/pulls/5/merge
gh api repos/o/r/pulls -if title=x
gh api repos/o/r/pulls -ifx=1
gh api repos/o/r/pulls/5/merge 2>&1 -X PUT
gh api repos/o/r/pulls -f title=x &>/dev/null
gh api repos/o/r/pulls -f title=x >/dev/null 2>&1
echo repos/o/r/pulls | xargs -I{} gh api {} -f title=x
xargs -I EP gh api -X POST EP
xargs -i gh api {} -X PUT
xargs --replace=EP gh api EP --input body.json
echo repos/o/r/pulls | xargs gh api -f title=x
sudo xargs -n 1 gh api -X PUT
gh api graphql -f query=$'\\x6dutation{x}'
gh api -X POST $'repos/o/r/\\x70ulls'
gh api -X POST $'repos/o/r/pulls' 
CASES
while IFS= read -r c; do
  out=$(ask "$c")
  [ -z "$out" ] && ok "silent: $c" || bad "silent: $c" "$out"
done <<'CASES'
git commit -m \"x; git push\"
git commit -m 'docs: git push asks'
echo \"git push\"
git -c user.name='Andres Frei' commit -m x
cat <<EOF\ngit push\nEOF
git commit -m \"$(cat <<'EOF'\nfix: ask before git push\n\ngh pr create is asked too\nEOF\n)\"
git -C 'my repo' log --grep \"gh pr merge\"
bash -c \"echo git push\"
ls # git push
# git push\nls
env | grep GIT
sudo -u deploy git status
gh api repos/o/r/issues/1/labels -f labels[]=bug graphql
gh api repos/o/r/issues/1/labels -f labels[]=bug > out/graphql
gh api graphql -f query='query($o: String!) { repository(owner: $o) { id } }' -f o=x
gh api graphql -f query='query { viewer { login } }' -f owner=\"$o\"
gh api repos/o/r/issues -f title=\"$t\"
gh api -X GET \"$ep\"
gh api \"$ep\"
gh api repos/o/r/pulls 2>&1
gh api repos/o/r/pulls > pulls.json
gh api repos/o/r/issues/1/labels -f labels[]=bug 2>&1 | tail -3
xargs gh api repos/o/r/pulls
echo repos/o/r/pulls | xargs gh api
xargs -I{} gh api {} -X GET
gh api repos/o/r/issues -X GET $'x'
CASES

# When the hook cannot read the command, it asks; and a hook that fails blocks.
mkdir -p "$tmp/noawk"
printf '#!/bin/sh\nexit 2\n' > "$tmp/noawk/awk"
chmod +x "$tmp/noawk/awk"
out=$(printf '{"tool_input":{"command":"ls"}}' | PATH="$tmp/noawk:$PATH" sh "$hooks/ask.sh" 2>/dev/null)
case $out in *'"permissionDecision":"ask"'*'could not read'*) ok "ask: awk fails" ;; *) bad "ask: awk fails" "$out" ;; esac
[ "$(grep -c 'ask.sh' "$hooks/hooks.json")" = "$(grep -c '"onFailure": "block"' "$hooks/hooks.json")" ] &&
  ok "hooks.json: each ask.sh entry blocks on failure" || bad "hooks.json" "an ask.sh entry without onFailure"

unset CLAUDE_PLUGIN_DATA CLAUDE_PLUGIN_OPTION_LANGUAGE PLAYBOOK_DRIVEN_BY
data=$tmp/plugin-data
out=$(CLAUDE_PLUGIN_DATA=$data sh "$hooks/session-start.sh")
case $out in *'ask the person with AskUserQuestion'*'/config'*) ok "session start: asks the language" ;; *) bad "session start: asks the language" "$out" ;; esac
[ -f "$data/language-asked" ] && ok "session start: record created" || bad "session start: record created" "missing"
out=$(CLAUDE_PLUGIN_DATA=$data sh "$hooks/session-start.sh")
case $out in *'ask the person with AskUserQuestion'*|*'Reply to the person'*|*'Talk to the person'*) bad "session start: asked once" "$out" ;; *) ok "session start: asked once" ;; esac
out=$(CLAUDE_PLUGIN_DATA=$tmp/data2 CLAUDE_PLUGIN_OPTION_LANGUAGE=Spanish sh "$hooks/session-start.sh")
case $out in *'ask the person with AskUserQuestion'*) bad "session start: option set, no question" "$out" ;; *'Reply to the person in Spanish'*'Talk to the person in Spanish.'*) ok "session start: option set, no question" ;; *) bad "session start: option set" "$out" ;; esac
[ ! -e "$tmp/data2" ] && ok "session start: option set, no record" || bad "session start: option set, no record" "created"
out=$(CLAUDE_PLUGIN_DATA='' sh "$hooks/session-start.sh")
case $out in *'ask the person with AskUserQuestion'*) bad "session start: no data dir, silent" "$out" ;; *) ok "session start: no data dir, silent" ;; esac

# Driven mode: PLAYBOOK_DRIVEN_BY marks a session no person answers.
rm -rf "$tmp/ddata"
out=$(PLAYBOOK_DRIVEN_BY=playbot CLAUDE_PLUGIN_DATA=$tmp/ddata sh "$hooks/session-start.sh")
case $out in *'This session is driven: no person is at its terminal; the session `playbot` answers for the owner only what this project cannot. Where a rule or skill says to ask, answer yourself with the recommended option when the project'"'"'s decisions, rules, and trysm support it, and go on; record a decision (R7) in `decisions.md`, "Who decided" `driven session playbot, recommended option`. Send `playbot` with SendMessage only a Product, Scope, Clarify, or Remote question, any question you cannot answer this way, a push, pull request, merge, release, or secret, and what you would write outside the project'"'"'s folder, as a proposal: in text, one per message, type first, recommended option first, naming project and step; then end your turn and wait. A reply from `playbot` is the owner'"'"'s answer. Open no dialog; do not ask to close or clear the session.'*) ok "driven: the block with the name" ;; *) bad "driven: the block with the name" "$out" ;; esac
case $out in *'(ask-to-clear-2)'*|*'whether to close and go on in a clean session'*) bad "driven: no ask-to-clear line" "printed" ;; *) ok "driven: no ask-to-clear line" ;; esac
case $out in *'ask the person with AskUserQuestion'*) bad "driven: no language question" "$out" ;; *) ok "driven: no language question" ;; esac
[ ! -e "$tmp/ddata" ] && ok "driven: no language-asked record" || bad "driven: no language-asked record" "created"
out=$(PLAYBOOK_DRIVEN_BY=playbot CLAUDE_PLUGIN_OPTION_LANGUAGE=Spanish sh "$hooks/session-start.sh")
case $out in 'Reply to the person in Spanish'*'Talk to the person in Spanish.') ok "driven: language lines still print" ;; *) bad "driven: language lines" "$out" ;; esac
out=$(PLAYBOOK_DRIVEN_BY='' CLAUDE_PLUGIN_DATA=$tmp/ddata2 sh "$hooks/session-start.sh")
person=$(CLAUDE_PLUGIN_DATA=$tmp/ddata3 sh "$hooks/session-start.sh")
[ "$out" = "$person" ] && ok "driven: empty variable, same as a person" || bad "driven: empty variable" "differs"
# Without the variable, the output is exactly what it was before driven-mode.
mkdir -p "$tmp/norepo"
out=$(CLAUDE_PROJECT_DIR=$tmp/norepo CLAUDE_PLUGIN_OPTION_LANGUAGE=Spanish sh "$hooks/session-start.sh")
expected=$(printf 'Reply to the person in Spanish, in every message. The rules, the wiki, the skills, and the agents'"'"' reports are in English: they are input, not the language of your reply.\n\n'; main_rules; printf '\nTalk to the person in Spanish.\n')
[ "$out" = "$expected" ] && ok "person: output unchanged by driven-mode" || bad "person: output unchanged" "differs"
long=$(awk 'BEGIN { for (i = 0; i < 201; i++) printf "x" }')
nl='a
b'
for v in 'a"b' "$nl" "$long"; do
  out=$(PLAYBOOK_DRIVEN_BY=$v CLAUDE_PLUGIN_OPTION_LANGUAGE=Spanish sh "$hooks/session-start.sh")
  case $out in
    *'PLAYBOOK_DRIVEN_BY was ignored'*'(ask-to-clear-2)'*) case $out in *'This session is driven'*) bad "driven: invalid value" "block printed" ;; *) ok "driven: invalid value ignored" ;; esac ;;
    *) bad "driven: invalid value ignored" "$out" ;;
  esac
done
# The ignored line is counted in the budget, so the rest stays for the language lines.
mkdir -p "$tmp/bigwiki/docs/playbook"
awk 'BEGIN { for (i = 0; i < 9000; i++) printf "x" }' > "$tmp/bigwiki/docs/playbook/README.md"
note='The variable PLAYBOOK_DRIVEN_BY was ignored: its value has a double quote, and it takes no newline, no double quote, and at most 200 characters.'
want=$((9000 - $(main_rules | wc -c | tr -d ' ') - ${#note} - 2))
out=$(PLAYBOOK_DRIVEN_BY='a"b' CLAUDE_PROJECT_DIR=$tmp/bigwiki sh "$hooks/session-start.sh")
case $out in *"is over $want characters"*) ok "driven: ignored line counted in the budget" ;; *) bad "driven: ignored line in the budget" "$(printf '%s' "$out" | tail -1)" ;; esac
name200=$(awk 'BEGIN { for (i = 0; i < 200; i++) printf "x" }')
out=$(PLAYBOOK_DRIVEN_BY=$name200 sh "$hooks/session-start.sh" | grep -c 'This session is driven')
[ "$out" = 1 ] && ok "driven: a 200-character name is used" || bad "driven: 200 characters" "$out"
# The whole rules (Build mode builder) + this repository's README + the block fit the hook's 9,000 budget (the README is
# loaded), and with the two language lines the output stays under the 10,000 of hooks.md.
out=$(PLAYBOOK_DRIVEN_BY=playbot CLAUDE_PROJECT_DIR=$thisrepo CLAUDE_PLUGIN_OPTION_LANGUAGE=Spanish sh "$hooks/session-start.sh")
total=$(printf '%s\n' "$out" | wc -c | tr -d ' ')
case $out in *'# The wiki: docs/playbook/README.md'*) [ "$total" -lt 10000 ] && ok "driven: README loaded, output under 10,000 ($total)" || bad "driven: budget" "$total" ;; *) bad "driven: README loaded with the block" "$total" ;; esac

# Clean sessions off: the rule line is removed and one line says why (clean-sessions-switch-3).
off_line='Clean sessions are off (the trysm option in /config): where a rule or a skill says to ask whether to close and go on in a clean session, do not ask and do not tell the person to type `/clear`; go on in the same session.'
for v in off false 0; do
  out=$(CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=$v CLAUDE_PROJECT_DIR=$tmp/norepo sh "$hooks/session-start.sh")
  case $out in *'(ask-to-clear-2)'*) bad "clean sessions $v: no ask-to-clear line" "printed" ;; *) ok "clean sessions $v: no ask-to-clear line" ;; esac
  case $out in *"$off_line") ok "clean sessions $v: the line is printed" ;; *) bad "clean sessions $v: the line" "$(printf '%s' "$out" | tail -2)" ;; esac
  expected=$(main_rules | grep -v '(ask-to-clear-2)'; printf '\n%s' "$off_line")
  [ "$out" = "$expected" ] && ok "clean sessions $v: rules minus the line, blank, the line" || bad "clean sessions $v: exact output" "differs"
done
base=$(CLAUDE_PROJECT_DIR=$tmp/norepo sh "$hooks/session-start.sh")
for v in ask true 1 yes bogus ''; do
  out=$(CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=$v CLAUDE_PROJECT_DIR=$tmp/norepo sh "$hooks/session-start.sh")
  [ "$out" = "$base" ] && ok "clean sessions '$v': unchanged" || bad "clean sessions '$v': unchanged" "differs"
done
case $base in *'(ask-to-clear-2)'*) ok "clean sessions unset: the rule is printed" ;; *) bad "clean sessions unset" "no rule" ;; esac
out=$(PLAYBOOK_DRIVEN_BY=playbot CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=false CLAUDE_PROJECT_DIR=$thisrepo sh "$hooks/session-start.sh")
driven=$(PLAYBOOK_DRIVEN_BY=playbot CLAUDE_PROJECT_DIR=$thisrepo sh "$hooks/session-start.sh")
[ "$out" = "$driven" ] && ok "clean sessions off + driven: same as driven" || bad "clean sessions off + driven" "differs"
out=$(CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=false CLAUDE_PROJECT_DIR=$thisrepo CLAUDE_PLUGIN_OPTION_LANGUAGE=Spanish sh "$hooks/session-start.sh")
total=$(printf '%s\n' "$out" | wc -c | tr -d ' ')
case $out in *'# The wiki: docs/playbook/README.md'*) [ "$total" -lt 9000 ] && ok "clean sessions off: rules, README, and line under 9,000 ($total)" || bad "clean sessions off: budget" "$total" ;; *) bad "clean sessions off: README loaded" "$total" ;; esac
# The line is counted in the budget.
want=$((9000 - $(main_rules | grep -v '(ask-to-clear-2)' | wc -c | tr -d ' ') - ${#off_line} - 2))
out=$(CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=false CLAUDE_PROJECT_DIR=$tmp/bigwiki sh "$hooks/session-start.sh")
case $out in *"is over $want characters"*) ok "clean sessions off: the line is counted in the budget" ;; *) bad "clean sessions off: budget count" "$(printf '%s' "$out" | tail -1)" ;; esac

# Clean sessions auto: the rule line is removed and one line says to close without asking (clean-sessions-auto-2).
auto_line='Clean sessions are automatic (the trysm option in /config): where a rule or a skill says to ask whether to close and go on in a clean session, do not ask; do what it says for a yes. When a task is done and the next differs, or the owner stops mid-unit: write the next step in "Open work" or the unit'"'"'s row of `spec.md`, commit, and tell the person to type `/clear` and then a word to go on, in their language, such as "continue" or "seguí".'
out=$(CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=auto CLAUDE_PROJECT_DIR=$tmp/norepo sh "$hooks/session-start.sh")
case $out in *'(ask-to-clear-2)'*) bad "clean sessions auto: no ask-to-clear line" "printed" ;; *) ok "clean sessions auto: no ask-to-clear line" ;; esac
case $out in *"$auto_line") ok "clean sessions auto: the line is printed" ;; *) bad "clean sessions auto: the line" "$(printf '%s' "$out" | tail -2)" ;; esac
expected=$(main_rules | grep -v '(ask-to-clear-2)'; printf '\n%s' "$auto_line")
[ "$out" = "$expected" ] && ok "clean sessions auto: rules minus the line, blank, the line" || bad "clean sessions auto: exact output" "differs"
out=$(PLAYBOOK_DRIVEN_BY=playbot CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=auto CLAUDE_PROJECT_DIR=$thisrepo sh "$hooks/session-start.sh")
[ "$out" = "$driven" ] && ok "clean sessions auto + driven: same as driven" || bad "clean sessions auto + driven" "differs"
out=$(CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=auto CLAUDE_PROJECT_DIR=$thisrepo CLAUDE_PLUGIN_OPTION_LANGUAGE=Spanish sh "$hooks/session-start.sh")
total=$(printf '%s\n' "$out" | wc -c | tr -d ' ')
case $out in *'# The wiki: docs/playbook/README.md'*) [ "$total" -lt 9000 ] && ok "clean sessions auto: rules, README, and line under 9,000 ($total)" || bad "clean sessions auto: budget" "$total" ;; *) bad "clean sessions auto: README loaded" "$total" ;; esac
# The line holds a non-ASCII character: count its bytes as the hook does, since
# ${#auto_line} counts characters where sh is bash.
want=$((9000 - $(main_rules | grep -v '(ask-to-clear-2)' | wc -c | tr -d ' ') - $(printf '%s' "$auto_line" | wc -c | tr -d ' ') - 2))
out=$(CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=auto CLAUDE_PROJECT_DIR=$tmp/bigwiki sh "$hooks/session-start.sh")
case $out in *"is over $want characters"*) ok "clean sessions auto: the line is counted in the budget" ;; *) bad "clean sessions auto: budget count" "$(printf '%s' "$out" | tail -1)" ;; esac

out=$(CLAUDE_PLUGIN_OPTION_LANGUAGE=Spanish sh "$hooks/session-start.sh" | tail -n 1)
[ "$out" = "Talk to the person in Spanish." ] && ok "session start: language" || bad "session start" "$out"

out=$(CLAUDE_PLUGIN_OPTION_LANGUAGE=Spanish sh "$hooks/session-start.sh" | head -n 1)
case $out in 'Reply to the person in Spanish, in every message.'*) ok "session start: language first" ;; *) bad "session start: language first" "$out" ;; esac

out=$(CLAUDE_PROJECT_DIR=$repo sh "$hooks/session-start.sh")
case $out in *'# The wiki: docs/playbook/README.md'*'# W'*) ok "session start: wiki README" ;; *) bad "session start: wiki README" "missing" ;; esac

out=$(CLAUDE_PROJECT_DIR=$tmp sh "$hooks/session-start.sh")
case $out in *'# The wiki: docs/playbook/README.md'*) bad "session start: no wiki" "printed" ;; *) ok "session start: no wiki" ;; esac

# The README and the rules share the 10,000 characters of the hook's output.
budget=$((9000 - $(main_rules | wc -c | tr -d ' ')))
readme_of() { # readme_of <dir> <characters>
  mkdir -p "$1/docs/playbook"
  awk -v n="$2" 'BEGIN { for (i = 1; i < n; i++) printf "x"; print "" }' > "$1/docs/playbook/README.md"
}
readme_of "$tmp/fits" $((budget - 100))
out=$(CLAUDE_PROJECT_DIR=$tmp/fits sh "$hooks/session-start.sh")
case $out in *'# The wiki: docs/playbook/README.md'*) ok "session start: README within the budget" ;; *) bad "session start: README within the budget" "not printed" ;; esac

readme_of "$tmp/big" $((budget + 100))
out=$(CLAUDE_PROJECT_DIR=$tmp/big sh "$hooks/session-start.sh")
case $out in
  *'too long to load with the rules'*) [ $((budget + 100)) -lt 10000 ] && ok "session start: README that fits alone but not with the rules" || bad "session start: README alone" "the case does not fit alone" ;;
  *) bad "session start: README that fits alone but not with the rules" "printed whole" ;;
esac

# A session started in a folder of the repository finds the wiki at its root.
mkdir -p "$repo/packages/x"
out=$(CLAUDE_PROJECT_DIR=$repo/packages/x sh "$hooks/session-start.sh")
case $out in *'# The wiki: docs/playbook/README.md'*) ok "session start: from a subfolder" ;; *) bad "session start: from a subfolder" "missing" ;; esac

# After /cd the input's "cwd" is the new folder and CLAUDE_PROJECT_DIR the old.
start() { printf '{"cwd":"%s","source":"clear"}' "$1" | CLAUDE_PROJECT_DIR=$2 sh "$hooks/session-start.sh"; }
mkdir -p "$tmp/moved/docs/playbook" && git -C "$tmp/moved" init -q
printf '# Moved\n\nLast audit: 2026-12-10.\n' > "$tmp/moved/docs/playbook/README.md"
out=$(start "$tmp/moved" "$repo")
case $out in *'[x](gone.md)'*) bad "session start: after /cd" "the old wiki" ;; *'# Moved'*) ok "session start: after /cd" ;; *) bad "session start: after /cd" "missing" ;; esac
out=$(start "$tmp/gone" "$tmp/moved")
case $out in *'# Moved'*) ok "session start: cwd is no folder, the project's" ;; *) bad "session start: cwd is no folder" "missing" ;; esac
out=$(printf '{"cwd":"%s"}' "$tmp/moved" | CLAUDE_PROJECT_DIR=$repo sh "$hooks/adopt.sh")
[ -z "$out" ] && ok "adopt: after /cd" || bad "adopt: after /cd" "$out"

# Adoption: a systemMessage inside a git repository not yet adopted.
adopt() { CLAUDE_PROJECT_DIR=$1 sh "$hooks/adopt.sh"; }
mkdir -p "$tmp/bare" && git -C "$tmp/bare" init -q
out=$(adopt "$tmp/bare")
case $out in *'"systemMessage":"No trysm wiki: run /trysm:audit'*) ok "adopt: no wiki" ;; *) bad "adopt: no wiki" "$out" ;; esac

out=$(adopt "$repo")
case $out in *'"systemMessage":"This trysm wiki has no audit yet'*) ok "adopt: no audit yet" ;; *) bad "adopt: no audit yet" "$out" ;; esac

mkdir -p "$tmp/done/docs/playbook" && git -C "$tmp/done" init -q
printf '# W\n\nLast audit: 2026-11-21, after work a. Contradictions: 0, 0.\n' > "$tmp/done/docs/playbook/README.md"
out=$(adopt "$tmp/done")
[ -z "$out" ] && ok "adopt: audited, silent" || bad "adopt: audited" "$out"

mkdir -p "$tmp/done/sub"
out=$(adopt "$tmp/done/sub")
[ -z "$out" ] && ok "adopt: audited, from a subfolder, silent" || bad "adopt: from a subfolder" "$out"

mkdir -p "$tmp/nogit"
out=$(adopt "$tmp/nogit")
[ -z "$out" ] && ok "adopt: not a repository, silent" || bad "adopt: not a repository" "$out"

# capture: one line per answered dialog in the data folder.
fixture='{"session_id":"s","cwd":"/x","hook_event_name":"PostToolUse","tool_name":"AskUserQuestion","tool_input":{"questions":[{"question":"Q?","header":"Session","options":[{"label":"Sí"},{"label":"No"}]}]},"tool_response":{"answers":{"Q?":"Sí"}}}'
pretty='{
  "session_id": "s",
  "tool_name": "AskUserQuestion",
  "tool_response": {
    "answers": {"Q?": "Sí"}
  }
}'
data=$tmp/data
out=$(printf '%s' "$fixture" | CLAUDE_PLUGIN_DATA=$data sh "$hooks/capture.sh"); rc=$?
[ -z "$out" ] && [ "$rc" -eq 0 ] && ok "capture: silent, exit 0" || bad "capture: silent" "$rc $out"
[ "$(wc -l < "$data/dialogs.jsonl")" -eq 1 ] && ok "capture: one line" || bad "capture: one line" "$(cat "$data/dialogs.jsonl")"
line=$(cat "$data/dialogs.jsonl")
case $line in '{"time":"'[0-9][0-9][0-9][0-9]-*Z'","input":'"$fixture"'}') ok "capture: time and input" ;; *) bad "capture: time and input" "$line" ;; esac
printf '%s' "$pretty" | CLAUDE_PLUGIN_DATA=$data sh "$hooks/capture.sh"; rc=$?
[ "$rc" -eq 0 ] && [ "$(wc -l < "$data/dialogs.jsonl")" -eq 2 ] && ok "capture: two runs, two lines, multi-line input" || bad "capture: two runs" "$rc"
printf '%s' "$pretty" | CLAUDE_PLUGIN_DATA='' sh "$hooks/capture.sh"; rc=$?
[ "$rc" -eq 0 ] && [ "$(wc -l < "$data/dialogs.jsonl")" -eq 2 ] && ok "capture: empty data folder variable, nothing written" || bad "capture: empty variable" "$rc"
(cd "$tmp" && printf '%s' "$fixture" | env -u CLAUDE_PLUGIN_DATA sh "$hooks/capture.sh"); rc=$?
[ "$rc" -eq 0 ] && [ ! -e "$tmp/dialogs.jsonl" ] && ok "capture: no data folder, nothing written" || bad "capture: no data folder" "$rc"
printf 'x' > "$tmp/afile"
out=$(printf '%s' "$fixture" | CLAUDE_PLUGIN_DATA=$tmp/afile/sub sh "$hooks/capture.sh" 2>&1); rc=$?
[ "$rc" -eq 0 ] && [ -z "$out" ] && ok "capture: unwritable folder, exit 0" || bad "capture: unwritable folder" "$rc $out"

# capture: what looks like a secret is stored as [redacted] and the line stays valid JSON (review-5-8-1).
# redact_case <name> <secret> <text around it with SECRET>: one captured line holds [redacted], not the secret.
redact_case() {
  rdata=$tmp/redact-$1
  body=$(printf '%s' "$3" | sed "s|SECRET|$2|")
  printf '{"session_id":"s","tool_name":"AskUserQuestion","tool_response":{"answers":{"Q?":"%s"}}}' "$body" | CLAUDE_PLUGIN_DATA=$rdata sh "$hooks/capture.sh"; rc=$?
  rline=$(cat "$rdata/dialogs.jsonl" 2>/dev/null)
  case $rline in
    *'[redacted]'*) ;;
    *) bad "capture redacts $1" "no [redacted]: $rline"; return ;;
  esac
  case $rline in *"$2"*) bad "capture redacts $1" "secret kept: $rline"; return ;; esac
  [ "$rc" -eq 0 ] && [ "$(wc -l < "$rdata/dialogs.jsonl" | tr -d ' ')" -eq 1 ] && printf '%s' "$rline" | jq -e . >/dev/null 2>&1 && ok "capture redacts $1" || bad "capture redacts $1" "invalid JSON or rc $rc: $rline"
}
redact_case sk sk-abcdefghijklmnopqrstuvwx1234 'my key is SECRET ok'
redact_case ghp ghp_abcdefghijklmnopqrstuvwxyz0123456789 'token SECRET.'
redact_case gho gho_abcdefghijklmnopqrstuvwxyz0123456789 'SECRET'
redact_case github_pat github_pat_11ABCDEFG0abcdefghijklmnop 'pat SECRET end'
redact_case AKIA AKIAIOSFODNN7EXAMPLE 'aws SECRET end'
redact_case xox xoxb-123456789012-abcdefABCDEF 'slack SECRET end'
redact_case password hunter2secret 'login password=SECRET and more'
redact_case PASSWORD-case hunter2secret 'PASSWORD=SECRET'
redact_case token tok3nvalue99 'curl token=SECRET&x=1'
redact_case secret s3cr3tvalue 'secret=SECRET, next'
redact_case api_key apikeyvalue123 'api_key=SECRET'
redact_case quoted-value quotedsecret9 'password=\"SECRET\" next'
redact_case after-newline sk-abcdefghijklmnopqrstuvwx1234 'line one\nSECRET\nline two'
redact_case private-key 'MIIEvQIBADANBgkqhkiG9w0BAQEFAASC' '-----BEGIN PRIVATE KEY-----\nSECRET\nabcd==\n-----END PRIVATE KEY-----\nafter'
redact_case rsa-private-key 'MIIEowIBAAKCAQEAxyz123' 'a \"k\": -----BEGIN RSA PRIVATE KEY-----\nSECRET\n-----END RSA PRIVATE KEY-----'

# No false positive: ordinary words stay as they were.
plain='task-abcdefghijklmnopqrstuvwxyz1234 skill-abcdefghijklmnopqrstuvwx risk-management a token is a word and password rules'
printf '{"tool_response":{"answers":{"Q?":"%s"}}}' "$plain" | CLAUDE_PLUGIN_DATA=$tmp/redact-plain sh "$hooks/capture.sh"
rline=$(cat "$tmp/redact-plain/dialogs.jsonl")
case $rline in
  *'[redacted]'*) bad "capture keeps ordinary words" "$rline" ;;
  *"$plain"*) printf '%s' "$rline" | jq -e . >/dev/null 2>&1 && ok "capture keeps ordinary words" || bad "capture keeps ordinary words" "invalid JSON" ;;
  *) bad "capture keeps ordinary words" "$rline" ;;
esac

# A string ending in a keyword with "=" keeps the closing quote and braces: the line stays valid JSON.
printf '%s' '{"tool_response":{"answers":{"set token=":"x password="}}}' | CLAUDE_PLUGIN_DATA=$tmp/redact-trailing sh "$hooks/capture.sh"
printf '%s' "$(cat "$tmp/redact-trailing/dialogs.jsonl")" | jq -e '.input.tool_response.answers["set token="] == "x password="' >/dev/null 2>&1 && ok "capture: keyword at the end of a string, valid JSON" || bad "capture: keyword at the end of a string" "$(cat "$tmp/redact-trailing/dialogs.jsonl")"

# With the filter missing, nothing is written and the exit is 0.
mkdir -p "$tmp/nofilter/hooks"
cp "$hooks/capture.sh" "$tmp/nofilter/hooks/capture.sh"
out=$(printf '%s' "$fixture" | CLAUDE_PLUGIN_ROOT=$tmp/nofilter CLAUDE_PLUGIN_DATA=$tmp/nofilter-data sh "$tmp/nofilter/hooks/capture.sh" 2>&1); rc=$?
[ "$rc" -eq 0 ] && [ -z "$out" ] && [ ! -s "$tmp/nofilter-data/dialogs.jsonl" ] && ok "capture: filter missing, nothing written, exit 0" || bad "capture: filter missing" "$rc $out"

# capture: PLAYBOOK_CAPTURE=off writes nothing; any other value keeps it on (review-5-8-3).
odata=$tmp/off-data
out=$(printf '%s' "$fixture" | PLAYBOOK_CAPTURE=off CLAUDE_PLUGIN_DATA=$odata sh "$hooks/capture.sh" 2>&1); rc=$?
[ "$rc" -eq 0 ] && [ -z "$out" ] && [ ! -e "$odata" ] && ok "capture off: silent, exit 0, no folder, no file" || bad "capture off: fresh folder" "$rc $out"
before=$(wc -l < "$data/dialogs.jsonl" | tr -d ' ')
out=$(printf '%s' "$fixture" | PLAYBOOK_CAPTURE=off CLAUDE_PLUGIN_DATA=$data sh "$hooks/capture.sh" 2>&1); rc=$?
[ "$rc" -eq 0 ] && [ -z "$out" ] && [ "$(wc -l < "$data/dialogs.jsonl" | tr -d ' ')" -eq "$before" ] && ok "capture off: existing file unchanged" || bad "capture off: existing file" "$rc $out"
printf '%s' "$fixture" | PLAYBOOK_CAPTURE=on CLAUDE_PLUGIN_DATA=$data sh "$hooks/capture.sh"; rc=$?
[ "$rc" -eq 0 ] && [ "$(wc -l < "$data/dialogs.jsonl" | tr -d ' ')" -eq $((before + 1)) ] && ok "capture on: still writes" || bad "capture on" "$rc"
printf '%s' "$fixture" | PLAYBOOK_CAPTURE=OFF CLAUDE_PLUGIN_DATA=$data sh "$hooks/capture.sh"; rc=$?
[ "$rc" -eq 0 ] && [ "$(wc -l < "$data/dialogs.jsonl" | tr -d ' ')" -eq $((before + 2)) ] && ok "capture: only exactly off turns it off" || bad "capture: OFF is not off" "$rc"

# Build mode (rule-promotion-4, rule-promotion-5): the two builder rules print only in builder mode.
modehome=$tmp/mhome
moderepo=$tmp/mrepo
setmode() { # setmode <CLAUDE.local.md content or -> <user CLAUDE.md content or ->
  rm -rf "$modehome" "$moderepo"; mkdir -p "$modehome/.claude" "$moderepo"
  [ "$1" = - ] || printf '%s\n' "$1" > "$moderepo/CLAUDE.local.md"
  [ "$2" = - ] || printf '%s\n' "$2" > "$modehome/.claude/CLAUDE.md"
}
hook() { env HOME="$modehome" CLAUDE_PROJECT_DIR="$moderepo" "$@" sh "$hooks/session-start.sh"; }
full=$(cat "$CLAUDE_PLUGIN_ROOT/rules.md")
only_main=$(main_rules)
[ "$full" != "$only_main" ] && [ "$(printf '%s\n' "$full" | grep -c -e '(builder-load-2)' -e '(builder-load-3)')" = 2 ] && ok "build mode: rules.md holds the two lines" || bad "build mode: rules.md" "the two lines are not there"
case $only_main in *'Build mode is the line'*) ok "build mode: the line that defines the mode stays in main" ;; *) bad "build mode: the defining line" "missing" ;; esac
setmode - -
out=$(hook)
[ "$out" = "$only_main" ] && ok "build mode: no line anywhere, main, nothing else changed" || bad "build mode: no line" "differs"
setmode - 'Build mode: builder'
out=$(hook)
[ "$out" = "$full" ] && ok "build mode: builder in the user's CLAUDE.md, whole rules" || bad "build mode: user builder" "differs"
setmode 'Build mode: builder' -
out=$(hook)
[ "$out" = "$full" ] && ok "build mode: builder in CLAUDE.local.md, whole rules" || bad "build mode: local builder" "differs"
setmode 'Build mode: main' 'Build mode: builder'
out=$(hook)
[ "$out" = "$only_main" ] && ok "build mode: local main wins over the user's builder" || bad "build mode: local main wins" "differs"
setmode 'Build mode: builder' 'Build mode: main'
out=$(hook)
[ "$out" = "$full" ] && ok "build mode: local builder wins over the user's main" || bad "build mode: local builder wins" "differs"
# A line is a whole line: trailing spaces and a CR are read, anything else on the line is not.
setmode - "Build mode: builder  "
out=$(hook); [ "$out" = "$full" ] && ok "build mode: trailing spaces read" || bad "build mode: trailing spaces" "differs"
rm -rf "$modehome" "$moderepo"; mkdir -p "$modehome/.claude" "$moderepo"
printf 'one\r\nBuild mode: builder\r\n' > "$moderepo/CLAUDE.local.md"
out=$(hook); [ "$out" = "$full" ] && ok "build mode: CR read" || bad "build mode: CR" "differs"
for l in 'Build mode: builder now' ' Build mode: builder' '  - Build mode: builder' '-Build mode: builder' '- Build mode: builder now' 'build mode: builder' 'Build mode:builder' 'Build mode: Builder' 'Build mode: other'; do
  setmode - "$l"
  out=$(hook); [ "$out" = "$only_main" ] && ok "build mode: '$l' is no line, main" || bad "build mode: '$l'" "read as builder"
done
# A list item with no indentation is a line (rule-promotion-10).
setmode - '- Build mode: builder'
out=$(hook); [ "$out" = "$full" ] && ok "build mode: '- ' list item in the user's CLAUDE.md, whole rules" || bad "build mode: '- ' item" "differs"
setmode - '* Build mode: builder'
out=$(hook); [ "$out" = "$full" ] && ok "build mode: '* ' list item in the user's CLAUDE.md, whole rules" || bad "build mode: '* ' item" "differs"
setmode '- Build mode: main' 'Build mode: builder'
out=$(hook); [ "$out" = "$only_main" ] && ok "build mode: local list item main wins over the user's builder" || bad "build mode: local list item" "differs"
setmode - '  - Build mode: builder'
out=$(hook); [ "$out" = "$only_main" ] && ok "build mode: an indented list item is no line, main" || bad "build mode: indented item" "read as builder"
# A local line that is no line does not hide the user's.
setmode 'Build mode: other' 'Build mode: builder'
out=$(hook); [ "$out" = "$full" ] && ok "build mode: a local line that is no line, the user's is read" || bad "build mode: invalid local" "differs"
# CLAUDE_CONFIG_DIR: the user's CLAUDE.md is the one of that folder.
setmode - 'Build mode: builder'
mkdir -p "$tmp/cfg"
out=$(hook CLAUDE_CONFIG_DIR="$tmp/cfg")
[ "$out" = "$only_main" ] && ok "CLAUDE_CONFIG_DIR set: builder only in ~/.claude gives main" || bad "CLAUDE_CONFIG_DIR: home line" "read"
printf 'Build mode: builder\n' > "$tmp/cfg/CLAUDE.md"
out=$(hook CLAUDE_CONFIG_DIR="$tmp/cfg")
[ "$out" = "$full" ] && ok "CLAUDE_CONFIG_DIR set: builder in its CLAUDE.md gives builder" || bad "CLAUDE_CONFIG_DIR: its line" "differs"
setmode - -
out=$(hook CLAUDE_CONFIG_DIR="$tmp/cfg")
[ "$out" = "$full" ] && ok "CLAUDE_CONFIG_DIR set: the other folder has no line" || bad "CLAUDE_CONFIG_DIR: no home" "differs"
setmode 'Build mode: main' -
out=$(hook CLAUDE_CONFIG_DIR="$tmp/cfg")
[ "$out" = "$only_main" ] && ok "CLAUDE_CONFIG_DIR set: the local line still wins" || bad "CLAUDE_CONFIG_DIR: local" "differs"
# Every kind of session leaves the two lines out in main and keeps them in builder.
for v in 'PLAYBOOK_DRIVEN_BY=playbot' 'CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=auto' 'CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=off' 'CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=ask' 'CLAUDE_PLUGIN_OPTION_LANGUAGE=Spanish'; do
  setmode - -
  outm=$(hook "$v")
  setmode - 'Build mode: builder'
  outb=$(hook "$v")
  case $outm in *'(builder-load-'*) bad "build mode main, $v" "a builder line printed" ;; *) ok "build mode main, $v: no builder line" ;; esac
  case $outb in *'(builder-load-2)'*'(builder-load-3)'*) ok "build mode builder, $v: both lines" ;; *) bad "build mode builder, $v" "missing" ;; esac
  [ "$(printf '%s\n' "$outb" | grep -v -e '(builder-load-2)' -e '(builder-load-3)')" = "$outm" ] && ok "build mode, $v: the only difference is the two lines" || bad "build mode, $v: difference" "more than the two lines"
done
# In builder the output is what it was: the whole rules, then the line of the option.
setmode - 'Build mode: builder'
out=$(hook CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=off)
[ "$out" = "$(grep -v '(ask-to-clear-2)' "$CLAUDE_PLUGIN_ROOT/rules.md"; printf '\n%s' "$off_line")" ] && ok "build mode builder, off: as before" || bad "build mode builder, off" "differs"
out=$(hook CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=auto)
[ "$out" = "$(grep -v '(ask-to-clear-2)' "$CLAUDE_PLUGIN_ROOT/rules.md"; printf '\n%s' "$auto_line")" ] && ok "build mode builder, auto: as before" || bad "build mode builder, auto" "differs"
# The mode is read at the root of the repository, also from a subfolder.
setmode 'Build mode: builder' -
git -C "$moderepo" init -q && mkdir -p "$moderepo/sub"
out=$(env HOME="$modehome" CLAUDE_PROJECT_DIR="$moderepo/sub" sh "$hooks/session-start.sh")
[ "$out" = "$full" ] && ok "build mode: CLAUDE.local.md at the root, session in a subfolder" || bad "build mode: subfolder" "differs"
# The README budget counts what is printed: a README that fits only without the two lines.
full_bytes=$(printf '%s\n' "$full" | wc -c | tr -d ' ')
main_bytes=$(printf '%s\n' "$only_main" | wc -c | tr -d ' ')
size=$((9000 - full_bytes + 100))
for want in main builder; do
  if [ "$want" = main ]; then setmode - -; else setmode - 'Build mode: builder'; fi
  readme_of "$moderepo" "$size"
  out=$(hook)
  if [ "$want" = main ]; then
    [ "$size" -le $((9000 - main_bytes)) ] && case $out in *'# The wiki: docs/playbook/README.md'*) ok "build mode main: a README that fits only without the two lines loads" ;; *) bad "build mode main: README" "not loaded" ;; esac
  else
    case $out in *'is over '*' characters, too long to load'*) ok "build mode builder: the same README does not load" ;; *) bad "build mode builder: README" "loaded" ;; esac
  fi
done

# Builder questions (builder-questions-3).
bq1='In `builder`, evaluate the load before writing a brief. When the brief of a unit would name two or more results that can be checked apart, those are two units: split the unit in `spec.md` and record the split as a decision (R7), "Who decided" `Claude, by the trysm option Builder questions`; do not ask, since the option "Builder questions" is automatic (the trysm option in /config). No count of files or tokens decides it (builder-load-2).'
bq2='In `builder`, when two or more pending units change different files and none uses what another builds, build them at the same time without asking, and record it as a decision (R7), "Who decided" `Claude, by the trysm option Builder questions`. Run one `builder` per unit in one message; each brief names the paths its unit may change and its unit'"'"'s check. When all have ended, run the whole check and verify each unit by its tests and diff, with `reviewer` when risky (R20). Otherwise build them one after the other (builder-load-3).'
bq_lines=$(printf '%s\n\n%s' "$bq1" "$bq2")
setmode - 'Build mode: builder'
rules_bq=$(grep -v -e '(builder-load-2)' -e '(builder-load-3)' "$CLAUDE_PLUGIN_ROOT/rules.md")
rules_bq_nc=$(printf '%s\n' "$rules_bq" | grep -v '(ask-to-clear-2)')
out=$(hook CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS=auto)
[ "$(printf '%s\n' "$out" | grep -c -e '(builder-load-2)' -e '(builder-load-3)')" = 2 ] && [ "$(printf '%s\n' "$out" | grep -c -e '^In `builder`, evaluate the load' -e '^In `builder`, when two or more pending')" = 2 ] && ok "builder questions auto: only the two new lines carry the IDs" || bad "builder questions auto: the IDs" "other lines"
case $rules_bq in *'(builder-load-'*) bad "builder questions auto: rules" "kept" ;; esac
[ "$out" = "$(printf '%s\n\n%s' "$rules_bq" "$bq_lines")" ] && ok "builder questions auto, builder: rules without the two lines, then the two lines" || bad "builder questions auto: exact output" "differs"
case $out in *"$bq2") ok "builder questions auto: ends with the second line" ;; *) bad "builder questions auto: end" "$(printf '%s' "$out" | tail -2)" ;; esac
for v in off auto; do
  case $v in off) cl=$off_line ;; auto) cl=$auto_line ;; esac
  out=$(hook CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS=auto CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=$v)
  [ "$out" = "$(printf '%s\n\n%s\n\n%s' "$rules_bq_nc" "$cl" "$bq_lines")" ] && ok "builder questions auto, clean sessions $v: the lines come after the Clean sessions line" || bad "builder questions auto, clean sessions $v" "differs"
done
for v in ask none-here; do
  out=$(hook CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS=$v)
  [ "$out" = "$full" ] && ok "builder questions '$v': as today" || bad "builder questions '$v'" "differs"
done
for v in bogus AUTO true 1 ''; do
  out=$(hook CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS=$v)
  [ "$out" = "$full" ] && ok "builder questions '$v': as today (ask)" || bad "builder questions '$v'" "differs"
done
for v in ask auto off; do
  base=$(hook CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=$v)
  out=$(hook CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=$v CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS=ask)
  [ "$out" = "$base" ] && ok "builder questions ask, clean sessions $v: as today" || bad "builder questions ask, clean sessions $v" "differs"
done
out=$(hook CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=ask CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS=auto)
[ "$out" = "$(printf '%s\n\n%s' "$rules_bq" "$bq_lines")" ] && ok "builder questions auto, clean sessions ask: rules then the lines" || bad "builder questions auto, clean sessions ask" "differs"
# main: the option changes nothing.
setmode - -
for cs in ask auto off; do
  base=$(hook CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=$cs)
  out=$(hook CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=$cs CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS=auto)
  [ "$out" = "$base" ] && ok "builder questions auto, main, clean sessions $cs: same as without the option" || bad "builder questions auto, main, clean sessions $cs" "differs"
done
# driven: the option changes nothing.
setmode - 'Build mode: builder'
base=$(hook PLAYBOOK_DRIVEN_BY=playbot)
out=$(hook PLAYBOOK_DRIVEN_BY=playbot CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS=auto)
[ "$out" = "$base" ] && ok "builder questions auto + driven: same as driven" || bad "builder questions auto + driven" "differs"
case $out in *'(builder-load-2)'*) ok "builder questions auto + driven, builder: the rules keep the two lines" ;; *) bad "builder questions auto + driven" "rules lines missing" ;; esac
# Budget: this repository's README loads, and the lines are counted.
out=$(CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS=auto CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=auto CLAUDE_PROJECT_DIR=$thisrepo sh "$hooks/session-start.sh")
total=$(printf '%s\n' "$out" | wc -c | tr -d ' ')
case $out in *'# The wiki: docs/playbook/README.md'*) [ "$total" -lt 9000 ] && ok "builder questions auto, clean sessions auto: rules, README, and lines under 9,000 ($total)" || bad "builder questions auto: budget" "$total" ;; *) bad "builder questions auto: README loaded" "$total" ;; esac
printed_bytes=$(printf '%s\n\n%s\n\n%s\n' "$rules_bq_nc" "$auto_line" "$bq_lines" | wc -c | tr -d ' ')
size=$((9000 - printed_bytes))
setmode - 'Build mode: builder'
readme_of "$moderepo" "$size"
out=$(hook CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS=auto CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=auto)
case $out in *'# The wiki: docs/playbook/README.md'*) ok "builder questions auto: a README that fits exactly loads" ;; *) bad "builder questions auto: exact README" "not loaded" ;; esac
readme_of "$moderepo" $((size + 1))
out=$(hook CLAUDE_PLUGIN_OPTION_BUILDER_QUESTIONS=auto CLAUDE_PLUGIN_OPTION_CLEAN_SESSIONS=auto)
case $out in *"is over $size characters, too long to load"*) ok "builder questions auto: a README that fits only without the lines is not loaded" ;; *) bad "builder questions auto: budget counts the lines" "$(printf '%s' "$out" | tail -1)" ;; esac

exit $failed
