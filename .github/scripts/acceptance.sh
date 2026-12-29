#!/usr/bin/env bash
# The acceptance check of the trysm plugin (trysm-launch-12, -41), for Linux: what a user
# does with the commands of README.md, on the releases already published.
#
#   1. Install from GitHub into an empty Claude home, then uninstall. With --cycle, take a change
#      through define, build and close in between, on the newest release. With --cycle-builder, the
#      same, but the sample is in `Build mode: builder` and /trysm:role-chain builds the change
#      (trysm-launch-gaps-3).
#   2. Install the release before the newest one, update to the newest, roll back, uninstall. A
#      local mirror stands in for GitHub there, so that the branch stable can be moved from one
#      release to the next.
#
# With --candidate, the newest release is the one of this checkout's HEAD, built into the mirror the
# way publish-release.sh builds it, and nothing of it is on GitHub: the way to run all of this on a
# version before it is released (trysm-standalone-27). It needs go. The other versions come from GitHub.
#
# claude cannot use SSH here: ssh reads the keys of your account whatever HOME says, and whoever
# installs may have none.
#
# Nothing here logs in or holds a secret: a session with no login still runs the SessionStart hooks
# and lists what loaded. --cycle and --cycle-builder are run by hand: each opens a session on a
# sample repository, where you log in. --cycle-builder also needs jq, to read the transcripts.
#
# Everything is written under a new temporary directory: HOME, CLAUDE_CONFIG_DIR and the XDG
# directories are inside it. It is removed when the check passes and kept when it fails. The login
# of --cycle and --cycle-builder is logged out after its session.
#
# Environment:
#   CLAUDE_BIN   the claude executable, when the one on PATH is a wrapper that looks under HOME
#   ACCEPT_REPO  owner/name on GitHub (default: the one .claude-plugin/marketplace.json names)
#   ACCEPT_REF   take the marketplace from this branch or tag of it, to try an entry before it is
#                on the default branch (not with --candidate, whose marketplace is the checkout's)
set -euo pipefail

cycle=false
builder=false
try_candidate=false
for arg in "$@"; do
    case "$arg" in
        --cycle) cycle=true ;;
        --cycle-builder) cycle=true builder=true ;;
        --candidate) try_candidate=true ;;
        *)
            echo "usage: acceptance.sh [--candidate] [--cycle | --cycle-builder]" >&2
            exit 2
            ;;
    esac
done

fail() {
    echo "FAIL: $*" >&2
    exit 1
}
ok() { echo "ok: $*"; }
step() { printf '\n== %s\n' "$*"; }

if $cycle && [ ! -t 0 ]; then
    fail "--cycle opens a session you drive, so it needs a terminal"
fi
if $try_candidate && ! command -v go >/dev/null 2>&1; then
    fail "--candidate builds the engine of this checkout, and there is no go on PATH"
fi
if $try_candidate && [ -n "${ACCEPT_REF:-}" ]; then
    fail "--candidate takes the marketplace of the checkout, so ACCEPT_REF has nothing to choose"
fi
if $builder && ! command -v jq >/dev/null 2>&1; then
    fail "--cycle-builder reads the transcripts of the session with jq, and there is none on PATH"
fi

# The git of this script is not yours: no global configuration (hooks, templates, signing) and no
# repository inherited from the caller.
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR GIT_OBJECT_DIRECTORY GIT_TEMPLATE_DIR
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1

repo_root="$(cd "$(dirname "$0")/../.." && pwd)"
named="$(sed -n 's|.*"url": *"https://github\.com/\([^"]*\)".*|\1|p' "$repo_root/.claude-plugin/marketplace.json" | head -n 1)"
named="${named%.git}"
repo="${ACCEPT_REPO:-$named}"
case "$repo" in
    *:* | */*/*) fail "$repo is not owner/name on GitHub" ;;
    */*) ;;
    *) fail "no owner/name in .claude-plugin/marketplace.json" ;;
esac

