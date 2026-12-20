# shellcheck shell=sh
# Sourced, not run: defines wiki_dir, the one place that says which folder holds a project's wiki
# (trysm-standalone-3, trysm-standalone-4).

# wiki_dir <root>: the wiki folder of the project at <root>, relative to it. A folder that holds a
# README.md wins over one that does not; between two that hold one, and between two that do not,
# docs/playbook wins, since the old name keeps being read and written where a project holds it. Where
# neither folder exists it is docs/trysm, where a new wiki is born.
wiki_dir() {
  for candidate in docs/playbook docs/trysm; do
    [ -f "$1/$candidate/README.md" ] && { printf '%s\n' "$candidate"; return; }
  done
  for candidate in docs/playbook docs/trysm; do
    [ -d "$1/$candidate" ] && { printf '%s\n' "$candidate"; return; }
  done
  printf '%s\n' docs/trysm
}
