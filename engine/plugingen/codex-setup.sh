#!/bin/sh
# codex-setup.sh status|install|remove: the agents and the command rules of trysm in the Codex home, which a
# plugin of Codex cannot carry (trysm-codex-22). The skill codex-setup runs it.
#
# The files are those under setup/ of the plugin this script is in; the target is ${CODEX_HOME:-$HOME/.codex},
# which has to exist. status writes nothing. install makes the files equal to those of the plugin, so an update
# is the same command; remove deletes what was written. What was written is recorded in trysm-setup.sha256 of
# the Codex home, one line "<sha256>  <path>" for each file. A file is written or deleted only when it is absent,
# equal to the plugin's or as recorded: any other one, and a symbolic link, is left as it is and named, the
# others go on, and the exit status is 1. A usage error is 2.
set -u

usage() {
  echo 'usage: codex-setup.sh status|install|remove' >&2
  exit 2
}
[ $# -eq 1 ] || usage
case $1 in status | install | remove) verb=$1 ;; *) usage ;; esac

die() {
  echo "codex-setup: $1" >&2
  exit 1
}
plugin=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd) || die 'cannot find the folder of the plugin'
if [ -n "${CODEX_HOME:-}" ]; then
  home=$CODEX_HOME
else
  [ -n "${HOME:-}" ] || die 'neither CODEX_HOME nor HOME is set'
  home=$HOME/.codex
fi
[ -d "$home" ] || die "$home is not a folder: it is the Codex home, which Codex creates when it first runs"
command -v sha256sum >/dev/null || die 'sha256sum is not on the PATH'
record_file=$home/trysm-setup.sha256
[ ! -e "$record_file" ] || [ -f "$record_file" ] || die "$record_file is not a file: nothing was changed"

# The temporary file of a write in progress, which no end of the script leaves behind.
tmp=
trap 'rm -f "$tmp"' EXIT
trap 'exit 1' HUP INT TERM

# is_ours PATH: whether PATH, relative to the Codex home, is one the setup may write or delete. The record is a
# file anyone may have written, so nothing else in it is acted on.
is_ours() {
  case $1 in
    rules/trysm.rules) return 0 ;;
    agents/trysm-*.toml)
      name=${1#agents/trysm-}
      case ${name%.toml} in '' | *[!A-Za-z0-9_-]*) return 1 ;; esac
      return 0
      ;;
  esac
  return 1
}

is_sum() {
  [ ${#1} -eq 64 ] || return 1
  case $1 in *[!0-9a-f]*) return 1 ;; esac
}

# The record, as it is to be: lines "<sha256>  <path>", each ended by a new line.
record=
if [ -f "$record_file" ]; then
  sum=
  while read -r sum path rest || [ -n "$sum" ]; do
    if [ -z "$rest" ] && is_sum "$sum" && is_ours "$path"; then
      record="$record$sum  $path
"
    else
      echo "codex-setup: ignored a line of $record_file that names no file of the setup" >&2
    fi
    sum=
  done <"$record_file"
fi

recorded() {
  printf '%s' "$record" | awk -v path="$1" '$2 == path { print $1; exit }'
}

# set_record PATH SUM: records SUM for PATH, or with no SUM forgets PATH.
set_record() {
  record=$({
    printf '%s' "$record" | awk -v path="$1" '$2 != path'
    [ -z "$2" ] || printf '%s  %s\n' "$2" "$1"
  } | LC_ALL=C sort -k 2)
  [ -z "$record" ] || record="$record
"
}

sum_of() {
  sha256sum <"$1" | cut -d ' ' -f 1
}

# put DEST: writes its input into a temporary file beside DEST and renames it over DEST, so that DEST is whole,
# the old one or the new one.
put() {
  tmp=$(mktemp "${1%/*}/.trysm-setup.XXXXXX") || return 1
  if cat >"$tmp" && chmod 644 "$tmp" && mv -f "$tmp" "$1"; then
    tmp=
    return 0
  fi
  rm -f "$tmp"
  tmp=
  return 1
}

status=0

# save_record writes the record when it changed, and removes it when it names no file. It is called after each
# file, so that a run cut in the middle leaves at most one file unrecorded, which the next run records.
save_record() {
  if [ -z "$record" ]; then
    [ ! -e "$record_file" ] || rm -f "$record_file" || failed_record
  elif ! printf '%s' "$record" | cmp -s - "$record_file"; then
    printf '%s' "$record" | put "$record_file" || failed_record
  fi
}

failed_record() {
  echo "failed $record_file: the record could not be written"
  status=1
}

# The files of the plugin. Without them, every file written would count as no longer shipped.
shipped=
for source in "$plugin"/setup/agents/trysm-*.toml; do
  [ -f "$source" ] && is_ours "agents/${source##*/}" && shipped="$shipped agents/${source##*/}"
done
if [ -z "$shipped" ] || [ ! -s "$plugin/setup/rules/trysm.rules" ]; then
  die "the plugin at $plugin holds no agents and command rules: nothing was changed"
fi
shipped="$shipped rules/trysm.rules"
# The recorded files the plugin no longer ships.
dropped=
for path in $(printf '%s' "$record" | awk '{ print $2 }'); do
  case " $shipped " in *" $path "*) ;; *) dropped="$dropped $path" ;; esac