claude_bin="${CLAUDE_BIN:-$(command -v claude || true)}"
[ -x "$claude_bin" ] || fail "no claude executable; set CLAUDE_BIN"
case "$claude_bin" in
    /*) ;;
    *) claude_bin="$PWD/$claude_bin" ;;
esac

work="$(mktemp -d "${TMPDIR:-/tmp}/plugin-acceptance.XXXXXX")"
login_box="" # the home a person may be logged in to
playbook_marketplace=false
candidate_version=0.0.0-candidate
finish() {
    status=$?
    if [ -n "$login_box" ]; then
        box="$login_box"
        claude_in auth logout </dev/null >/dev/null 2>&1 || echo "could not log out of $box/claude" >&2
    fi
    # The files that can hold a login or an API key, with the copies Claude Code makes of them under
    # backups/. The transcript of a --cycle session stays and names the account: it is what a failed
    # run is read from, in a directory only you can read.
    find "$work" \( -name '.credentials.json*' -o -name '.claude.json*' \) -type f -exec rm -f {} +
    if [ "$status" -eq 0 ]; then
        rm -rf "$work"
    else
        echo "kept for reading: $work" >&2
    fi
}
trap finish EXIT

# A PATH of its own: a trysm command of a clone on yours would be run by the sample session instead
# of the one the plugin brings. claude, git and node come one by one, not with their directories.
mkdir "$work/bin"
ln -s "$claude_bin" "$work/bin/claude"
for tool in git node; do
    if found="$(command -v "$tool")"; then
        ln -s "$found" "$work/bin/$tool"
    fi
done
tool_path="$work/bin:/usr/bin:/bin:/usr/sbin:/sbin"

# claude, inside the home under test and with nothing of the caller's environment.
claude_in() {
    env -i \
        HOME="$box/home" CLAUDE_CONFIG_DIR="$box/claude" \
        XDG_CONFIG_HOME="$box/config" XDG_STATE_HOME="$box/state" \
        XDG_DATA_HOME="$box/share" XDG_CACHE_HOME="$box/cache" TMPDIR="$box/tmp" \
        PATH="$tool_path" TERM="${TERM:-dumb}" LANG="${LANG:-C.UTF-8}" GIT_TERMINAL_PROMPT=0 \
        DISABLE_AUTOUPDATER=1 GIT_SSH_COMMAND=false \
        ${DISPLAY:+"DISPLAY=$DISPLAY"} ${WAYLAND_DISPLAY:+"WAYLAND_DISPLAY=$WAYLAND_DISPLAY"} \
        "$work/bin/claude" "$@"
}

# Runs a claude command that has to succeed, showing its output only when it does not. Like every
# claude that is not the session by hand, it gets no stdin, or it would eat what you type.
must() {
    local out
    out="$(claude_in "$@" </dev/null 2>&1)" || fail "claude $*: $out"
}

new_box() {
    box="$work/$1"
    mkdir -p "$box/home" "$box/claude" "$box/sample" "$box/tmp"
    git -C "$box/sample" init -q
    git -C "$box/sample" config user.name acceptance
    git -C "$box/sample" config user.email acceptance@localhost
    claude_in --version </dev/null >/dev/null 2>&1 ||
        fail "claude does not run with an empty home; set CLAUDE_BIN to the executable itself, not a wrapper"
}

installed_version() {
    claude_in plugin list --json </dev/null | tr -d ' \n' |
        sed -n 's/.*"id":"trysm@trysm","version":"\([^"]*\)".*/\1/p'
}

sha256_of() {
    sha256sum "$1" | cut -d' ' -f1
}

engine_asset() {
    local arch
    [ "$(uname -s)" = Linux ] || fail "the plugin has no engine for $(uname -s)"
    case "$(uname -m)" in
        x86_64) arch=amd64 ;;
        arm64 | aarch64) arch=arm64 ;;
        *) fail "the plugin has no engine for $(uname -m)" ;;
    esac
    echo "trysm-linux-$arch"
}

