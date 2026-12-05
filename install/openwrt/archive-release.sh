#!/usr/bin/env bash
# Keep the exact signed artifacts for unattended rollback, including skipped releases.
set -euo pipefail
dir=${1:?feed directory for one architecture}
version=${2:?package version}
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+-r[0-9]+$ ]]
cd "$dir"
case "$3" in
    apk) files=(packages.adb "v2raya-$version.apk" "luci-app-v2raya-$version.apk") ;;
    opkg) files=(Packages Packages.sig v2raya_"${version}"_*.ipk "luci-app-v2raya_${version}_all.ipk") ;;
    *) exit 1 ;;
esac
mkdir -p "archive/$version"
for file in "${files[@]}"; do
    target="archive/$version/$file"
    if [[ -e $target ]]; then
        cmp "$file" "$target"
    else
        install -m644 "$file" "$target"
    fi
done
