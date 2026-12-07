> ARCHIVED LEGACY GO v4: Historical instructions only; not for the current native Panopt network. Do not use these commands to join the current chain. See [current downloads and instructions](../README.md#current-panopt-downloads).

# Platform evidence

This repository distributes a development source preview. Platform names below identify build targets, not approved production support.

| Target | Prior engineering evidence | This public package |
| --- | --- | --- |
| Linux x86-64 | Go lab native mining/transfer/restart trials passed on Debian | Broad validation results recorded below |
| Windows x86-64 | Earlier Go lab native mining/transfer/restart trial passed | Current source cross-build only; current native package not certified |
| Linux ARM64 | Earlier source cross-build passed | Current source cross-build only; native execution unverified |
| macOS Intel | Earlier source cross-build passed | Current source cross-build only; native execution/signing unverified |
| macOS Apple Silicon | Earlier source cross-build passed | Current source cross-build only; native execution/signing unverified |
| Docker | Go lab used in Debian Linux containers | Bounded setup/mining/restart and guided-wallet matrix passed on Debian; see below |

**Final batch, 2026-11-18:** The source-manifest, privacy, size and documentation-link checks passed, followed by the complete Go test suite in a network-disabled Linux container. Both commands cross-compiled for all five OS/architecture targets (ten executables). The Docker image built, and the setup helper generated unique credentials and a disposable wallet. A bounded smoke test of this Compose recipe passed startup at the pinned genesis, trusted-certificate HTTPS, denial of unauthenticated management, public explorer/admin isolation, a 5% hashing worker, stop-to-node-only behavior, and payout/CPU settings persistence after restart. Host test ports were overridden to avoid existing services. No production node or wallet was touched. This run supplied no peers and does not establish public-network sync, native installer behavior, transfers, macOS runtime support or cross-host networking for this package. Do not interpret a guide or a successful compilation as native runtime testing. Signed/notarized installers, upgrades, public bootstrap, full Core portability and independent review remain open.


## Guided onboarding batch - 2026-11-18

The onboarding revision passed the complete Go suite, including encrypted wallet round trips, unique salt/nonce output, wrong-password/tampered-file rejection, parameter/size bounds, legacy reading and refusal to overwrite an existing wallet. Both tools compiled for Linux x86-64/ARM64, Windows x86-64 and macOS Intel/Apple Silicon. These remain cross-build results, not current native execution certification.

A fresh Docker matrix passed new encrypted-wallet setup, existing-public-address setup without importing keys, and node-only setup without a wallet. It also checked HTTPS/authenticated miner control, no wallet-directory mount into the node, 5% initial duty with mining off, start/stop, payout changes, local access-password recovery and unchanged wallet/credential files after rerun and restart. Local test port overrides avoided live services. No peers were supplied in this package test, so it does not prove internet sync. Old plaintext wallets are not silently migrated. Independent security review, Windows ACL enforcement and production custody remain open.