# One session in the sample repository. With no login it ends with "Not logged in", after the
# hooks of its start and of the prompt have run. It has to start, or nothing was observed, and
# none of its hooks may fail. Leaves its init event in $init.
session() {
    local failed

    rm -rf "$box/sample/.atl"
    (cd "$box/sample" && claude_in -p hi --output-format stream-json --verbose --include-hook-events </dev/null) \
        >"$box/session.jsonl" 2>&1 || true
    init="$(grep '"subtype":"init"' "$box/session.jsonl" || true)"
    [ -n "$init" ] || fail "the session did not start: $(head -c 2000 "$box/session.jsonl")"
    failed="$(grep '"subtype":"hook_response"' "$box/session.jsonl" | grep -v '"exit_code":0[,}]' || true)"
    [ -z "$failed" ] || fail "a hook failed: $failed"
}

# The list the init event holds under the key $1.
listed() {
    printf '%s\n' "$init" | grep -o "\"$1\":\[[^]]*\]" | head -n 1
}

# A file or a directory of the plugin as the release $1 holds it, so that what an install lost is
# still expected.
released_names() {
    git -C "$mirror" ls-tree --name-only "trysm--v$1:plugins/trysm/$2"
}

# What counts as "version $1 is installed and its hooks are active".
check_loaded() {
    local version="$1" engine asset want name names list

    [ "$(installed_version)" = "$version" ] || fail "installed $(installed_version), want $version"

    # The first session downloads the engine, as README says; the hooks of the second one find it.
    engine="$box/claude/plugins/data/trysm-trysm/bin/trysm"
    asset="$(engine_asset)"
    want="$(git -C "$mirror" show "trysm--v$version:plugins/trysm/.claude-plugin/engine.release" |
        sed -n "s/^\([0-9a-f]*\)  $asset\$/\1/p")"
    [ -n "$want" ] || fail "the release $version names no checksum for $asset"
    session
    [ -x "$engine" ] || fail "the first session downloaded no engine to $engine"
    [ "$(sha256_of "$engine")" = "$want" ] || fail "the engine is not the one $version carries"
    session

    # _shared holds the contracts the skills read; it is not a skill of its own.
    names="$(released_names "$version" skills | grep -vx _shared)"
    [ -n "$names" ] || fail "the release $version holds no skill"
    list="$(listed skills)"
    for name in $names; do
        case "$list" in *"\"trysm:$name\""*) ;; *) fail "the session lists no skill trysm:$name" ;; esac
    done
    names="$(released_names "$version" agents | sed 's/\.md$//')"
    [ -n "$names" ] || fail "the release $version holds no agent"
    list="$(listed agents)"
    for name in $names; do
        case "$list" in *"\"trysm:$name\""*) ;; *) fail "the session lists no agent trysm:$name" ;; esac
    done

    grep -q '"subtype":"hook_response"' "$box/session.jsonl" || fail "the session ran no hook"

    [ -f "$box/sample/.atl/skill-registry.md" ] || fail "the SessionStart hook did not run the engine"

    ok "$version: installed, its skills and agents listed, no hook failed, its engine downloaded and run"
}

# Whether the release $1 depends on another plugin: before trysm-standalone, on playbook@playbook, whose
# marketplace the installer then has to add, and whose copy stays after an update that drops it.
holds_dependencies() {
    git -C "$mirror" show "trysm--v$1:plugins/trysm/.claude-plugin/plugin.json" | grep -q '"dependencies"'
}

# Installs what the marketplace holds, which is the release $1; the marketplace of playbook is added only
# when that release names it.
install() {
    if holds_dependencies "$1"; then
        must plugin marketplace add andresfrei/playbook
        playbook_marketplace=true
    fi
    must plugin marketplace add "$repo${ACCEPT_REF:+#$ACCEPT_REF}"
    must plugin install trysm@trysm
}

# As README says; -y answers the question --prune asks, which there is no one here to answer.
uninstall_all() {
    must plugin uninstall trysm --prune -y
    must plugin marketplace remove trysm
    if $playbook_marketplace; then
        must plugin marketplace remove playbook
        playbook_marketplace=false
    fi
}

# The mirror stands in for GitHub in the home under test.
use_mirror() {
    local url
    for url in "https://github.com/$repo.git" "https://github.com/$repo" "git@github.com:$repo.git"; do
        git config --file "$box/home/.gitconfig" --add "url.file://$mirror.insteadOf" "$url"
    done
}

