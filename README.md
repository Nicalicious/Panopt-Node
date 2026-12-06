# Panopt Node & Miner

**Security and Transparency.** Public development source and setup guides for the Panopt v4 validating node and CPU solo miner. [Forgejo is the primary repository](https://git.panoptsecurity.com/Panopt/Panopt-Node); [GitHub is a file mirror](https://github.com/Nicalicious/Panopt-Node). This repository contains a clean runtime snapshot, not private engineering history or the separate C++ Core experiment.

**Development preview only:** transparent transactions, experimental SHA-256 proof of work, disposable coins and a development wallet format. This is not the future private protocol, a production release or a signed installer. No valuable funds belong here.

## Separate native desktop preview

The native Core desktop interface is a separate application from this repository's
legacy Go v4 runtime. This version 0.2.35 capture (2026-12-06) uses illustrative
sample data and an example address. It does not demonstrate Go wallet or network
compatibility, a live wallet, or platform or production acceptance.

![Separate native desktop wallet with illustrative sample data](docs/screenshots/app-wallet-0.2.35.png)

## Start here

**[Copy the Linux/macOS or Windows one-liner and follow the guided setup](docs/QUICKSTART.md).** It asks whether you need a wallet or already have a public payout address, generates a unique miner access password and leaves mining off until you enable it. New wallets are password-protected and kept outside the miner container.

Every solo miner runs a validating node. A node can validate and relay without mining. One application provides the node, optional miner, read-only explorer and separate authenticated miner controls.

1. [One-command guided setup](docs/QUICKSTART.md) — Docker, new/existing wallet, passwords and mining.
2. [Docker details](docs/DOCKER.md) — build and run the development runtime.
3. [Windows, macOS and Linux](docs/NATIVE.md) — build from source and start natively.
4. [Mining and node-only operation](docs/MINING.md) — payouts, CPU settings and rewards.
5. [Connections, certificates and recovery](docs/OPERATIONS.md).
6. [Platform evidence and limitations](docs/PLATFORMS.md).

Python 3.10+ runs the guided setup helper. Choose Docker with Compose, or Go 1.24+ for a native build. Native binaries and signed installers are not supplied in this preview. Docker Desktop runs Linux containers on Windows and macOS; this does not establish native compatibility there.

## Join the correct network

The included public manifest pins development network `panopt-testnet-v4` and genesis hash `1fd55f75486c057e5fb21c1258c6a9c577814d20ebe7ec277820a192615d52ad`. It contains a public allocation address, never a private key. Supply a reachable peer supplied by the network operator. No private operator endpoint is bundled. Public automatic discovery and an internet bootstrap service are not available in this preview. Without a reachable matching peer you have not joined or synchronized with the existing network.

## Source and builds

`runtime/` is based on the operator-neutral Go snapshot from engineering commit `2c420a0`, with distribution onboarding, encrypted wallet-file support and miner UI improvements maintained here. Its consensus rules are unchanged. `runtime/MANIFEST.sha256` is regenerated for this public snapshot. Runtime license: [MIT](LICENSE). Public setup scripts and documentation use that same license.

```sh
cd runtime
go test ./...
go build -trimpath -buildvcs=false -o ../bin/panoptlab ./cmd/panoptlab
go build -trimpath -buildvcs=false -o ../bin/panoptctl ./cmd/panoptctl
```

Private infrastructure, credentials, wallet seeds and internal deployment files must never be committed. Generated installation state stays in ignored `state/` and encrypted wallet backups in ignored `wallets/`. Do not attach either directory to an issue.

See [release status](RELEASES.md) before using any tag. A checksum detects accidental changes; it is not a security audit or signing certificate.
