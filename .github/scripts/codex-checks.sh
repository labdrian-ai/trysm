#!/usr/bin/env bash
# Runs every check of the plugin for Codex, $jobs at a time, and names each with its result, then shows the
# output of those that failed. It exits 1 when one fails, when it finds a file it does not know how to run,
# and when it finds no check. The job "Codex Plugin Checks" of ci.yml runs it; it runs by hand too.
#
# usage: codex-checks.sh [folder]   (by default, the checks of the work trysm-codex)
#
# A check is a .py file of the folder, run with no argument; release.py takes the trial release it installs.
# What the checks need is in the docstring of each.
set -euo pipefail
shopt -s nullglob dotglob

checks=${1:-"$(cd "$(dirname "$0")/../.." && pwd)/docs/playbook/works/trysm-codex/checks"}
jobs=4
trial=release-test-3

logs=$(mktemp -d)
trap 'rm -rf "$logs"' EXIT
found=0
unknown=0

# run <file> [argument...] runs one check and says how it ended. The log of one that passed is renamed to
# <name>.pass, which is what counts it as passed.
run() {
  local name=${1##*/} start=$SECONDS status=0
  python3 -I "$@" </dev/null >"$logs/$name" 2>&1 || status=$?
  if ((status == 0)); then
    echo "PASS $name ($((SECONDS - start))s)"
    mv "$logs/$name" "$logs/$name.pass"
  else
    echo "FAIL $name (exit $status, $((SECONDS - start))s)"
  fi
}

for file in "$checks"/*; do
  name=${file##*/}
  if [[ ! -f $file || $name != *.py ]]; then
    echo "FAIL $name: codex-checks does not know how to run it"
    unknown=1
    continue
  fi
  args=()
  [[ $name != release.py ]] || args=("$trial")
  while (($(jobs -rp | wc -l) >= jobs)); do
    wait -n || true # what a check left in $logs says how it ended
  done
  run "$file" "${args[@]}" &
  found=$((found + 1))
done
wait

if ((found == 0)); then
  echo "codex-checks: no check in $checks" >&2
  exit 1
fi

for log in "$logs"/*.py; do
  printf '\n--- output of %s\n' "${log##*/}"
  cat "$log"
done
passed=("$logs"/*.pass)
echo "codex-checks: ${#passed[@]} of $found checks passed"
((${#passed[@]} == found && unknown == 0))
