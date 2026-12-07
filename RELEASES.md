> ARCHIVED LEGACY GO v4: Historical release records only; not releases of the current native Panopt application or network. See [current downloads and instructions](README.md#current-panopt-downloads).

# Development distribution status

## onboarding-2026.11.18

Guided Docker setup with copyable Linux/macOS and Windows commands. Choose a new encrypted development wallet, an existing public payout address, or node-only operation. New wallets use a user-selected password and stay outside the node container. The generated miner access password is separate and recoverable locally. Payout/5% CPU settings are saved with mining off; the GUI can change the payout address and show its confirmed public balance.

The complete Go suite, ten command/target cross-builds, privacy/manifest checks and a bounded three-path Docker matrix passed. The matrix checked correct/wrong wallet passwords, wallet mount isolation, access recovery, mining controls, GUI payout changes and rerun/restart preservation. This does not certify native macOS/ARM64 execution, production wallet custody, public peer discovery or an internet-facing peer service. Go 1.24+ is required for native builds; Docker includes its toolchain. Git and Python remain prerequisites for the source-based one-liners. No native EXE installer or prebuilt registry image is supplied.

No consensus, issuance, fee-distribution or existing network behavior changed. A future 100%-miner/zero-burn fee policy remains Planned / Not Started. The v4 preview's legacy fee handling is unchanged. The replacement Core is a separate network and package.

## preview-2026.11.18

Public source preview of the Go v4 runtime, Docker Compose recipe, one setup helper and native platform build guides. No production coin launch, native installer, signed executable or container-registry download is announced by this tag. Build the included source locally.

The replacement C++ Core protocol has separate development and acceptance gates. It is not included in this runtime or validated by the Go tests here. Existing engineering repositories remain private.

Validation results are recorded in [platform evidence](docs/PLATFORMS.md). Public discovery, hostile-peer resilience, production wallets, installer/upgrade workflows, signing/notarization and independent security review remain open. Testnet balances are disposable.
