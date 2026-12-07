> ARCHIVED LEGACY GO v4: Historical instructions only; not for the current native Panopt network. Do not use these commands to join the current chain. See [current downloads and instructions](../README.md#current-panopt-downloads).

For the easiest route, use the [guided one-command quickstart](QUICKSTART.md). The explicit flags below are optional for operators.

# Docker: node and optional miner

Install Docker with Compose and Python 3.10+. On Windows/macOS, use Linux containers. Clone or download this repository, then open a terminal in its root.

1. Find the IPv4 address of the machine running Docker. `192.0.2.7` below is a documentation example; replace it with your machine's address. A wildcard bind address is not an address you type into a browser.
2. Obtain a matching v4 peer URL from your network operator. Replace `http://peer.example:28778` below. No live private endpoint is supplied in this repository.
3. Prepare your own installation:

```sh
python3 scripts/setup.py --mode docker --host 192.0.2.7 --peers http://peer.example:28778
docker compose up -d
docker compose ps
```

On Windows, use `py -3` instead of `python3`. The setup builds the source, generates a unique token and server certificate on your device, and asks whether to create a password-protected test wallet, use an existing public payout address, or run node-only. It preserves existing credentials and chain state. Run as your normal user. Do not select an address this machine does not own.

Open `https://192.0.2.7:18777/admin/miner`, replacing the example address. The self-signed certificate requires fingerprint verification and a browser exception; [certificate details](OPERATIONS.md). Use the miner access password printed by setup (also recoverable from `state/rpc-token`) in the panel's sign-in box. Choose its remember-browser option only on a trusted device. This credential controls the node; it is not a wallet seed.

The read-only explorer is `http://192.0.2.7:28779/`. The GUI's status must reach the same genesis and tip as your matching peer before mining. A configured peer count is not proof of sync. Follow [mining](MINING.md) to choose your payout address and start.

Listeners inside Docker bind `0.0.0.0`; host ports bind the installation IP you selected. Protect TCP 18777 (management) and 28779 (read-only explorer) with your local firewall. Allow only trusted devices. Only TCP 28778 is peer traffic. Docker port publication can bypass some host firewall frontends; enforce the Docker-aware firewall rules appropriate to your system. Public internet operation is not validated for this preview.

`docker compose stop` stops everything. `docker compose up -d` restarts using `state/`. Back up encrypted `wallets/` separately; it is not mounted into the node. To update, stop, back up `state/` privately, obtain a reviewed tag, rebuild and restart. Never delete `state/` or run volume-removal commands as an upgrade procedure. This preview has no unattended updater.
