> ARCHIVED LEGACY GO v4: Historical instructions only; not for the current native Panopt network. Do not use these commands to join the current chain. See [current downloads and instructions](../README.md#current-panopt-downloads).

# Mining, payouts and node-only operation

Every solo miner runs a validating node. It checks blocks and transactions, stores its chain, connects to peers and builds candidate blocks. Mining adds hash attempts. **Stop mining** leaves validation and relay running; closing the entire application does not.

1. Wait for the node to synchronize with a matching reachable peer. Compare network ID, genesis hash, height and tip hash.
2. Open your installation's private `/admin/miner` panel and unlock it using `state/rpc-token`. Never enter a wallet seed there.
3. Guided setup saves your chosen public payout address automatically. To unlock a newly created encrypted wallet locally, use `python3 scripts/wallet.py address` (Windows: `py -3 scripts/wallet.py address`). Back up its file and wallet password privately first.
4. With mining stopped, paste and check that public `pnpt1…` address in the payout setting and save it. Multiple miners may use the same public address. Configure each miner separately; each installation gets its own node data and access token. You do not need to copy a private seed onto every miner.
5. Select a CPU duty setting, then start mining. Use 5% for light testing. Choose separately whether mining should resume after restart.
6. Check the updating hash rate, block history and payout address in your explorer. Network-wide mined totals are not your individual miner's earnings. Newly issued block rewards appear in block records, rather than the wallet-to-wallet transfer list.

The lab has one hashing worker. Its 5–100% slider controls that worker's busy time, not total machine CPU usage or all CPU cores. Lower settings reduce hash attempts and your chance to win, not the reward for a valid block. Node validation and other applications still consume resources.

The v4 schedule creates approximately 0.09513 PNPT per block across the entire network: 25,000 PNPT per 262,800 blocks. At a two-minute average this is roughly 68.5 PNPT per day for all miners combined. Only two small miners can collect nearly all those rewards when they have little competition. More miners compete for those same blocks; they do not each receive a separate issuance schedule. Actual daily issuance varies with block speed and the experimental difficulty rule. No earnings or payout time is guaranteed.

To operate only as a node, leave mining off. No payout wallet is required for node-only validation. The guided setup skips wallet creation in node-only mode. Wallet secrets and passwords are not needed for validation.

Future fee-distribution decision: 100% of transaction fees to the containing block miner, 0% burned and 0% diverted to developer/founder/treasury/admin wallets; implementation is **Planned / Not Started**. This onboarding release changes no fee or consensus behavior. The Go v4 preview retains its existing 1% block-fee burn.
