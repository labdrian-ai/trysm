#!/bin/sh
# codex-setup.sh status|install|remove: the agents and the command rules of trysm in the Codex home, which a
# plugin of Codex cannot carry (trysm-codex-22). The skill codex-setup runs it.
#
# The files are those under setup/ of the plugin this script is in; the target is ${CODEX_HOME:-$HOME/.codex},
# which has to exist. status writes nothing. install makes the files equal to those of the plugin, so an update
# is the same command; remove deletes what was written. What was written is recorded in trysm-setup.sha256 of
# the Codex home, one line "<sha256>  <path>" for each file. A file is written or deleted only when it is absent,
# equal to the plugin's or as recorded: any other one, and a symbolic link, is left as it is and named, the
# others go on, and the exit status is 1. remove leaves in the same way a file as the plugin has it that the
# record does not name. A usage error is 2.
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

# The record, as it is to be: lines "<sha256>  <path>", each ended by a new line. It is read and changed with the
# shell alone, so that no tool that fails can lose a line of it.
nl='
'
record=
# What the record file holds, as far as it is known to be that.
saved=
if [ -f "$record_file" ]; then
  saved='?'
  sum=
  ignored=
  while read -r sum path rest || [ -n "$sum" ]; do
    if [ -z "$rest" ] && is_sum "$sum" && is_ours "$path"; then
      record="$record$sum  $path$nl"
    else
      echo "codex-setup: ignored a line of $record_file that names no file of the setup" >&2
      ignored=yes
    fi
    sum=
  done <"$record_file"
  [ -n "$ignored" ] || [ -z "$record" ] || saved=$record
fi

# recorded PATH: sets found to the hash the record holds for PATH, or to nothing.
recorded() {
  found=
  case $record in
    *"  $1$nl"*)
      found=${record%%"  $1$nl"*}
      found=${found##*"$nl"}
      ;;
  esac
}

# set_record PATH SUM: records SUM for PATH, in its place, or with no SUM forgets PATH.
set_record() {
  recorded "$1"
  [ "$found" != "$2" ] || return 0
  before=$record
  after=
  if [ -n "$found" ]; then
    before=${record%%"$found  $1$nl"*}
    after=${record#*"$found  $1$nl"}
  fi
  record=$before${2:+$2  $1$nl}$after
}

# list_recorded: sets paths to those the record names.
list_recorded() {
  paths=
  left=$record
  while [ -n "$left" ]; do
    line=${left%%"$nl"*}
    left=${left#*"$nl"}
    paths="$paths ${line##* }"
  done
}

# sum_of FILE: sets sum to the SHA-256 of FILE. It is all that files are compared by, so a sha256sum that fails
# ends the run, before anything is done on its answer.
sum_of() {
  if ! sum=$(sha256sum <"$1") || ! is_sum "${sum%% *}"; then
    die "sha256sum could not read $1: stopped"
  fi
  sum=${sum%% *}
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
  [ "$record" != "$saved" ] || return 0
  if [ -z "$record" ]; then
    rm -f "$record_file" || { failed_record; return; }
  else
    printf '%s' "$record" | put "$record_file" || { failed_record; return; }
  fi
  saved=$record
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
list_recorded
for path in $paths; do
  case " $shipped " in *" $path "*) ;; *) dropped="$dropped $path" ;; esac
done

# state_of PATH: sets state to what is in the place of PATH in the Codex home: absent, same (as the plugin's),
# recorded (as the setup wrote it, and not the plugin's), changed, link or other. It sets found as recorded does,
# have to the hash of a file it read and want to that of the plugin's.
state_of() {
  want=
  have=
  if [ -f "$plugin/setup/$1" ]; then
    sum_of "$plugin/setup/$1"
    want=$sum
  fi
  recorded "$1"
  if [ -L "$home/$1" ]; then
    state='link'
  elif [ ! -e "$home/$1" ]; then
    state=absent
  elif [ ! -f "$home/$1" ]; then
    state=other
  elif [ ! -r "$home/$1" ]; then
    state=changed
  else
    sum_of "$home/$1"
    have=$sum
    if [ "$have" = "$want" ]; then
      state=same
    elif [ "$have" = "$found" ]; then
      state=recorded
    else
      state=changed
    fi
  fi
}

# why STATE PATH: why a file in STATE is left as it is.
why() {
  case $1 in
    link) echo 'a symbolic link' ;;
    other) echo 'not a regular file' ;;
    changed)
      recorded "$2"
      if [ -n "$found" ]; then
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
    state_of "$path"
    case $state in
      absent) echo "$path: not installed; install writes it" ;;
      same)
        if [ "$found" = "$have" ]; then
          echo "$path: installed, as the plugin has it; remove deletes it"
        elif [ -n "$found" ]; then
          echo "$path: as the plugin has it, its record is old; install records it, remove deletes it"
        else
          echo "$path: as the plugin has it, not recorded; install records it, remove leaves it"
        fi
        ;;
      recorded) echo "$path: of another version of the plugin; install updates it, remove deletes it" ;;
      *) echo "$path: left: $(why "$state" "$path")" ;;
    esac
  done
  for path in $dropped; do
    state_of "$path"
    case $state in
      absent) ;;
      recorded) echo "$path: no longer shipped; install removes it, remove deletes it" ;;
      *) echo "$path: left: $(why "$state" "$path")" ;;
    esac
  done
}

install() {
  wrote=
  for path in $shipped; do
    state_of "$path"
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
    set_record "$path" "$want"
    save_record
  done
  for path in $dropped; do
    state_of "$path"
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

# A file left because it was changed is forgotten with the record; one that could not be removed stays in it. A
# file as the plugin has it that the record does not name is not the setup's to delete, and is named.
remove() {
  list_recorded
  all=$paths
  [ -n "$record" ] || echo "nothing to remove: $record_file names no file"
  for path in $shipped; do
    state_of "$path"
    if [ "$state" = same ] && [ -z "$found" ]; then
      echo "left $path: as the plugin has it, but not recorded: run install, which records it, then remove"
      status=1
    fi
  done
  for path in $all; do
    state_of "$path"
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
