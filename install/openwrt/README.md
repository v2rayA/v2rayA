# Opt-in updates for packaged OpenWrt builds

This integration is for packagers who ship the service, embedded UI and matching v2raya_core in one v2raya package plus a matching luci-app-v2raya package. Ordinary v2rayA builds keep the weekly release check. The project does not select a distribution feed or signing key.

## Packager contract

- Build the service with `-X github.com/v2rayA/v2rayA/conf.OpenWrtUpdater=enabled` in the Go linker flags. Set both binary versions to the package version, optionally followed by a dot and a revision identifier. Use numeric `major.minor.patch-rN` versions.
- Install `v2raya-update` as root-owned executable `/usr/libexec/v2raya-update`. Use a root-only `/etc/v2raya-update` directory. Provision `feed` there with a single HTTPS base URL and pin the public key as `feed.pub` for usign or `feed.pem.pub` for APK. The local package manager must also trust the key. Preserve this directory across package replacement. Never place it inside the application database directory.
- Serve a dedicated signed index containing just the matching pair under `<base>/24.10/<DISTRIB_ARCH>/` or `<base>/25.12/<DISTRIB_ARCH>/`. Use standard opkg or APK filenames. Run `bash archive-release.sh DIRECTORY VERSION opkg` or `bash archive-release.sh DIRECTORY VERSION apk` before publishing each index. Keep each immutable `archive/VERSION/` alongside later releases. The worker downloads the exact installed pair for rollback.
- Use the v2raya UCI section named config, procd service v2raya and database directory `/etc/v2raya`. At the beginning of start_service in the init script, skip premature package-hook starts during a transaction.

```sh
if [ -e /etc/v2raya-update/transaction/pending ] && [ ! -e /var/run/v2raya-update/start ]; then
    return 0
fi
```

The worker needs the OpenWrt package manager, nftables, fw4 with standard includes and startup order, flock, setsid, wget with CA certificates, jsonfilter, SHA-256 utilities, LuCI, ip-full, kmod-nft-tproxy and the v2ray GeoIP and GeoSite packages. Test the package hooks on a disposable router before deployment.

## Operator behaviour

The setting defaults to off. When a newer release is available, **Update now** installs it once with the same signature, space, guard and rollback checks. The automatic update preference stays unchanged. On a supported build with one administrator, manual and scheduled checks use the same policy. By default checks run at startup and every seven days. Once enabled, a check may start installation. A busy check, a missing archive, failed signature checks or insufficient storage or memory must not interrupt a running service.

Before stopping the service, the worker queries `/api/account` to avoid starting a second core for a version lookup. An unsuccessful or ambiguous reply defers installation. The worker rechecks memory even if both new packages have already been staged. Only a pending download counts towards additional space. Estimated reclaimable memory can justify stopping the service, but staging still requires measured free memory. Full version and account checks run after restart.

After restart, the worker requires three consecutive healthy checks with the same service PID and, if previously running, the same core PID. A stopped core must stay stopped. The worker verifies the PIDs again after the connectivity probe. It allows up to 30 checks for a new release and 90 when restoring the previous release on slow hardware.

Each failed package transfer gets one retry after one second. A completed transfer with the wrong size, digest or signature is rejected immediately. This also applies to the rollback pair.

The signed rollback packages, configuration snapshot and recovery worker must fit on flash together. When both releases cannot fit side by side, the worker can reuse the space occupied by the stopped service and core on the writable overlay. It verifies both complete package pairs, rechecks space after the snapshot and persists the recovery marker before unlinking the binaries. A final check uses measured free space. If this check fails, the worker restores the old release offline and allows a later retry. The installed worker handles the current upgrade, so a device already short of space may need one manual upgrade to get this behavior.

With the forwarding kill switch enabled, flow offload or a missing live guard defers installation. The installer blocks routed clients and LAN DNS before stopping the service. Local management and router-originated connections remain available. Connections can break. The temporary block is released only after health checks and restoration of the normal guard. If both installation and recovery fail, clients can remain offline until repair.

Keep the transaction directory and inspect `logread | grep v2raya-update` and `/etc/v2raya-update/result` from the local network or console. After correcting the fault, with a pending transaction and no active worker, retry offline recovery using `/etc/v2raya-update/transaction/worker boot`. Deleting the firewall include manually can expose clients. See [capture checks and limitations](tests/guard.md).