# Where GitHub stands when the release $1 is the newest: main on its commit, which holds the marketplace a
# user adds, and stable on the commit of its plugin.
at_release() {
    git -C "$mirror" update-ref refs/heads/main "refs/tags/v$1^{commit}"
    git -C "$mirror" update-ref refs/heads/stable "refs/tags/trysm--v$1^{commit}"
}

# The release of this checkout's HEAD (--candidate), as publish-release.sh makes it, in the mirror: the tree of
# HEAD in a repository of its own, so that a shallow checkout works and no history is fetched; the engine built
# there for both targets; plugin-release over it; and a tag v$candidate_version on the commit of the tree and
# trysm--v$candidate_version on the commit of the release, both pushed to the mirror. Only the place of the
# binaries differs from a publication: a file here, since nothing is on GitHub. The tree of HEAD is all of it,
# so a change not committed is not tried.
add_candidate() {
    local tree="$work/candidate" dist="$work/dist" target
    local bot=(-c user.name=acceptance -c user.email=acceptance@localhost)
    [ -z "$(git -C "$repo_root" status --porcelain)" ] || echo "note: the candidate is HEAD; what is not committed is not in it" >&2

    mkdir "$tree" "$dist"
    git -C "$repo_root" archive HEAD | tar -x -C "$tree"
    git -C "$tree" init -q
    git -C "$tree" add -A
    git -C "$tree" "${bot[@]}" commit -q -m "candidate: $(git -C "$repo_root" rev-parse HEAD)"
    git -C "$tree" tag "v$candidate_version"

    for target in linux-amd64 linux-arm64; do
        (cd "$tree/engine" && CGO_ENABLED=0 GOOS="${target%-*}" GOARCH="${target#*-}" \
            go build -trimpath -ldflags='-s -w' -o "$dist/trysm-$target" ./cmd/) ||
            fail "could not build the engine for $target"
    done
    (cd "$dist" && sha256sum trysm-* >checksums.txt)
    (cd "$tree/engine" && OVERLAY_DIR="$tree" go run ./cmd/ plugin-release --version "$candidate_version" \
        --assets-url "https://candidate.invalid/dist" --checksums "$dist/checksums.txt") ||
        fail "plugin-release failed on this checkout"
    sed -i "s|^url .*|url file://$dist|" "$tree/plugins/trysm/.claude-plugin/engine.release" \
        "$tree/plugins/trysm-codex/.codex-plugin/engine.release"
    git -C "$tree" add .claude-plugin/marketplace.json plugins/trysm/.claude-plugin plugins/trysm-codex/.codex-plugin
    git -C "$tree" "${bot[@]}" commit -q -m "chore(release): publish trysm $candidate_version"
    git -C "$tree" tag "trysm--v$candidate_version"
    git -C "$tree" push -q "$mirror" "refs/tags/v$candidate_version" "refs/tags/trysm--v$candidate_version"
}

# How many hooks of the last session printed the rules. One event holds them twice, in "output" and in
# "stdout", so it counts events and not matches.
rules_printed() {
    grep '"subtype":"hook_response"' "$box/session.jsonl" | grep -c 'R1\. Reply in the' || true
}

