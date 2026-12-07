> ARCHIVED LEGACY GO v4: Historical instructions only; not for the current native Panopt network. Do not use these commands to join the current chain. See [current downloads and instructions](../README.md#current-panopt-downloads).

# Connections, credentials and backups

The software separates peer traffic, read-only explorer access and authenticated management. Do not publish the management port to the internet. A browser sign-in token controls this miner; a wallet seed controls funds. They are different secrets. Neither belongs in a URL, screenshot, support issue or repository.

## Certificates

Setup generates a unique self-signed server certificate for the host IP you select and prints its SHA-256 fingerprint. Compare that fingerprint through a separate trusted channel before making a browser exception. Self-signed certificates are not automatically browser-trusted. Never install this server leaf as a root CA. No shared certificate or private key ships with the project.

You may replace `state/admin-cert.pem` and `state/admin-key.pem` with your own valid matching certificate/key while the node is stopped. It must cover the exact IP or name entered in your browser. The generated certificate expires after one year; plan renewal. For the separation between miner access and wallet passwords, see [wallet protection](WALLETS.md). A new host IP requires a covering certificate. HTTP sent to an HTTPS management port, or HTTPS sent to the plain HTTP explorer port, will fail.

## Peer connectivity

Supply the peer URL through `--peers` during setup. The peer must expose the experimental HTTP peer listener and use the pinned v4 genesis. The public website URL is not a peer endpoint. Outbound connectivity can support a node without router port forwarding; publishing an inbound peer port is optional. Public discovery, adversarial networking and home-router NAT behavior are not certified here.

An offline endpoint can still appear in the configured-peer count. Diagnose a stuck node by checking reachability, network/genesis agreement and tip progression, rather than deleting its data. Syncing a long chain currently uses a simple development HTTP protocol and is not evidence of public scalability.

## Backups and access

Stop the application before copying `state/`. Back up the wallet and credentials privately and test recovery with disposable funds. New encrypted wallets are in the separate `wallets/` directory, which is not mounted into the node container. Keep that backup and its wallet password privately. The `state/` directory contains a management token, a TLS private key and chain data; older installations may also retain a legacy plaintext wallet that must be protected. A wallet-file backup is essential; the chain alone does not recover its private seed.

Unix setup uses restrictive file creation modes and maps Docker to the invoking UID/GID. Windows uses inherited directory ACLs; use a private user directory and restrict its ACLs. Windows ACL enforcement, OS service setup, native installers and unattended upgrades remain release gates.

If you lose the browser sign-in token but still control the node host, recover it from `state/rpc-token`. To revoke remembered browser sessions, stop the node, replace that file with at least 32 random bytes and restart. Never replace the wallet file to reset a browser login.
