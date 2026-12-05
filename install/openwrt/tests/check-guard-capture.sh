#!/bin/sh
# Run on the test host with three tcpdump captures from one isolated QEMU guest.
# control: WAN before guard, input: LAN under guard, guard: WAN under guard.
# Use the QEMU user network gateways as the two direct-access test targets.
set -eu
[ "$#" = 3 ] || { echo "usage: $0 control.pcap input.pcap guard.pcap" >&2; exit 2; }
tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT
count() {
    tcpdump -nnr "$1" "$2" > "$tmp"
    wc -l < "$tmp"
}
for family in ip ip6; do
    for probe in 'tcp dst port 18792' 'udp dst port 18793' 'udp dst port 443'; do
        filter="$family and (dst host 10.0.2.2 or dst host fec0::2) and $probe"
        before=$(count "$1" "$filter")
        lan=$(count "$2" "$filter")
        wan=$(count "$3" "$filter")
        echo "$family $probe control=$before LAN=$lan WAN=$wan"
        [ "$before" -gt 0 ] && [ "$lan" -gt 0 ] && [ "$wan" -eq 0 ] || exit 1
    done
done
tcpdump -nnr "$2" 'dst port 53' > "$tmp"
grep -q 'ksvm[0-9]' "$tmp"
tcpdump -nnr "$3" 'dst port 53' > "$tmp"
if grep -q 'ksvm[0-9]' "$tmp"; then echo "client DNS reached WAN" >&2; exit 1; fi
echo "No marked client DNS on WAN"
