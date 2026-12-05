#!/bin/sh
set -eu
cd "$(dirname "$0")"
tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT
sed -n '/^packages() {/,/^}/p; /^snapshot_accounts() {/,/^}/p' ../v2raya-update > "$tmpdir/functions"
. "$tmpdir/functions"
fail() { echo "$1"; exit 1; }
sleep() { echo "$1" >> "$tmpdir/delays"; }
pm=opkg
hash=$(printf good | sha256sum | cut -d' ' -f1)
echo "v2raya v arch 4 4 $hash" > "$tmpdir/meta"
wget() {
    echo x >> "$tmpdir/calls"
    case "$fault" in
        transient|bad_retry) [ "$(wc -l < "$tmpdir/calls")" -gt 1 ] || { echo partial > "$5"; return 1; } ;;
        persistent) return 1 ;;
        short) printf abc > "$5"; return 0 ;;
    esac
    case "$fault" in
        corrupt|bad_retry) printf 'bad!' > "$5"; return 0 ;;
    esac
    printf good > "$5"
}
fault=transient
packages "$tmpdir" feed
[ "$(wc -l < "$tmpdir/calls")" -eq 2 ]
[ "$(cat "$tmpdir/delays")" = 1 ]
check_failure() {
    fault=$1
    : > "$tmpdir/delays"
    : > "$tmpdir/calls"
    if result=$(packages "$tmpdir" feed 2>/dev/null); then exit 1; fi
    [ "$(echo "$result" | tail -n 1)" = "$2" ]
    [ "$(wc -l < "$tmpdir/calls")" -eq "$3" ]
    [ "$(cat "$tmpdir/delays")" = "$4" ]
}
check_failure persistent network 2 1
check_failure bad_retry signature 2 1
check_failure short signature 1 ""
check_failure corrupt signature 1 ""

txn=$tmpdir run=$tmpdir address=localhost
wget() { [ "$5" = http://localhost/api/account ] && [ "$reply" != timeout ]; }
jsonfilter() {
    case "$3:$4" in
        -e:@.code) if [ "$reply" = error ]; then echo ERROR; else echo SUCCESS; fi ;;
        -t:@.data.hasAnyAccounts) case "$reply" in string|null) echo "$reply" ;; *) echo boolean ;; esac ;;
        -e:@.data.hasAnyAccounts)
            case "$reply" in
                missing) return 1 ;;
                true) echo true ;;
                *) echo false ;;
            esac ;;
        *) return 1 ;;
    esac
}
for reply in timeout missing error string null; do
    result=$(snapshot_accounts) && exit 1
    [ "$result" = deferred ]
    [ ! -e "$txn/accounts" ]
done
reply=false
snapshot_accounts
[ ! -e "$txn/accounts" ]
reply=true
snapshot_accounts
[ -f "$txn/accounts" ]
echo "Update preflight checks passed"
