> ARCHIVED LEGACY GO v4: Historical instructions only; not for the current native Panopt network. Do not use these commands to join the current chain. See [current downloads and instructions](../README.md#current-panopt-downloads).

# Windows, Linux and macOS source builds

Install Git, Python 3.10+ and Go 1.24+ using your platform's official installers or package manager. This repository supplies source, not signed native binaries. See [tested platform status](PLATFORMS.md); a successful cross-build does not establish native operation.

From the repository root, build both tools:

## Windows PowerShell

```powershell
New-Item -ItemType Directory -Force bin | Out-Null
Push-Location runtime
go build -trimpath -buildvcs=false -o ../bin/panoptlab.exe ./cmd/panoptlab
go build -trimpath -buildvcs=false -o ../bin/panoptctl.exe ./cmd/panoptctl
Pop-Location
py -3 scripts/setup.py --mode native --host 192.0.2.7 --peers http://peer.example:28778
```

## Linux or macOS terminal

```sh
mkdir -p bin
cd runtime
go build -trimpath -buildvcs=false -o ../bin/panoptlab ./cmd/panoptlab
go build -trimpath -buildvcs=false -o ../bin/panoptctl ./cmd/panoptctl
cd ..
python3 scripts/setup.py --mode native --host 192.0.2.7 --peers http://peer.example:28778
```

Replace both example addresses with your own host IP and an operator-provided peer. The helper creates this installation's credentials and wallet, then runs the node in the foreground. Reuse the same command to restart; it preserves existing files. Keep the terminal open. Ctrl+C stops validation and mining together. A native service installer is not included.

Open the private HTTPS miner panel and sign in as described in [Docker setup](DOCKER.md). Approve firewall access only on the intended trusted network; management TCP 18777 must not be publicly reachable. Listeners bind `0.0.0.0`, so firewall rules matter. No OS firewall setting is changed automatically.

Use `127.0.0.1` as `--host` when the browser and node are on the same machine and you do not need LAN browser access; the server still binds all interfaces and must be restricted by your firewall. If your chosen IP changes, stop the node and configure a new certificate covering the new IP. The helper refuses to replace an existing certificate or wallet automatically.

For a broad build check, run `python3 scripts/validate.py` from the root. The optional `--cross-build` compiles both tools for Windows x86-64, Linux x86-64/ARM64, and macOS Intel/Apple Silicon using Go. Output goes to ignored `dist/`, without implying runtime certification.
