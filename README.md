# Panopt Node — ARCHIVED legacy Go v4

**This repository is archived historical source. It is not the current native
Panopt chain or application.** Its Go v4 runtime, setup commands, wallets and
network profile are retained for reference and reproducibility. Do not use its
one-line installers or other commands to join the current native network.

## Current Panopt downloads

Use the [current application downloads](https://coin.panoptsecurity.com/downloads)
and [current setup and usage guide](https://coin.panoptsecurity.com/how-to).
The native application uses C++ Core, RandomX and its own chain and wallet format.
Legacy Go v4 balances and wallets are not compatible with that native chain.

The active project repositories are Panopt-Core (native implementation),
Panopt-Coin (website and project documentation) and Panopt-Desktop (application
delivery). This public archive does not expose their private engineering history.

## Historical source and guides

The preserved `runtime/` is the Go `panopt-testnet-v4` development prototype:
transparent transactions, experimental SHA-256 proof of work and disposable
test balances. Historical test results apply only to that prototype and their
recorded scope, not the current native application or production acceptance.

- [Historical release records](RELEASES.md).
- [Legacy Docker setup commands](docs/QUICKSTART.md) and [Docker details](docs/DOCKER.md).
- [Legacy native Go builds](docs/NATIVE.md) and [platform evidence](docs/PLATFORMS.md).
- [Legacy mining and node operation](docs/MINING.md).
- [Legacy credentials, connections and recovery](docs/OPERATIONS.md).
- [Legacy wallet and miner access](docs/WALLETS.md).

These guides remain readable as historical instructions. They are not a
recommended installation path for current users. No native Core compatibility,
current network availability or continuing support is implied by the archive.

## Preservation and license

Source, tags, release history and historical guides remain intact. Forgejo is the
primary archive and GitHub is its public mirror. Archiving does not migrate any
wallet or change historical protocol rules. Existing private wallet files,
credentials and installation state must remain outside this repository.

The runtime is based on the operator-neutral Go snapshot from engineering commit
`2c420a0`; its historical distribution work and `runtime/MANIFEST.sha256` are
preserved. Source and guides retain the [MIT license](LICENSE). A checksum is not
a security audit or signing certificate.
