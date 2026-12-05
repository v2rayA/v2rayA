#!/bin/sh
# Exercise the actual updater gates without stopping a service or writing to /etc.
set -eu
cd "$(dirname "$0")"
tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT
sed -n '/^check_flash() {/,/^prepare() {/ { /^prepare() {/!p; }' ../v2raya-update > "$tmpdir/gates"
. "$tmpdir/gates"
old=$tmpdir/old
next=$tmpdir/next
state=$tmpdir
mkdir "$old" "$next"
printf 'main v arch 25209578 26161393\nui v all 7482 16122\n' > "$old/meta"
printf 'main v arch 25211684 26164398\nui v all 7485 16122\n' > "$next/meta"
du() { echo 1076; }
free_kb() { echo "$free"; }
memory() { echo "$ram"; }
reclaimable() { echo "$anon"; }
fail() { echo "$1"; exit 1; }
status() { :; }
packages() { echo unexpected-download; exit 1; }
reject() {
    result=$("$@") && exit 1
    [ "$result" = space ]
}

free=58656 ram=32412 anon=66000
check_flash 24625
kb=$(download_kb)
check_projected "$kb"
# The post-stop gate must use measured memory alone.
reject stage_next example
anon=15000
reject check_projected "$kb"
ram=29552 anon=30920
reject check_projected "$kb"
ram=60000 anon=0
check_projected "$kb"
free=50000
reject check_flash 24625
free=24000
reject check_projected "$kb"
echo "Resource checks passed"
