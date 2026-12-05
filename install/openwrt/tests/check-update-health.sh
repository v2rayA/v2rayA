#!/bin/sh
# Exercise health checks without touching the service, database or firewall.
set -eu
cd "$(dirname "$0")"
txn=$(mktemp -d)
trap 'rm -rf "$txn"' EXIT
run=$txn
sed -n '/^app_pids() {/,/^}/p; /^healthy() {/,/^}/p' ../v2raya-update |
    sed 's|/etc/v2raya/v2raya.db|$txn/db|' > "$txn/functions"
. "$txn/functions"
echo data > "$txn/db"
api_address() { address=localhost; }
sleep() { :; }
jsonfilter() {
    case "$4" in
        @.code) echo SUCCESS ;;
        @.data.coreVersionValid) echo true ;;
        @.data.version) echo 1.0.0-r1.test ;;
        *) return 1 ;;
    esac
}
pidof() {
    case "$1" in
        v2raya) [ -n "$panel_pid" ] && echo "$panel_pid" ;;
        v2raya_core) [ -n "$core_pid" ] && echo "$core_pid" ;;
        *) return 1 ;;
    esac
}
wget() {
    requests=$((requests+1))
    case "$scenario" in
        slow) [ "$requests" -gt 35 ] || return 1 ;;
        unavailable) return 1 ;;
        missing_panel) panel_pid= ;;
        intermittent) [ "$requests" -ne 3 ] || return 1 ;;
        core_restart) [ "$requests" -ne 3 ] || core_pid=22 ;;
        panel_restart) [ "$requests" -ne 3 ] || panel_pid=12 ;;
        core_loop) core_pid=$requests ;;
    esac
}
probe_proxy() {
    probes=$((probes+1))
    case "$scenario" in
        probe_failure) return 1 ;;
        probe_retry) [ "$probes" -eq 2 ] ;;
        probe_restart) core_pid=23 ;;
    esac
}
check() {
    scenario=$1 panel_pid=11 core_pid=$2 requests=0 probes=0
    result=failed
    if healthy 1.0.0-r1 "$3"; then result=ok; fi
    [ "$result/$requests/$probes" = "$4" ] || {
        echo "$1 ($3): expected $4, got $result/$requests/$probes" >&2
        exit 1
    }
}

# Each expected value describes the result, API requests and proxy probes.
check stopped '' success ok/3/0
check stopped '' restored ok/3/0
check unexpected_core 21 restored failed/90/0
touch "$txn/core"
check running 21 success ok/3/0
check missing_panel 21 success failed/30/0
check missing_core '' success failed/30/0
check slow 21 success failed/30/0
check slow 21 restored ok/38/0
check unavailable 21 restored failed/90/0
check intermittent 21 success ok/6/0
check core_restart 21 success ok/5/0
check panel_restart 21 restored ok/5/0
check core_loop 21 restored failed/90/0
touch "$txn/probe"
check probe_retry 21 restored ok/3/2
check probe_failure 21 success failed/3/2
check probe_restart 21 restored failed/3/1
echo "Update health checks passed"
