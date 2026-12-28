# Security

## Supported versions

SoloWolf is currently a private preview for Ubuntu 24.04 amd64. Only the newest
release candidate is being evaluated. Public support is not promised before
release acceptance.

## Reporting vulnerabilities

Use the repository owner's private contact channel or GitHub private
vulnerability reporting if enabled. Do not post credentials, payout addresses,
private configuration, raw journal records or exploit details in public issues.
Include the affected version, reproducible steps with synthetic data, expected
and observed impact, and relevant sanitized evidence. There is no bug bounty
or guaranteed response time.

## Trust boundaries

- The CLI and miner run as the regular user; installation needs administrator approval.
- Obtain the initial installer from a trusted source. The installer embeds the
  release owner's Ed25519 public key and verifies the manifest and package.
- Keep the private signing key offline and outside Git and CI.
- Update checks are read-only and use signed public stable-release metadata.
  Signatures authenticate content but cannot guarantee the newest release exists
  or is accessible. An older valid manifest newer than the installed version
  can still be replayed.
- Never supply a Bitcoin private key or recovery phrase. Pool connections are
  direct TCP in this preview.
