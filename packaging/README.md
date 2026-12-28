# Packaging and signed installation

Target Ubuntu 24.04 amd64. The signed RC4 preview is the approved release candidate. Build from a clean, committed checkout on Linux; use a distinct local version and do not replace published release assets. The build host needs Go 1.27.5 and the following packages:

```sh
sudo apt-get install build-essential automake libssl-dev libcurl4-openssl-dev libjansson-dev libgmp-dev zlib1g-dev git file dpkg-dev binutils
SOLOWOLF_BUILD_MODE=preview bash packaging/build-deb.sh 0.1.0~dev5
(cd dist && sha256sum -c SHA256SUMS)
```

The builder uses the actual Go CLI from the checkout (checks its VCS build metadata) and builds unmodified cpuminer-opt v26.1 at `b34565bfaca5da9ed894a326e3ba0dfe459550a4`. Two independent builds use the same corresponding source archive: x86-64/generic SSE2 and explicit `-mavx2 -maes` (never `-march=native`). The stable `/usr/lib/solowolf/cpuminer` launcher uses all visible CPU flag records in `/proc/cpuinfo`; missing, mixed or incomplete evidence selects the SSE2 baseline. It replaces itself with the engine via `exec`, without extra user configuration or a background process. The optimized engine requires the AVX/AVX2, AES and prerequisite flags in `cpu-avx2.awk`; no optimized binary is executed automatically on an unverified CPU. Both miner variants use the explicit linker flag `-Wl,-z,noexecstack`: the pinned upstream assembly omits the GNU stack note. The builder refuses either miner unless its ELF `GNU_STACK` segment is present exactly once with read/write and no execute permission; CI checks the installed binaries again. The linker flag is recorded in the miner build metadata. Runtime dependencies are derived from both miners by dpkg-shlibdeps. CPU features are assumed stable while a miner runs; restart after CPU/VM capability changes. The SSE2 build was benchmarked in CI and AVX2 was exercised on QA; physical SSE2-only hardware remains unqualified.

The output includes the Debian package, complete pinned upstream source archive, upstream license files, miner build script and build metadata, with a SHA256 manifest. The package installs `/usr/bin/solowolf`, the `/usr/lib/solowolf/cpuminer` launcher, both engine variants and its CPU selector, and upstream notices/build information under `/usr/share/doc/solowolf`. It does not configure or start a service. The lab executable fallback has been removed. The upstream LICENSE refers to GPLv2, with individual file notices retained in the source archive; before distribution, review all third-party licensing and provide corresponding source and relevant build/install scripts alongside the binary. The release also includes the exact SoloWolf source archive (including resolved Go dependency source) and installer. SoloWolf is GPL-2.0-only; see the root LICENSE and THIRD_PARTY_NOTICES.md. This is not a completed redistribution clearance.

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
bash packaging/install.sh v0.1.0-rc4 public
```

Use SOLOWOLF_VERIFY_ONLY=1 to verify without installing.
RC4 is the approved public preview, not a stable release. Public downloads require the repository to be accessible. The root README pins the exact RC4 installer checksum.

Offline installation uses the same signed manifest,
signature and package integrity checks.

    bash packaging/install.sh v0.1.0-rc4 offline /path/to/bundle

Offline mode does not download release artifacts. For this APT invocation only, repository sources, package lists and binary caches are excluded; the verified local DEB and already-installed dependencies are used. Missing dependencies cause installation to fail before unpacking. Host APT repository configuration is unchanged. Install required dependencies separately before going offline.

The installer validates Debian package name, architecture
and version against the expected release.
Older package versions are refused by default. After installation, the package status and installed CLI component metadata must match the signed manifest. A same-version package with different component metadata is not accepted as a successful installation.
Intentional rollback requires an explicit manual procedure.

Stop managed miners explicitly before package changes.
Installation does not configure or start mining.
Package removal retains user configuration.

RC2 acceptance on LAB and QA demonstrated clean installation, signed offline artifact verification and installation, CPU quota, upgrade, downgrade refusal, removal/restore and same-version unpack/configure recovery. RC4 passed the package CI, owner signature verification, isolated RC2-to-RC4 upgrade with networking disabled, retained configuration and live AVX2 runtime verification with a non-executable stack. Interrupted cross-version upgrade and the full original P0 matrix remain unqualified. Public download from an unauthenticated client is a post-publication smoke test. See issue #23.

## Version and update metadata

`solowolf version` and `solowolf version --json` expose the build-bound package, CLI revision, expected bundled miner version/revision and target. They do not execute the miner or access the network. The package builder generates `update-manifest.unsigned.json` from the exact binary and package digest; add reviewed change notes before signing. It is not a trusted manifest and intentionally has an empty change list. The default `SOLOWOLF_BUILD_MODE=preview` embeds no trusted key. Use `SOLOWOLF_BUILD_MODE=signed` to embed the owner's pinned Ed25519 public key from `packaging/release-public-key.hex`. This mode embeds the trust anchor but does not sign release artifacts. No private signing key belongs in Git or CI.

`solowolf update check` is explicit and read-only. With a trusted key, it checks public stable releases only (private releases and prereleases are not discoverable through the latest endpoint). It fetches `update-manifest.json` and `update-manifest.sig` from the official GitHub Releases endpoint; the signature is hex-encoded Ed25519 over the exact manifest bytes. It refuses invalid signatures, unsupported targets, malformed metadata, older versions and same-version component mismatches; package ordering uses dpkg. It does not install, download a package or alter service state. Without a trusted key, it returns unavailable before the network. A signed manifest can be replayed while still newer than the installed version; freshness/rollback protection beyond installed-version comparison remains a known limitation. Installer signature verification is implemented. The release includes install.sh; obtain it from a trusted checkout or independently authenticate it before running. A checksum served by an untrusted installer source is not an independent trust anchor. The owner approved RC4 as a preview; this is not general approval of future builds or a stable release. CI does not upload private candidate artifacts once the repository is public; build future release candidates locally or in a separately authorized private build environment.
