#!/usr/bin/env python3
"""Prepare a private development installation; generate credentials on this machine."""
import argparse
import ipaddress
import os
from pathlib import Path
import secrets
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--mode', choices=('docker', 'native'), required=True)
    parser.add_argument('--host', required=True, help='IP of this machine used in your browser')
    parser.add_argument('--peers', default='', help='Comma-separated operator-supplied peer URLs')
    args = parser.parse_args()
    address = ipaddress.ip_address(args.host)
    if address.is_unspecified or address.is_multicast or address.version != 4:
        parser.error('--host must be one specific IPv4 address, not a wildcard')
    if any(c in args.peers for c in '\r\n\x00"\'$'):
        parser.error('peer URLs contain unsupported characters')
    if not args.peers:
        print('No peers supplied: this node will not join the existing network.')
    os.umask(0o077)
    state = ROOT / 'state'
    state.mkdir(mode=0o700, exist_ok=True)
    (state / 'node').mkdir(mode=0o700, exist_ok=True)
    token = state / 'rpc-token'
    if not token.exists():
        with token.open('x', encoding='ascii') as file:
            file.write(secrets.token_hex(32) + '\n')
    if len(token.read_text(encoding='ascii').strip()) < 32:
        raise ValueError('Existing RPC token is too short; restore a valid installation credential')
    uid = str(os.getuid()) if hasattr(os, 'getuid') else '65532'
    gid = str(os.getgid()) if hasattr(os, 'getgid') else '65532'

    def run(tool, options):
        if args.mode == 'docker':
            command = ['docker', 'run', '--rm', '--network', 'none', '--user', uid + ':' + gid,
                       '-v', str(state) + ':/data', '--entrypoint', '/usr/local/bin/' + tool,
                       'panopt-node:development']
        else:
            suffix = '.exe' if sys.platform == 'win32' else ''
            command = [str(ROOT / 'bin' / (tool + suffix))]
        subprocess.run(command + options, cwd=ROOT, check=True)

    (ROOT / '.env').write_text('PANOPT_BIND_IP=' + str(address) + '\nPANOPT_PEERS=' + args.peers +
        '\nPANOPT_UID=' + uid + '\nPANOPT_GID=' + gid + '\n', encoding='ascii')
    if args.mode == 'docker':
        subprocess.run(['docker', 'compose', 'build'], cwd=ROOT, check=True)
    base = '/data' if args.mode == 'docker' else str(state)
    cert, key = state / 'admin-cert.pem', state / 'admin-key.pem'
    if cert.exists() != key.exists():
        raise ValueError('Certificate/key pair incomplete; restore it before proceeding')
    if not cert.exists():
        run('panoptlab', ['-init-rpc-tls-for', str(address), '-rpc-tls-cert', base + '/admin-cert.pem',
                         '-rpc-tls-key', base + '/admin-key.pem'])
    wallet = state / 'wallet.json'
    if not wallet.exists():
        run('panoptctl', ['wallet-new', '-out', base + '/wallet.json'])
    print('Setup complete. Mining is off until you enable it in the panel.')
    print('Miner control: https://' + str(address) + ':18777/admin/miner')
    print('Read-only explorer: http://' + str(address) + ':28779/')
    print('Private access credential: state/rpc-token (do not share or commit it).')
    print('Wallet backup: state/wallet.json (contains an unencrypted test seed).')
    if args.mode == 'docker':
        print('Start: docker compose up -d; stop application: docker compose stop')
    else:
        command = [str(ROOT / 'bin' / ('panoptlab.exe' if sys.platform == 'win32' else 'panoptlab')),
            '-network', 'testnet', '-genesis', str(ROOT / 'genesis.json'), '-data', str(state / 'node'),
            '-rpc-token-file', str(token), '-rpc-listen', '0.0.0.0:18777',
            '-rpc-tls-cert', str(cert), '-rpc-tls-key', str(key), '-p2p-listen', '0.0.0.0:28778',
            '-web-listen', '0.0.0.0:28779', '-peers', args.peers]
        print('Starting native node; Ctrl+C stops the node and miner.')
        subprocess.run(command, cwd=ROOT, check=True)


if __name__ == '__main__':
    main()