done

# state_of PATH: what is in the place of PATH in the Codex home: absent, same (as the plugin's), recorded (as the
# setup wrote it, and not the plugin's), changed, link or other.
state_of() {
  if [ -L "$home/$1" ]; then
    echo link
  elif [ ! -e "$home/$1" ]; then
    echo absent
  elif [ ! -f "$home/$1" ]; then
    echo other
  elif [ -f "$plugin/setup/$1" ] && cmp -s "$home/$1" "$plugin/setup/$1"; then
    echo same
  elif [ -n "$(recorded "$1")" ] && [ "$(recorded "$1")" = "$(sum_of "$home/$1")" ]; then
    echo recorded
  else
    echo changed
  fi
}

# why STATE PATH: why a file in STATE is left as it is.
why() {
  case $1 in
    link) echo 'a symbolic link' ;;
    other) echo 'not a regular file' ;;
    changed)
      if [ -n "$(recorded "$2")" ]; then
        echo 'changed by hand since the setup wrote it'
      else
        echo 'not written by the setup'
      fi
      ;;
  esac
}

leave() {
  echo "left $1: $(why "$2" "$1")"
  status=1
}

delete() {
  if rm -f "$home/$1"; then
    echo "removed $1"
    set_record "$1" ''
  else
    echo "failed $1: it could not be removed"
    status=1
  fi
}

show() {
  echo "Codex home: $home"
  echo "Plugin: $plugin"
  for path in $shipped; do
    state=$(state_of "$path")
    case $state in
      absent) echo "$path: not installed; install writes it" ;;
      same) echo "$path: installed, as the plugin has it" ;;
      recorded) echo "$path: of another version of the plugin; install updates it" ;;
      *) echo "$path: left: $(why "$state" "$path")" ;;
    esac
  done
  for path in $dropped; do
    state=$(state_of "$path")
    case $state in
      absent) ;;
      recorded) echo "$path: no longer shipped; install removes it" ;;
      *) echo "$path: left: $(why "$state" "$path")" ;;
    esac
  done
}

install() {
  wrote=
  for path in $shipped; do
    state=$(state_of "$path")
    case $state in
      same) echo "current $path" ;;
      absent | recorded)
        if mkdir -p "$home/${path%/*}" && put "$home/$path" <"$plugin/setup/$path"; then
          echo "written $path"
          wrote=yes
        else
          echo "failed $path: it could not be written"
          status=1
          continue
        fi
        ;;
      *)
        leave "$path" "$state"
        continue
        ;;
    esac
    set_record "$path" "$(sum_of "$plugin/setup/$path")"
    save_record
  done
  for path in $dropped; do
    state=$(state_of "$path")
    case $state in
      absent) set_record "$path" '' ;;
      recorded)
        delete "$path"
        wrote=yes
        ;;
      *) leave "$path" "$state" ;;
    esac
    save_record
  done
  [ -z "$wrote" ] || echo 'Start a new Codex session: Codex reads agents and command rules only as a session starts.'
}

# A file left because it was changed is forgotten with the record; one that could not be removed stays in it.
remove() {
  [ -n "$record" ] || echo "nothing to remove: $record_file names no file"
  for path in $(printf '%s' "$record" | awk '{ print $2 }'); do
    state=$(state_of "$path")
    case $state in
      absent) set_record "$path" '' ;;
      same | recorded) delete "$path" ;;
      *)
        leave "$path" "$state"
        set_record "$path" ''
        ;;
    esac
  done
  save_record
}

if [ "$verb" != status ]; then
  [ -w "$home" ] || die "cannot write in $home: nothing was changed; inside the sandbox of Codex it is read-only"
fi
case $verb in
  status) show ;;
  install) install ;;
  remove) remove ;;
esac
exit $status