# What a user with only trysm installed gets (trysm-standalone, U7): no other plugin, the nine skills of
# the playbook layer under trysm:, the rules printed once, and the question before a push. The question is
# the decision of the installed ask.sh, run as the hook runs it: a session with no login cannot call the tool.
check_standalone() {
    local name list root count

    list="$(claude_in plugin list --json </dev/null)" || fail "claude plugin list failed"
    case "$list" in *playbook*) fail "plugin list shows playbook" ;; esac
    session
    list="$(listed skills)$(listed agents)"
    case "$list" in *playbook*) fail "the session lists something of playbook: $list" ;; esac
    for name in audit audit-learning close define permissions presets release suggest update; do
        case "$list" in *"\"trysm:$name\""*) ;; *) fail "the session lists no skill trysm:$name" ;; esac
    done
    count="$(rules_printed)"
    [ "$count" -eq 1 ] || fail "the rules are printed by $count hooks, not one"

    root="$(sed -n 's/.*"installPath": *"\([^"]*\)".*/\1/p' "$box/claude/plugins/installed_plugins.json" | head -n 1)"
    [ -f "$root/hooks/ask.sh" ] || fail "no hooks/ask.sh in the installed plugin: $root"
    # The entry that runs it before a push, as hooks.json writes it: the command, then its "if".
    grep -B1 'Bash(git push\*)' "$root/hooks/hooks.json" | grep -q 'hooks/ask\.sh' ||
        fail "the installed hooks.json runs no ask.sh before a git push"
    printf '{"tool_name":"Bash","tool_input":{"command":"git push origin main"}}' |
        CLAUDE_PLUGIN_ROOT="$root" sh "$root/hooks/ask.sh" | grep -q '"permissionDecision":"ask"' ||
        fail "git push does not get the question"

    ok "only trysm: no playbook, trysm:define and the eight others listed, the rules once, a hook entry and its answer for git push"
}

# What counts as "nothing left" in the home under test. Claude Code keeps its own cached copy,
# marked .orphaned_at, until its cleanup; the .atl/ of a project is the project's; and
# $XDG_STATE_HOME/trysm is the state of the commands (workflows, bindings, role chains), which an
# uninstall leaves, so a session that ran them, such as --cycle-builder, leaves it there
# (trysm-launch-gaps-6).
check_nothing_left() {
    local file dir left

    [ -f "$box/claude/settings.json" ] || fail "no settings.json to read"
    for file in settings.json plugins/installed_plugins.json plugins/known_marketplaces.json; do
        file="$box/claude/$file"
        [ -f "$file" ] || continue
        # The names as keys and ids, not the paths that may hold either word.
        if grep -Eq '"(trysm|playbook)["@]' "$file"; then
            fail "$file still names trysm or playbook: $(cat "$file")"
        fi
    done
    if grep -q '"hooks"' "$box/claude/settings.json"; then
        fail "settings.json holds hooks"
    fi
    [ ! -e "$box/claude/plugins/data/trysm-trysm" ] || fail "the plugin's data directory is left"
    for dir in "$box"/claude/plugins/cache/trysm/trysm/*/; do
        [ -d "$dir" ] || continue
        [ -f "$dir.orphaned_at" ] || fail "a cached version is left in use: $dir"
    done
    left="$(find "$box/home" "$box/config" "$box/state" "$box/share" "$box/cache" \
        -path "$box/state/trysm" -prune -o -name '*trysm*' -print 2>/dev/null || true)"
    [ -z "$left" ] || fail "files left outside the Claude home: $left"

    session
    if printf '%s\n' "$init" | grep -q '"trysm'; then
        fail "a session still loads trysm"
    fi
    [ ! -e "$box/sample/.atl" ] || fail "a hook of trysm still runs"

    ok "uninstalled: no plugin, marketplace, setting, hook or data of trysm left"
}

# What a --cycle-builder session has to leave behind (trysm-launch-gaps-3). It counts, over the
# whole session: the runs of the agent trysm:builder, each of which must return a message that holds
# the words RED and GREEN (the evidence table of test-first); and the first commit after $base that
# changes greet.sh, the commit of the change, which must end with a Risk trailer. At least one run
# and that commit. Commits that come later, such as those of a backlog unit built by another agent,
# are not counted.
check_builder_run() {
    local sample="$1" base="$2" meta transcript runs=0 ret commit
    for meta in "$box"/claude/projects/*/*/subagents/agent-*.meta.json; do
        [ -e "$meta" ] || continue
        jq -e '.agentType == "trysm:builder"' "$meta" >/dev/null 2>&1 || continue
        transcript="${meta%.meta.json}.jsonl"
        [ -f "$transcript" ] || fail "no transcript for the builder run of $meta"
        runs=$((runs + 1))
        # Its return is the last message it hands back: the input of its SubagentHandback call, or
        # else its last text. The skill it loaded names RED and GREEN too, so the whole transcript
        # would count what the builder never reported.
        ret="$(jq -rs '[.[] | select(.type == "assistant") | .message.content[]?]
            | ([.[] | select(.type == "tool_use" and .name == "SubagentHandback") | .input.message] | last)
              // ([.[] | select(.type == "text") | .text] | last) // ""' "$transcript")"
        printf '%s\n' "$ret" | grep -qw RED || fail "a return of trysm:builder holds no RED ($transcript)"
        printf '%s\n' "$ret" | grep -qw GREEN || fail "a return of trysm:builder holds no GREEN ($transcript)"
    done
    [ "$runs" -ge 1 ] || fail "no run of the agent trysm:builder in the session: the change was not built by it"
    ok "$runs run(s) of trysm:builder, each returned RED and GREEN"

    commit="$(git -C "$sample" log --reverse --format=%H "$base..HEAD" -- greet.sh | head -n 1)"
    [ -n "$commit" ] || fail "no commit after the sample changes greet.sh"
    git -C "$sample" log -n 1 --format='%(trailers:key=Risk,valueonly)' "$commit" | grep -q . ||
        fail "commit $commit, the first to change greet.sh, has no Risk trailer"
    ok "the first commit of greet.sh, $commit, has a Risk trailer"
}

# The part by hand (trysm-launch-41).
run_cycle() {
    local sample="$box/sample" answer mode=main base
    $builder && mode=builder

    # The prompts say /trysm:define and /trysm:close, which a release that still depends on playbook does not have.
    ! holds_dependencies "$newest" || fail "--cycle needs a release without the dependency on playbook"
    rm -rf "$sample/.atl"
    cat >"$sample/greet.sh" <<'EOS'
#!/bin/sh
echo "hello ${1:-world}"
EOS
    cat >"$sample/test.sh" <<'EOS'
#!/bin/sh
[ "$(sh greet.sh Ada)" = "hello Ada" ] || { echo "FAIL: greet"; exit 1; }
echo ok
EOS
    # define offers to adopt a repository that has code and no wiki, and stops on a no: the sample
    # comes adopted, with the lines it would otherwise ask for.
    mkdir -p "$sample/docs/trysm"
    cat >"$sample/docs/trysm/README.md" <<'EOS'
# greet

A shell script that prints a greeting. Owner: acceptance.

## Open work

None.

## Pages

- [technology.md](technology.md): how a change is checked and delivered.
EOS
    cat >"$sample/docs/trysm/technology.md" <<'EOS'
# Technology

- A POSIX shell script. `sh test.sh` checks it.
- Delivery default: commits on the current branch; there is no remote.
- Versioning: never.
EOS
    printf 'Build mode: %s\n' "$mode" >"$sample/CLAUDE.local.md"
    printf '.atl/\nCLAUDE.local.md\n' >"$sample/.gitignore"
    git -C "$sample" add .
    git -C "$sample" commit -qm "chore: sample greeting"
    base="$(git -C "$sample" rev-parse HEAD)"

    # The change is small, which define and close leave without a work: the spec is asked for.
    if $builder; then
        cat <<'EOF'

A session opens on a sample repository, in Build mode: builder. In it:
  1. /login
  2. /trysm:define add a --shout option: `sh greet.sh --shout Ada` prints HELLO ADA. Write its spec, with a table of units, and its decisions even though it is small
  3. accept the spec; when it offers to continue in a clean session, say no
  4. /trysm:role-chain to build the first unit of the spec (ask for it if it stops); do not build it yourself
  5. /trysm:close, and say no to what it offers afterwards
  6. /exit

EOF
    else
        cat <<'EOF'

A session opens on a sample repository. In it:
  1. /login
  2. /trysm:define add a --shout option: `sh greet.sh --shout Ada` prints HELLO ADA. Write its spec and decisions even though it is small
  3. accept the spec; when it offers to continue in a clean session, say no
  4. let it build and commit (ask for it if it stops)
  5. /trysm:close, and say no to what it offers afterwards
  6. /exit

EOF
    fi
    read -r -p "Press Enter to open it. " answer
    login_box="$box"
    (cd "$sample" && claude_in) || true
    # The checks that follow run with no login again.
    must auth logout
    login_box=""

    ls "$sample"/docs/trysm/works/*/spec.md >/dev/null 2>&1 || fail "define left no spec.md"
    ls "$sample"/docs/trysm/works/*/decisions.md >/dev/null 2>&1 || fail "define left no decisions.md"
    [ "$(cd "$sample" && sh greet.sh --shout Ada)" = "HELLO ADA" ] || fail "sh greet.sh --shout Ada does not print HELLO ADA"
    (cd "$sample" && sh test.sh >/dev/null) || fail "the sample's test.sh fails"
    git -C "$sample" diff --quiet HEAD -- greet.sh || fail "greet.sh is not committed"
    read -r -p "Did /trysm:close finish and report its result? [y/N] " answer
    case "$answer" in y | Y) ;; *) fail "close did not finish" ;; esac

    ok "define, build and close on the sample repository"
    if $builder; then
        check_builder_run "$sample" "$base"
    fi
}

