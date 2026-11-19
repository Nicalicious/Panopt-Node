# Platform evidence

This repository distributes a development source preview. Platform names below identify build targets, not approved production support.

| Target | Prior engineering evidence | This public package |
| --- | --- | --- |
| Linux x86-64 | Go lab native mining/transfer/restart trials passed on Debian | Broad validation results recorded below |
| Windows x86-64 | Earlier Go lab native mining/transfer/restart trial passed | Current source cross-build only; current native package not certified |
| Linux ARM64 | Earlier source cross-build passed | Current source cross-build only; native execution unverified |
| macOS Intel | Earlier source cross-build passed | Current source cross-build only; native execution/signing unverified |
| macOS Apple Silicon | Earlier source cross-build passed | Current source cross-build only; native execution/signing unverified |
| Docker | Go lab used in Debian Linux containers | This Compose/setup path needs its own smoke evidence |

**Final batch, 2026-11-18:** The source-manifest, privacy, size and documentation-link checks passed, followed by the complete Go test suite in a network-disabled Linux container. Both commands cross-compiled for all five OS/architecture targets (ten executables). The Docker image built, and the setup helper generated unique credentials and a disposable wallet. A bounded smoke test of this Compose recipe passed startup at the pinned genesis, trusted-certificate HTTPS, denial of unauthenticated management, public explorer/admin isolation, a 5% hashing worker, stop-to-node-only behavior, and payout/CPU settings persistence after restart. Host test ports were overridden to avoid existing services. No production node or wallet was touched. This run supplied no peers and does not establish public-network sync, native installer behavior, transfers, macOS runtime support or cross-host networking for this package. Do not interpret a guide or a successful compilation as native runtime testing. Signed/notarized installers, upgrades, public bootstrap, full Core portability and independent review remain open.
