#!/bin/sh
# Run with sh or busybox sh. Only execute the privilege gate, never touch JFFS.
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for script in install.sh scripts/merlin-link; do
 sed -n '/^require_admin() {$/,/^require_admin$/p' "$script" > "$tmp/gate"
 grep -qx require_admin "$tmp/gate"
 sed 's|/proc/\$\$/status|$tmp/status|g' "$tmp/gate" > "$tmp/check"
 check() {
  printf 'Name:\tsh\n%s\n' "$1" > "$tmp/status"
  result=0
  # Minimal ash may also need external [ and echo. Hide only id.
  (id() { return 127; }; . "$tmp/check") 2>"$tmp/error" || result=$?
  [ "$result" = "$2" ] || { cat "$tmp/error"; exit 1; }
  if [ "$result" = 0 ]; then
   [ ! -s "$tmp/error" ]
  else
   grep -qi 'effective UID' "$tmp/error"
  fi
 }
 check 'Uid: 0 0 0 0' 0
 check 'Uid: 1000 0 0 0' 0
 check 'Uid: 0 1000 0 0' 1
 check 'Uid: 1000 1000 1000 1000' 1
 check 'Uid: 0' 1
 check 'Gid: 0 0 0 0' 1
 echo "$script OK"
done
