#!/usr/bin/env bash
set -euo pipefail
umask 022
version=${1:?missing version}
binary=${2:?missing CLI}
[[ $version =~ ^[0-9][0-9a-z.+~]*$ ]] || exit 2
dpkg --validate-version "$version"
[[ $(LC_ALL=C file -b "$binary") == "ELF 64-bit LSB executable, x86-64,"* ]] || {
    echo 'Expected a Linux amd64 executable' >&2
    exit 1
}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
root=$tmp/root
mkdir -p "$root/DEBIAN" "$root/usr/bin" dist
install -m 0755 "$binary" "$root/usr/bin/solowolf"
cat > "$root/DEBIAN/control" <<EOF
Package: solowolf
Version: $version
Architecture: amd64
Maintainer: SoloWolf <hamedtanha@users.noreply.github.com>
Section: utils
Priority: optional
Depends: systemd
Description: SoloWolf local terminal for monitoring mining services
 This preview installs the CLI only. No miner is started or enabled.
EOF
cat > "$root/DEBIAN/preinst" <<'EOF'
#!/bin/sh
set -eu
for path in /usr/local/bin/solowolf /usr/bin/solowolf; do
    if [ -e "$path" ] || [ -L "$path" ]; then
        if [ "$path" = /usr/bin/solowolf ] && [ "$1" = upgrade ] &&
            dpkg-query -L solowolf 2>/dev/null | grep -Fxq "$path"; then
            continue
        fi
        echo "SoloWolf found an existing $path. Review and back it up before installing." >&2
        exit 1
    fi
done
EOF
chmod 0755 "$root/DEBIAN/preinst"
dpkg-deb --root-owner-group -Zxz --build "$root" "$tmp/solowolf-linux-amd64.deb"
mv -f "$tmp/solowolf-linux-amd64.deb" dist/
(cd dist && sha256sum solowolf-linux-amd64.deb > SHA256SUMS)
