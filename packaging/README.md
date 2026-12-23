# Private installable preview

Target Ubuntu 24.04 amd64. This is a private engineering build, not a signed release. Build from a clean, committed checkout on Linux. The build host needs Go and the following packages:

```sh
sudo apt-get install build-essential automake libssl-dev libcurl4-openssl-dev libjansson-dev libgmp-dev zlib1g-dev git file dpkg-dev
bash packaging/build-deb.sh 0.1.0~dev3
(cd dist && sha256sum -c SHA256SUMS)
```

The builder uses the actual Go CLI from the checkout (checks its VCS build metadata) and builds unmodified cpuminer-opt v26.1 at `b34565bfaca5da9ed894a326e3ba0dfe459550a4`. The portable candidate uses x86-64/generic compiler flags, not the build host's native CPU optimizations; runtime compatibility and performance must be established on target hardware. Runtime dependencies are derived from the miner by dpkg-shlibdeps.

The output includes the Debian package, complete pinned upstream source archive, upstream license files, miner build script and build metadata, with a SHA256 manifest. The package installs `/usr/bin/solowolf`, `/usr/lib/solowolf/cpuminer` and upstream notices/build information under `/usr/share/doc/solowolf`. It does not configure or start a service. The lab executable fallback has been removed. The upstream LICENSE refers to GPLv2, with individual file notices retained in the source archive; before distribution, review all third-party licensing and provide corresponding source and relevant build/install scripts alongside the binary. This is not a completed redistribution clearance or a selection of SoloWolf's own license.

Do not publish this candidate or reuse the old dev1 fixture. Use a distinct tag/version for each release build. For a future private lab release, use a trusted build digest, not a checksum fetched from the same untrusted download. Public mode is deliberately disabled until publisher authenticity verification exists.

```sh
bash packaging/install.sh "$TAG" "$SHA256" private
```

SOLOWOLF_VERIFY_ONLY=1 checks the download without installing it. A conflicting manual CLI or miner stops installation. Inspect it before moving it. Run solowolf inspect after installation. Removing the package retains user configuration; do not remove a running managed miner before explicitly stopping it. Clean install, real version upgrade/rollback, offline bundle, safe uninstall and signing are still acceptance gates.

## Version and update metadata

`solowolf version` and `solowolf version --json` expose the build-bound package, CLI revision, expected bundled miner version/revision and target. They do not execute the miner or access the network. The package builder generates `update-manifest.unsigned.json` from the exact binary and package digest; add reviewed change notes before signing. It is not a trusted manifest and intentionally has an empty change list. Build the public client with the owner's verified 32-byte Ed25519 public key (lowercase hex via `SOLOWOLF_UPDATE_PUBLIC_KEY`); the private preview has no key. No private signing key belongs in Git or CI.

`solowolf update check` is explicit and read-only. With a trusted key, it fetches `update-manifest.json` and `update-manifest.sig` from the official GitHub Releases endpoint; the signature is hex-encoded Ed25519 over the exact manifest bytes. It refuses invalid signatures, unsupported targets, malformed metadata, older versions and same-version component mismatches; package ordering uses dpkg. It does not install, download a package or alter service state. Without a trusted key, it returns unavailable before the network. A signed manifest can be replayed while still newer than the installed version; freshness/rollback protection beyond installed-version comparison and signing workflow remain pre-publication gates. Public installer signature verification remains pending.
