# 🐺 SoloWolf

**Hunt alone. Fear none.**

SoloWolf is a local Go terminal for operating Bitcoin solo CPU miners on Linux.
It packages a pinned cpuminer-opt engine and adds host inspection, explicit
configuration, CPU resource limits, managed user services and evidence-based
status. It does not increase the probability of finding a block at a given
hashrate, control private keys, or promise mining income.

## Status

**[v0.1.0-rc4](https://github.com/hamedtanha/solowolf/releases/tag/v0.1.0-rc4) is the first signed public preview candidate.** It is an experimental
pre-release, not a stable version. The first tested target is Ubuntu 24.04
amd64 with systemd. The installer needs Bash, curl, OpenSSL and Python 3;
no compiler is needed on the target. The miner selects a conservative SSE2
or AVX2/AES build. Other platforms and physical SSE2-only hosts are not yet
qualified.

## Install and operate

On Ubuntu 24.04 amd64, obtain the versioned installer from the official release.
Review the script before running it. The SHA256 below pins the published
installer bytes; obtain this documentation through a trusted channel. The
installer verifies the pinned Ed25519 publisher signature and the package
digest before asking for administrator approval.

```sh
curl --fail --location --proto '=https' --proto-redir '=https' \
    --output solowolf-install.sh \
    https://github.com/hamedtanha/solowolf/releases/download/v0.1.0-rc4/install.sh &&
printf '%s  solowolf-install.sh\n' \
    '3b1bc2136a80ea3f71cdf9bbb804dd543d06046485e9eed9b3b8a8b9f33a520f' | sha256sum --check -
```

After reviewing the verified file, install as a regular user:

```sh
bash solowolf-install.sh v0.1.0-rc4 public
```

For offline bundles, verification without installation, build instructions
and dependency handling, see the [packaging guide](packaging/README.md).
Installation does not start mining.

Run the following as a regular logged-in user (not as root):

```sh
solowolf inspect
solowolf setup
solowolf plan
solowolf provision
solowolf start
solowolf
```

Setup saves configuration only. Provision asks for confirmation and creates a
stopped user service. Start requires separate confirmation. The default
dashboard is read-only; quit with Q without stopping the miner. Use
`solowolf stop` to stop it, `solowolf configure` to edit settings while stopped,
and `solowolf autostart status` to inspect login startup policy. Run
`solowolf benchmark` for a bounded offline benchmark. Use `solowolf version`
and `solowolf update check` for build metadata and signed public stable release
checks; the latter does not install updates or discover prereleases. RC4 is
not offered through the stable-release update check.

## Known limits

- Bitcoin receiving addresses only (no seed phrases, private keys or custody).
- Pool connections are direct TCP, without TLS in this preview.
- Route, profile match and share acceptance may be unknown when evidence is missing.
- A receiving address is visible in the service unit and process arguments.
- Package changes require the miner to be stopped explicitly. User settings survive removal.
- CPU mining is experimental and may consume more resources than any reward justifies.
- No Telegram integration, multi-host management or advanced routing in this release.
- Interrupted cross-version upgrade recovery and the full original P0 matrix
  remain unqualified; see [acceptance evidence](https://github.com/hamedtanha/solowolf/issues/23).

## Development

- [Roadmap](ROADMAP.md)
- [Product requirements](docs/PRD.md)
- [Architecture](docs/architecture.md)
- [Contributing](CONTRIBUTING.md)
- [Security](SECURITY.md)

## License

SoloWolf: [GPL-2.0-only](LICENSE). The bundled miner and other third-party code
retain their original licenses; see [third-party notices](THIRD_PARTY_NOTICES.md).
