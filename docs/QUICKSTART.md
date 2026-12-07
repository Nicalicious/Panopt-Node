> ARCHIVED LEGACY GO v4: Historical instructions only; not for the current native Panopt network. Do not use these commands to join the current chain. See [current downloads and instructions](../README.md#current-panopt-downloads).

# One-command Docker setup

Install **Docker with Compose, Git and Python 3.10+** first. Start Docker Desktop if using Windows or macOS, with Linux containers enabled. No Go installation is needed for Docker mode. Copy one line below into your terminal; it downloads the pinned public source and starts the guided local setup.

## Linux or macOS

```sh
git clone --depth 1 --branch onboarding-2026.11.18 https://github.com/Nicalicious/Panopt-Node.git && cd Panopt-Node && python3 scripts/setup.py
```

## Windows PowerShell

```powershell
git clone --depth 1 --branch onboarding-2026.11.18 https://github.com/Nicalicious/Panopt-Node.git; if ($LASTEXITCODE -eq 0) { Set-Location Panopt-Node -ErrorAction Stop; py -3 scripts/setup.py }
```

If you already have this folder, do not delete it: it may contain your wallet. Update using the operations guide and rerun `python3 scripts/setup.py` inside that folder (Windows: `py -3 scripts/setup.py`). The installer preserves existing credentials, wallet files and miner settings. It does not silently upgrade a running node.

## What the wizard asks

1. **Browser IP:** accept the suggested address of this computer or supply the address you will use. It becomes the local certificate identity. Host-specific values stay on your machine.
2. **Peer:** provide a reachable matching v4 peer supplied by your operator. Leaving this blank starts a disconnected installation; it does not join the existing network. The public website is not a peer endpoint. Automatic internet bootstrap is not supplied yet.
3. **Node only or mining:** node-only mode requires no payout wallet. A miner always runs a node too.
4. **Wallet:** create a new encrypted development wallet, or paste your existing **public v4 `pnpt1…` payout address**. Existing-wallet users never enter a seed or private key. Replacement Core wallets are a different format/network.
5. **New wallet password:** choose and repeat a unique password of 12 or more characters. Input is hidden. This password is not saved in YAML, `.env`, metadata or the miner container.

Setup builds the Docker image, creates a unique HTTPS certificate and miner access password, saves the public payout address at a 5% mining duty setting, and starts the node. **Mining remains off** until you check sync and choose Start mining in the panel. New wallet files live in `wallets/wallet.pnpt`, outside the node's mounted data.

## Sign in and mine

Setup prints your local **miner-control URL and miner access password**. Verify the self-signed certificate fingerprint before making a browser exception. Open that URL, paste the miner access password, and optionally remember this browser for 30 days. This is not the wallet password. Check that your node has synchronized with its peer, verify the saved public payout address, then start mining. Payout changes remain available in the panel after stopping mining.

Recover the miner URL/password locally at any time:

```sh
python3 scripts/setup.py --show-access
```

Windows: replace `python3` with `py -3`. Keep terminal output private. No shared password is published or preloaded.

## Unlock and back up a newly created wallet

```sh
python3 scripts/wallet.py address
python3 scripts/wallet.py balance
```

These commands ask for the **wallet password** with hidden input. The balance command reads the transparent development explorer after locally verifying the wallet password. The miner panel also displays the confirmed public balance without receiving the private wallet key.

Back up **both `wallets/wallet.pnpt` and your wallet password** privately, separately from the running node. A password alone does not recreate a lost wallet file. Losing the wallet password cannot be fixed by resetting the miner login. Existing-wallet users retain backups in their original wallet application; entering its public address here does not import custody.

This is a Go v4 development preview, not the replacement Core or a production wallet. Current native macOS/ARM64 runtime, Windows ACL enforcement, public internet peer operation, upgrades and independent security review remain open. See [platform evidence](PLATFORMS.md), [wallet protection](WALLETS.md) and [operations](OPERATIONS.md).
