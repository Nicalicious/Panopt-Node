# Panopt Coin development source snapshot

The public Panopt-Node onboarding preview adds a guided setup and password-protected local wallets; it does not claim production custody. Legacy plaintext wallet compatibility remains explicit. Native builds require Go 1.24+; Docker supplies its toolchain.

This archive contains the experimental Go v4 lab source, its license, Docker build recipe, restricted Docker context rules and development boundary notice. It is **not** a mainnet release, an installer, a recommended miner download, or a wallet distribution. The running lab and the separate experimental Core fork do not share a production protocol.

The archive contains no operator deployment configuration. A builder must supply their own data directory, peers, payout address and management credentials. The management listener defaults to loopback HTTP; access from another machine requires an operator-provided TLS certificate and private key. Do not expose management to the public internet.

The source-package check rejects embedded email addresses, real-domain hostnames and private network addresses. TLS tests use reserved `.test` example names so their certificate identity checks can ship without adding an operator or real-domain identifier to the archive.

From the archive root, `go test ./...` runs the Go tests, and `docker build -f Dockerfile.lab .` builds the development image. The included `MANIFEST.sha256` lists the exact source payload. It does not prove binary reproducibility, supply-chain provenance or release safety. See `docs/DISTRIBUTION_BOUNDARY.md` for the outstanding release gates.