step "releases of $repo"
mirror="$work/mirror.git"
git clone -q --mirror "https://github.com/$repo.git" "$mirror"
released="$(git -C "$mirror" tag --list 'trysm--v*' |
    sed -n 's|^trysm--v\([0-9]*\.[0-9]*\.[0-9]*\)$|\1|p' |
    sort -t. -k1,1n -k2,2n -k3,3n)"
if $try_candidate; then
    [ "$(printf '%s\n' "$released" | grep -c .)" -ge 1 ] || fail "a candidate needs a published release to update from"
    newest="$candidate_version"
    previous="$(printf '%s\n' "$released" | tail -n 1)"
    add_candidate
    ok "candidate $newest on $(git -C "$repo_root" rev-parse --short HEAD), previous $previous"
else
    [ "$(printf '%s\n' "$released" | grep -c .)" -ge 2 ] || fail "an update needs two published releases"
    newest="$(printf '%s\n' "$released" | tail -n 1)"
    previous="$(printf '%s\n' "$released" | tail -n 2 | head -n 1)"
    ok "newest $newest, previous $previous"
fi

step "install from GitHub"
new_box published
if $try_candidate; then
    use_mirror
    at_release "$newest"
fi
# A candidate is what U7 proves standalone: one that names a dependency again is a failure, not a skip.
if $try_candidate && holds_dependencies "$newest"; then
    fail "the candidate declares dependencies in plugins/trysm/.claude-plugin/plugin.json"
