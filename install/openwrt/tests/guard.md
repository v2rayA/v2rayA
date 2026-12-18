# OpenWrt guarded upgrade checks

Use disposable x86_64 QEMU guests with two NICs, a LAN client in its own network namespace and the QEMU user network on WAN. Test both OpenWrt 24.10.5 (opkg) and 25.12.5 (apk). Use a signed lab feed and a private subscription. Keep packet captures local.

1. Enable TProxy, RoutingA, Kill Switch and application updates. Verify HTTPS from the LAN client through a working node. Allow direct access to the QEMU gateways `10.0.2.2` and `fec0::2` in both the TProxy and Kill Switch exclusions. Confirm both address families work before testing.
2. Continuously connect to TCP/18792 and send UDP datagrams to ports 18793 and 443 on both gateways. Also query the LAN resolver for unique names such as `ksvm123.example.com` and repeat HTTPS requests to YouTube. Capture WAN traffic before the upgrade as a positive control.
3. Capture LAN and WAN separately with `tcpdump -ni INTERFACE -U -s 256 -w FILE` from guard activation until immediately before release. Reload fw4 during the window. Check a successful upgrade and a broken core with offline rollback. Verify the subscription, application login, original Kill Switch and HTTPS after recovery.
4. On disposable snapshots, fail installation after package replacement and make the rollback checksum file unavailable. Verify the failed state, continued SSH access and packet drops. Rename the recovery worker and power-cycle the VM. Start QEMU filter-dump on both NICs at boot to cover early startup. Verify that only fw4 is needed for blocking, reload it, and check both captures again.
5. Restore the worker and checksum file. Run the recovery worker in boot mode. Require a restored result, working HTTPS, no temporary nftables chains or include, and the normal Kill Switch still active. Also check that enabling flow offload defers installation.

Run the capture assertions for each protected window on the host with tcpdump installed.

```sh
sh check-guard-capture.sh control-wan.pcap protected-lan.pcap protected-wan.pcap
```

Earlier downstream tests on both guests passed the double-failure and missing-worker checks. All six TCP/UDP control combinations reached WAN before blocking. During the failed transaction and the reboot each combination appeared on LAN and none appeared on WAN. No marked DNS query appeared on WAN. SSH remained reachable. YouTube returned HTTP 200 after repair.

The checks cover routed clients on stock fw4 with offload disabled. UDP/443 probes are datagrams, not full QUIC sessions. Router-originated connections remain possible. A privileged ruleset flush, broken fw4 startup, nonstandard forwarding paths and hardware acceleration are outside this evidence.
