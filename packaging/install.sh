#!/usr/bin/env bash
set -euo pipefail
tag=${1:?pass a release tag}
digest=${2:?pass a trusted package SHA256}
[[ $tag =~ ^v[0-9][0-9a-z.-]*$ && $digest =~ ^[0-9a-f]{64}$ ]] || exit 2
repo=hamedtanha/solowolf
asset=solowolf-linux-amd64.deb
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
case ${3:-private} in
    private) gh release download "$tag" --repo "$repo" --pattern "$asset" ;;
    public) echo "Public installation disabled until publisher signature verification is implemented." >&2; exit 2 ;;
    *) exit 2 ;;
esac
printf '%s  %s\n' "$digest" "$asset" | sha256sum --check -
if [[ ${SOLOWOLF_VERIFY_ONLY:-0} == 1 ]]; then exit 0; fi
. /etc/os-release
if [[ $ID != ubuntu || $VERSION_ID != 24.04 || $(dpkg --print-architecture) != amd64 ]]; then
    echo 'This preview requires Ubuntu 24.04 amd64.' >&2
    exit 1
fi
sudo apt-get install -y --no-remove "./$asset"
echo 'SoloWolf ready. Run solowolf inspect. No miner has been started.'