fi
install "$newest"
check_loaded "$newest"
if holds_dependencies "$newest"; then
    echo "skip: $newest declares dependencies, so the clean-install checks of a plugin alone do not apply"
else
    check_standalone
fi
if $cycle; then
    step "define, build, close"
    run_cycle
fi
uninstall_all
check_nothing_left

step "install $previous"
new_box lifecycle
use_mirror
at_release "$previous"
install "$previous"
check_loaded "$previous"

step "update to $newest"
at_release "$newest"
must plugin marketplace update trysm
must plugin update trysm@trysm
check_loaded "$newest"
if holds_dependencies "$previous" && ! holds_dependencies "$newest"; then
    # What Claude Code does with a dependency that an update drops: the docs say it stays until
    # `claude plugin prune` (plugins/install.md); this is what was observed (trysm-standalone, U7).
    claude_in plugin list --json </dev/null | grep -q '"id": *"playbook@playbook"' ||
        fail "the update removed playbook@playbook: the docs say it stays until prune"
    ok "the update kept playbook@playbook, which trysm no longer depends on"
    session
    [ "$(rules_printed)" -eq 2 ] || fail "with playbook beside trysm the rules are printed by $(rules_printed) hooks, not two"
    ok "while it stays, both plugins print the rules (README, trysm-standalone-5)"
    must plugin prune -y
    check_standalone
fi

step "roll back to $previous"
must plugin uninstall trysm
must plugin marketplace remove trysm
must plugin marketplace add "$repo#trysm--v$previous"
must plugin install trysm@trysm
check_loaded "$previous"

step "uninstall"
uninstall_all
check_nothing_left

printf '\nacceptance passed on %s %s\n' "$(uname -s)" "$(uname -m)"
