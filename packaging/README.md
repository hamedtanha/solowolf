# Packaging and signed installation

Target Ubuntu 24.04 amd64. Builds remain private until publication is approved. Build from a clean, committed checkout on Linux. The build host needs Go and the following packages:

```sh
sudo apt-get install build-essential automake libssl-dev libcurl4-openssl-dev libjansson-dev libgmp-dev zlib1g-dev git file dpkg-dev
bash packaging/build-deb.sh 0.1.0~dev4
(cd dist && sha256sum -c SHA256SUMS)
```

The builder uses the actual Go CLI from the checkout (checks its VCS build metadata) and builds unmodified cpuminer-opt v26.1 at `b34565bfaca5da9ed894a326e3ba0dfe459550a4`. Two independent builds use the same corresponding source archive: x86-64/generic SSE2 and explicit `-mavx2 -maes` (never `-march=native`). The stable `/usr/lib/solowolf/cpuminer` launcher uses all visible CPU flag records in `/proc/cpuinfo`; missing, mixed or incomplete evidence selects the SSE2 baseline. It replaces itself with the engine via `exec`, without extra user configuration or a background process. The optimized engine requires the AVX/AVX2, AES and prerequisite flags in `cpu-avx2.awk`; no optimized binary is executed automatically on an unverified CPU. Runtime dependencies are derived from both miners by dpkg-shlibdeps. CPU features are assumed stable while a miner runs; restart after CPU/VM capability changes. Test the actual SSE2 fallback on old hardware as well as AVX2 on the LAB before publication.

The output includes the Debian package, complete pinned upstream source archive, upstream license files, miner build script and build metadata, with a SHA256 manifest. The package installs `/usr/bin/solowolf`, the `/usr/lib/solowolf/cpuminer` launcher, both engine variants and its CPU selector, and upstream notices/build information under `/usr/share/doc/solowolf`. It does not configure or start a service. The lab executable fallback has been removed. The upstream LICENSE refers to GPLv2, with individual file notices retained in the source archive; before distribution, review all third-party licensing and provide corresponding source and relevant build/install scripts alongside the binary. This is not a completed redistribution clearance or a selection of SoloWolf's own license.

## Signed installation

Use a distinct tag/version for every release build.
Do not reuse the old dev1 fixture.

Obtain the installer from a trusted checkout.
The installer verifies the Ed25519 publisher signature,
release version, target and package SHA256 before installation.

The target needs Bash, OpenSSL and Python 3.
No Go compiler is required.
Private downloads require authenticated gh.

```sh
bash packaging/install.sh v0.1.0-rc1 private
```

Use SOLOWOLF_VERIFY_ONLY=1 to verify without installing.
Public mode requires an approved public release.

Offline installation uses the same signed manifest,
signature and package integrity checks.

    bash packaging/install.sh v0.1.0-rc1 offline /path/to/bundle

Offline mode does not download release artifacts.
Required Debian dependencies must already be available
for installation without network access.

The installer validates Debian package name, architecture
and version against the expected release.
Older package versions are refused by default.
Intentional rollback requires an explicit manual procedure.

Stop managed miners explicitly before package changes.
Installation does not configure or start mining.
Package removal retains user configuration.

RC1 manual downgrade and recovery passed on Ubuntu LAB.
Clean installation, interrupted recovery, offline installation,
safe uninstall and redistribution review remain acceptance gates.

## Version and update metadata

`solowolf version` and `solowolf version --json` expose the build-bound package, CLI revision, expected bundled miner version/revision and target. They do not execute the miner or access the network. The package builder generates `update-manifest.unsigned.json` from the exact binary and package digest; add reviewed change notes before signing. It is not a trusted manifest and intentionally has an empty change list. The default `SOLOWOLF_BUILD_MODE=preview` embeds no trusted key. Use `SOLOWOLF_BUILD_MODE=signed` to embed the owner's pinned Ed25519 public key from `packaging/release-public-key.hex`. This mode embeds the trust anchor but does not sign release artifacts. No private signing key belongs in Git or CI.

`solowolf update check` is explicit and read-only. With a trusted key, it fetches `update-manifest.json` and `update-manifest.sig` from the official GitHub Releases endpoint; the signature is hex-encoded Ed25519 over the exact manifest bytes. It refuses invalid signatures, unsupported targets, malformed metadata, older versions and same-version component mismatches; package ordering uses dpkg. It does not install, download a package or alter service state. Without a trusted key, it returns unavailable before the network. A signed manifest can be replayed while still newer than the installed version; freshness/rollback protection beyond installed-version comparison and signing workflow remain pre-publication gates. Installer signature verification is implemented. Trusted initial installer acquisition and public distribution approval remain pending.
