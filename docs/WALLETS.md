> ARCHIVED LEGACY GO v4: Historical instructions only; not for the current native Panopt network. Do not use these commands to join the current chain. See [current downloads and instructions](../README.md#current-panopt-downloads).

# Wallet and miner access are separate

| Item | Purpose | Location and handling |
| --- | --- | --- |
| Miner access password | Authenticates the private web control panel | Generated separately per installation; protected `state/rpc-token`; recover locally with setup's `--show-access` |
| Wallet password | Decrypts a new local wallet file | Chosen with hidden input; not stored by the installer or sent to the node |
| Encrypted wallet | Holds the disposable wallet's private seed | `wallets/wallet.pnpt`; back up with its password; excluded from Git and not mounted into the node container |
| Public payout address | Receives blocks found by this miner | Saved in miner settings; safe to reuse across multiple miners; editable in the authenticated GUI |

The wizard asks whether to create a wallet or use an existing public address. Existing-wallet mode never asks for a private key and creates no local wallet file. Node-only mode needs neither. It does not import or unlock an external wallet; manage that wallet in its own application.

New guided wallets use the Go standard library's AES-256-GCM authenticated encryption, a fresh 16-byte salt and 12-byte nonce, and PBKDF2-HMAC-SHA256 with 600,000 iterations and a 32-byte key. The public address is authenticated as associated data. Format/KDF parameters are checked before derivation; malformed, oversized, modified and wrong-password files fail. This uses [Go's PBKDF2 API](https://pkg.go.dev/crypto/pbkdf2) and a work factor informed by the [OWASP password guidance](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html). It is not an independent security audit or a production-custody claim. The public runtime now requires Go 1.24+ for native builds; Docker supplies its pinned toolchain.

The CLI reads the password using `-wallet-password-stdin`, rather than command arguments. The Python helper prompts with hidden input and pipes it directly to the short-lived local wallet command. The node receives only a public payout address. There is no cloud account, central wallet password or recovery backdoor.

Legacy plaintext JSON wallet reading remains for compatibility. Calling the historical CLI `wallet-new` without password input still creates a plaintext test wallet; the guided installer always uses encryption for a new wallet. Existing legacy files are not silently rewritten, deleted or assumed to be encrypted. Restrict their permissions and preserve backups. This file format is for the Go v4 preview, not Core or future mainnet wallets.

Keep backups and passwords offline and never attach them to support issues. Remembered browser sessions affect miner access only. Changing the payout address does not move existing coins, change a wallet password, or restore a lost seed.
