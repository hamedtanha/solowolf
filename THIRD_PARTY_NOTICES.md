# Licenses and corresponding source

SoloWolf's own code is licensed under GNU GPL version 2 only
(SPDX: GPL-2.0-only); see LICENSE. This does not relicense third-party work.

## Bundled miner

- cpuminer-opt 26.1, commit b34565bfaca5da9ed894a326e3ba0dfe459550a4:
  https://github.com/JayDDee/cpuminer-opt
- Upstream LICENSE states GPL version 2. Individual source files retain their
  original copyright and license notices, including any later-version options.
- The package contains two unmodified builds of the engine, invoked as a
  separate executable rather than linked into the Go CLI.
- Distribute the complete pinned cpuminer-opt source archive, COPYING, LICENSE,
  build script and build metadata alongside the binaries. The SoloWolf source
  archive also includes the packaging and installation scripts.

## Go CLI

- github.com/btcsuite/btcd/btcutil v1.1.5 (bech32 package), ISC:
  https://github.com/btcsuite/btcd/tree/btcutil/v1.1.5/btcutil
  See licenses/btcutil-LICENSE.
- Go standard library and runtime: BSD-style license and separate patent grant.
  See licenses/go-LICENSE and licenses/go-PATENTS; the pinned release compiler
  is go1.27.5, https://github.com/golang/go/tree/go1.27.5.
- The release source archive includes the resolved Go module source under vendor/ alongside the exact committed SoloWolf code. The Go module checksum file records dependency integrity. The builder retains
  Go build metadata including the actual linked modules and toolchain.

System libraries used by the miner are installed through Ubuntu's package
manager, not bundled as copies in the SoloWolf package. Their individual
licenses remain applicable. Review the actual dynamically linked libraries,
upstream source notices and applicable redistribution conditions before
publishing; these notices are not an independent legal clearance.
