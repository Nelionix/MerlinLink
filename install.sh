#!/bin/sh
set -eu
umask 077
PATH=/sbin:/bin:/usr/sbin:/usr/bin
export PATH
cd "$(dirname "$0")"
fail() { echo "$*" >&2; exit 1; }
# Some Merlin BusyBox builds omit id. Linux lists real, effective, saved and filesystem UIDs.
require_admin() {
 while read -r field real effective rest; do
  [ "$field" = "Uid:" ] || continue
  [ "$effective" = 0 ] && return 0
  echo "Run on the router as admin (effective UID 0 required)" >&2
  exit 1
 done < "/proc/$$/status"
 echo "Cannot verify effective UID from /proc/$$/status" >&2
 exit 1
}
require_admin

# Merlin can build ash without the command builtin. Search only our fixed PATH.
has_tool() (
 IFS=:
 for dir in $PATH; do
  if [ -f "$dir/$1" ] && [ -x "$dir/$1" ]; then exit 0; fi
 done
 exit 1
)
for util in nvram wl service readlink; do
 has_tool "$util" || fail "Missing executable: $util (searched $PATH)"
done
[ -d /jffs ] && [ -w /jffs ] && [ "$(nvram get jffs2_scripts)" = 1 ] || fail "Enable JFFS custom scripts and configs first"
case "$(uname -m)" in
 aarch64|arm64) arch=arm64;;
 armv7*|armv8l) arch=armv7;;
 *) fail "Need an ARMv7 or ARM64 router";;
esac
binary=bin/merlin-link-$arch
# Check the package before executing anything from it. Some firmware builds
# ship only OpenSSL, or sha256sum without the -c option.
if has_tool sha256sum; then
 digest() {
  result=$(sha256sum < "$1") || return 1
  echo "${result%% *}"
 }
elif has_tool openssl; then
 digest() {
  result=$(openssl dgst -sha256 < "$1") || return 1
  echo "${result##* }"
 }
else
 fail "Cannot verify package: need sha256sum or openssl"
fi
[ -f SHA256SUMS ] || fail "Missing SHA256SUMS"
checked=" "
while read -r expected file; do
 case "$file" in ''|/*|*..*|*[!A-Za-z0-9_./-]*) fail "Invalid path in SHA256SUMS";; esac
 [ -f "$file" ] && [ ! -L "$file" ] || fail "Missing or invalid package file: $file"
 actual=$(digest "$file") || fail "Cannot calculate SHA-256: $file"
 [ "${#expected}" = 64 ] && [ "$actual" = "$expected" ] || fail "Checksum error: $file"
 checked="$checked$file "
done < SHA256SUMS
for file in "$binary" scripts/merlin-link scripts/skin.css install.sh; do
 case "$checked" in *" $file "*) :;; *) fail "Missing checksum: $file";; esac
done
echo "Package SHA-256 OK"
chmod 700 "$binary"
"$binary" -check
base=/jffs/addons/merlin-link
ctl=/jffs/scripts/merlin-link
hook=/jffs/scripts/services-start
for name in "$base" "$base/state" "$ctl" "$hook"; do
 [ ! -L "$name" ] || fail "Refusing to overwrite a symlink: $name"
done
if [ -f "$hook" ] && [ -s "$hook" ]; then
 head -1 "$hook" | grep -q '^#!' || fail "Expected a shell script with a shebang: $hook"
 [ -x "$hook" ] || fail "Existing services-start is not executable"
fi
if [ -f "$ctl" ] && ! grep -Fq '# Lifecycle for Asuswrt-Merlin.' "$ctl"; then fail "Existing $ctl belongs to another add-on"; fi
required=$(du -k "$binary" | awk 'NR==1 {print $1+1024}')
available=$(df -k /jffs | awk 'END {print $(NF-2)}')
[ "$available" -gt "$required" ] || fail "Not enough space in JFFS"
mkdir -p /jffs/scripts "$base/state"
chmod 700 "$base" "$base/state"
cp "$binary" "$base/merlin-link.new"
chmod 700 "$base/merlin-link.new"
if [ -x "$ctl" ]; then
 "$ctl" stop
 if [ -f "$base/theme" ]; then "$ctl" theme-off; touch "$base/theme"; fi
else
 touch "$base/theme"
fi
mv "$base/merlin-link.new" "$base/merlin-link"
cp scripts/skin.css "$base/skin.css"
cp scripts/merlin-link "$ctl"
chmod 700 "$ctl"
"$ctl" start
if [ ! -s "$hook" ]; then printf '#!/bin/sh\n' > "$hook"; chmod 700 "$hook"; fi
if ! grep -Fq '/jffs/scripts/merlin-link start ' "$hook"; then
 sed -i '1a\
/jffs/scripts/merlin-link start >/dev/null 2>\&1 \& # merlin-link' "$hook"
fi
"$ctl" status
echo "Panel via SSH forwarding to 127.0.0.1:8787"
echo "Panel key file: $base/state/ui.key"
