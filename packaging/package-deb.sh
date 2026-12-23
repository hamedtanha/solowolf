#!/usr/bin/env bash
# Internal helper: package the CLI built from this checkout and the pinned miner.
set -euo pipefail
umask 022
version=${1:?missing version}
revision=${2:?missing source revision}
binary=${3:?missing CLI}
miner_dir=${4:?missing miner directory}
out=${5:?missing output directory}
[[ $version =~ ^[0-9][0-9a-z.+~]*$ && $revision =~ ^[0-9a-f]{40}$ ]] || exit 2
test "$revision" = "$(git rev-parse HEAD)"
dpkg --validate-version "$version"
miner=$miner_dir/cpuminer
for executable in "$binary" "$miner"; do
    [[ $(LC_ALL=C file -b "$executable") == "ELF 64-bit LSB executable, x86-64,"* || \
       $(LC_ALL=C file -b "$executable") == "ELF 64-bit LSB pie executable, x86-64,"* ]] || exit 1
done
build_info=$(go version -m "$binary")
grep -Eq '^[[:space:]]+path[[:space:]]+github.com/hamedtanha/solowolf/cmd/solowolf$' <<<"$build_info"
grep -Eq "^[[:space:]]+build[[:space:]]+vcs.revision=$revision$" <<<"$build_info"
grep -Eq '^[[:space:]]+build[[:space:]]+vcs.modified=false$' <<<"$build_info"
grep -Fxq 'revision=b34565bfaca5da9ed894a326e3ba0dfe459550a4' "$miner_dir/cpuminer-build-info.txt"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
root=$tmp/root
mkdir -p "$root/DEBIAN" "$root/usr/bin" "$root/usr/lib/solowolf" "$root/usr/share/doc/solowolf" "$tmp/debian" "$out"
# Derive runtime dependencies from the actual dynamically linked miner.
cat > "$tmp/debian/control" <<'EOF'
Source: solowolf
Section: utils
Priority: optional
Maintainer: SoloWolf <hamedtanha@users.noreply.github.com>

Package: solowolf
Architecture: amd64
Description: SoloWolf
EOF
deps=$(cd "$tmp" && dpkg-shlibdeps -O -e"$(realpath "$miner")" | sed -n 's/^shlibs:Depends=//p')
test -n "$deps"
install -m 0755 "$binary" "$root/usr/bin/solowolf"
install -m 0755 "$miner" "$root/usr/lib/solowolf/cpuminer"
doc=$root/usr/share/doc/solowolf
for name in cpuminer-opt-COPYING cpuminer-opt-LICENSE cpuminer-opt-build.sh cpuminer-build-info.txt; do
    install -m 0644 "$miner_dir/$name" "$doc/$name"
done
printf 'SoloWolf revision: %s\n%s\n' "$revision" "$build_info" > "$doc/build-info.txt"
cat > "$root/DEBIAN/control" <<EOF
Package: solowolf
Version: $version
Architecture: amd64
Maintainer: SoloWolf <hamedtanha@users.noreply.github.com>
Section: utils
Priority: optional
Depends: systemd, $deps
Description: SoloWolf local terminal for Bitcoin solo mining
 Includes the CLI and a separate pinned CPU miner. No service is provisioned,
 started or enabled by package installation.
EOF
cat > "$root/DEBIAN/preinst" <<'EOF'
#!/bin/sh
set -eu
for path in /usr/local/bin/solowolf /usr/bin/solowolf /usr/lib/solowolf/cpuminer; do
    if [ -e "$path" ] || [ -L "$path" ]; then
        if [ "$path" != /usr/local/bin/solowolf ] && [ "$1" = upgrade ] &&
            [ -f "$path" ] && [ ! -L "$path" ] &&
            dpkg-query -L solowolf 2>/dev/null | grep -Fxq "$path"; then
            continue
        fi
        echo "SoloWolf found an existing $path. Review and back it up before installing." >&2
        exit 1
    fi
done
EOF
chmod 0755 "$root/DEBIAN/preinst"
(cd "$root" && find usr -type f -print0 | sort -z | xargs -0 md5sum > DEBIAN/md5sums)
dpkg-deb --root-owner-group -Zxz --build "$root" "$out/solowolf-linux-amd64.deb"
