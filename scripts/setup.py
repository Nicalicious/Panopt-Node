#!/usr/bin/env python3
"""Guided local Docker/native node setup. Wallet secrets never go in YAML."""
import argparse
import ipaddress
import json
import os
from pathlib import Path
import subprocess
import sys
from urllib.parse import urlsplit

from setup_helpers import (address_hint, choose, load_json, prepare_state, run_tool,
                           show_access, valid_address, wallet_password, write_private)

ROOT = Path(__file__).resolve().parents[1]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--mode', choices=('docker', 'native'), default='docker')
    parser.add_argument('--host', help='This machine IPv4 address used in your browser')
    parser.add_argument('--peers', help='Operator-supplied matching peer URLs, comma separated')
    parser.add_argument('--wallet-mode', choices=('new', 'existing', 'none'))
    parser.add_argument('--payout-address', help='Public payout address only; never a private key')
    parser.add_argument('--wallet-password-stdin', action='store_true', help='Automation: read wallet password from stdin')
    parser.add_argument('--non-interactive', action='store_true')
    parser.add_argument('--no-start', action='store_true', help='Prepare files without starting the node')
    parser.add_argument('--show-access', action='store_true', help='Show this installation miner URL/password locally')
    args = parser.parse_args()
    os.umask(0o077)
    metadata = load_json(ROOT / 'state/install.json', {})
    previous_env = {}
    if (ROOT / '.env').exists():
        previous_env = dict(line.split('=', 1) for line in (ROOT / '.env').read_text(encoding='utf-8').splitlines()
                            if '=' in line and not line.lstrip().startswith('#'))
    if args.show_access:
        if not metadata:
            parser.error('No guided installation found in this directory')
        show_access(ROOT, metadata)
        return
    print('Panopt development setup: every miner also runs a node. Test coins have no intended value.')
    if args.non_interactive and not args.host:
        parser.error('--non-interactive requires --host')
    previous_host = metadata.get('host') or previous_env.get('PANOPT_BIND_IP')
    hint = previous_host or address_hint()
    host = args.host or (input('IP to use in your browser [' + hint + ']: ').strip() or hint)
    address = ipaddress.ip_address(host)
    if address.is_unspecified or address.is_multicast or address.version != 4:
        parser.error('Use one IPv4 address of this machine, not a wildcard')
    if previous_host and previous_host != host and (ROOT / 'state/admin-cert.pem').exists():
        parser.error('Host changed: stop the node and configure a covering certificate before changing installation identity')
    peers = args.peers if args.peers is not None else metadata.get('peers', previous_env.get('PANOPT_PEERS', ''))
    if args.peers is None and not args.non_interactive:
        peers = input('Matching peer URL from your operator (blank keeps current/offline): ').strip() or peers
    if any(c in peers for c in '\r\n\x00"\'$'):
        parser.error('Peer URLs contain unsupported characters')
    for peer in filter(None, peers.split(',')):
        parsed = urlsplit(peer)
        if parsed.scheme not in ('http', 'https') or not parsed.hostname or parsed.username or parsed.password or parsed.query or parsed.fragment:
            parser.error('Peer URLs must be HTTP(S) without embedded credentials, query strings or fragments')
    if not peers:
        print('No peer supplied: setup can continue, but this will NOT join the existing network.')

    settings = load_json(ROOT / 'state/node/miner-settings.json')
    mode = metadata.get('wallet_mode') or args.wallet_mode
    payout = settings.get('address', '') if settings else ''
    password = None
    new_wallet = ROOT / 'wallets/wallet.pnpt'
    if not settings and not metadata:
        if args.non_interactive and not mode:
            parser.error('--non-interactive requires --wallet-mode')
        if not mode:
            role = choose('What would you like to run?', {'1': 'Node and optional miner', '2': 'Node only'}, '1')
            mode = 'none' if role == '2' else None
        if not mode:
            answer = choose('Do you already have a wallet?', {'1': 'Create a new password-protected test wallet',
                '2': 'Use an existing PUBLIC payout address (no seed needed)'}, '1')
            mode = 'new' if answer == '1' else 'existing'
        if mode == 'existing':
            payout = args.payout_address or ('' if args.non_interactive else input('Paste the public pnpt1 payout address: ').strip())
            if not valid_address(payout):
                parser.error('Payout must be pnpt1 followed by 40 hexadecimal characters')
        elif mode == 'new':
            if args.non_interactive and not args.wallet_password_stdin:
                parser.error('New non-interactive wallets require --wallet-password-stdin')
            if new_wallet.exists():
                parser.error('An existing encrypted wallet was found; preserve it and use its public payout address')
            print('The wallet password protects your wallet file; it is different from the miner access password.')
            password = wallet_password(args.wallet_password_stdin)
    else:
        if args.wallet_mode or args.payout_address:
            parser.error('Existing settings are preserved; change the payout in the authenticated miner GUI')
        mode = mode or 'existing'
        print('Existing installation detected. Wallet, access password and miner settings are preserved.')

    uid, gid = prepare_state(ROOT)
    write_private(ROOT / '.env', 'PANOPT_BIND_IP=' + host + '\nPANOPT_PEERS=' + peers +
                  '\nPANOPT_UID=' + uid + '\nPANOPT_GID=' + gid + '\n', uid, gid)
    if args.mode == 'docker':
        running = subprocess.check_output(['docker', 'compose', 'ps', '--status', 'running', '--quiet'], cwd=ROOT, text=True).strip()
        if running:
            print('Node is already running. Stop it before rebuilding; use the GUI for payout changes.')
            if metadata:
                show_access(ROOT, metadata)
            return
        subprocess.run(['docker', 'compose', 'build'], cwd=ROOT, check=True)
    cert, key = ROOT / 'state/admin-cert.pem', ROOT / 'state/admin-key.pem'
    if cert.exists() != key.exists():
        raise ValueError('Certificate/key pair incomplete; restore it before proceeding')
    base = '/data' if args.mode == 'docker' else str(ROOT / 'state')
    if not cert.exists():
        run_tool(ROOT, args.mode, 'panoptlab', ['-init-rpc-tls-for', host,
            '-rpc-tls-cert', base + '/admin-cert.pem', '-rpc-tls-key', base + '/admin-key.pem'], uid, gid)
    if password is not None:
        destination = '/wallets/wallet.pnpt' if args.mode == 'docker' else str(new_wallet)
        run_tool(ROOT, args.mode, 'panoptctl', ['wallet-new', '-out', destination,
                 '-wallet-password-stdin'], uid, gid, password)
        password = None
        payout = load_json(new_wallet)['address']
    if not settings:
        write_private(ROOT / 'state/node/miner-settings.json', json.dumps({
            'address': payout, 'cpu_percent': 5, 'auto_start': False}) + '\n', uid, gid)
    metadata = {'host': host, 'peers': peers, 'wallet_mode': mode, 'payout': payout, 'uid': uid, 'gid': gid}
    write_private(ROOT / 'state/install.json', json.dumps(metadata) + '\n', uid, gid)
    if args.mode == 'docker' and not args.no_start:
        subprocess.run(['docker', 'compose', 'up', '-d', '--no-build'], cwd=ROOT, check=True)
    show_access(ROOT, metadata)
    print('Back up wallet files and passwords privately. Never upload state/ or wallets/ to a repository or issue.')
    if args.mode == 'native' and not args.no_start:
        suffix = '.exe' if sys.platform == 'win32' else ''
        subprocess.run([str(ROOT / 'bin' / ('panoptlab' + suffix)), '-network', 'testnet',
            '-genesis', str(ROOT / 'genesis.json'), '-data', str(ROOT / 'state/node'),
            '-rpc-token-file', str(ROOT / 'state/rpc-token'), '-rpc-listen', '0.0.0.0:18777',
            '-rpc-tls-cert', str(cert), '-rpc-tls-key', str(key), '-p2p-listen', '0.0.0.0:28778',
            '-web-listen', '0.0.0.0:28779', '-peers', peers], cwd=ROOT, check=True)


if __name__ == '__main__':
    try:
        main()
    except (ValueError, FileNotFoundError) as error:
        raise SystemExit(str(error))
