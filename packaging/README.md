# GitHub Releases · CLI preview

Target Ubuntu 24.04 amd64. Build from the repository root on Linux with Go, file and dpkg-dev installed.

```sh
bash packaging/build-deb.sh 0.1.0~dev1
(cd dist && sha256sum -c SHA256SUMS)
```

The build produces solowolf-linux-amd64.deb and SHA256SUMS in dist. Publish only after review. Keep the release private during lab testing. Use a distinct tag for each build.

From a trusted checkout, set TAG to the published tag and SHA256 to the digest from the trusted build output. A checksum downloaded alongside the package cannot establish publisher identity.

```sh
bash packaging/install.sh "$TAG" "$SHA256" private
```

Private mode uses the operator's authenticated GitHub CLI before sudo. Public mode omits the final argument and uses HTTPS. SOLOWOLF_VERIFY_ONLY=1 checks the download without installing it. A public bootstrap with verified publisher identity remains pending.

The package installs /usr/bin/solowolf. A conflicting manual binary stops installation. Inspect it before moving it. Run solowolf inspect to check the host. Remove the CLI with sudo apt-get remove solowolf. No miner, service, wallet or ownership record is provisioned.
