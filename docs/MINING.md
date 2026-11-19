# Mining, payouts and node-only operation

Every solo miner runs a validating node. It checks blocks and transactions, stores its chain, connects to peers and builds candidate blocks. Mining adds hash attempts. **Stop mining** leaves validation and relay running; closing the entire application does not.

1. Wait for the node to synchronize with a matching reachable peer. Compare network ID, genesis hash, height and tip hash.
2. Open your installation's private `/admin/miner` panel and unlock it using `state/rpc-token`. Never enter a wallet seed there.
3. Obtain your public payout address with `bin/panoptctl address -wallet state/wallet.json` (Windows: `bin\panoptctl.exe`). Back up that wallet file privately first; its seed is unencrypted and for test funds only.
4. With mining stopped, paste and check that public `pnpt1…` address in the payout setting and save it. Multiple miners may use the same public address. Configure each miner separately; each installation gets its own node data and access token. You do not need to copy a private seed onto every miner.
5. Select a CPU duty setting, then start mining. Use 5% for light testing. Choose separately whether mining should resume after restart.
6. Check the updating hash rate, block history and payout address in your explorer. Network-wide mined totals are not your individual miner's earnings. Newly issued block rewards appear in block records, rather than the wallet-to-wallet transfer list.

The lab has one hashing worker. Its 5–100% slider controls that worker's busy time, not total machine CPU usage or all CPU cores. Lower settings reduce hash attempts and your chance to win, not the reward for a valid block. Node validation and other applications still consume resources.

The v4 schedule creates approximately 0.09513 PNPT per block across the entire network: 25,000 PNPT per 262,800 blocks. At a two-minute average this is roughly 68.5 PNPT per day for all miners combined. Only two small miners can collect nearly all those rewards when they have little competition. More miners compete for those same blocks; they do not each receive a separate issuance schedule. Actual daily issuance varies with block speed and the experimental difficulty rule. No earnings or payout time is guaranteed.

To operate only as a node, leave mining off. No payout wallet is required for node-only validation. The setup helper creates a disposable wallet for convenience; it is not a requirement of the consensus protocol.
