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
case ${3:-public} in
    private) gh release download "$tag" --repo "$repo" --pattern "$asset" ;;
    public) curl --proto '=https' --proto-redir '=https' -fsSL "https://github.com/$repo/releases/download/$tag/$asset" -o "$asset" ;;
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
echo 'CLI ready. Run solowolf inspect. No miner has been installed.'
