#!/usr/bin/env python3
"""Unlock the local encrypted development wallet without storing its password."""
import argparse
import getpass
import json
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('command', choices=('address', 'balance'))
    parser.add_argument('--mode', choices=('docker', 'native'), default='docker')
    args = parser.parse_args()
    wallet = ROOT / 'wallets/wallet.pnpt'
    if not wallet.exists():
        parser.error('No local encrypted wallet. An existing payout address does not import its private keys here.')
    metadata = json.loads((ROOT / 'state/install.json').read_text())
    password = getpass.getpass('Wallet password (not miner access password): ')
    if args.mode == 'docker':
        command = ['docker', 'run', '--rm', '-i', '--network', 'none', '--user',
                   str(metadata.get('uid', '65532')) + ':' + str(metadata.get('gid', '65532')), '-v', str(ROOT / 'wallets') +
                   ':/wallets:ro', '--entrypoint', '/usr/local/bin/panoptctl', 'panopt-node:development',
                   'address', '-wallet', '/wallets/wallet.pnpt', '-wallet-password-stdin']
    else:
        suffix = '.exe' if sys.platform == 'win32' else ''
        command = [str(ROOT / 'bin' / ('panoptctl' + suffix)), 'address', '-wallet', str(wallet), '-wallet-password-stdin']
    result = subprocess.run(command, input=password + '\n', text=True, check=True, capture_output=True)
    password = None
    address = result.stdout.strip()
    if args.command == 'address':
        print(address)
    else:
        import urllib.request
        config = json.loads((ROOT / 'state/install.json').read_text())
        with urllib.request.urlopen('http://' + config['host'] + ':28779/api/account/' + address, timeout=10) as response:
            account = json.load(response)
        print('Public address:', address)
        print('Public development balance:', account['balance'], 'PNPT')


if __name__ == '__main__':
    try:
        main()
    except subprocess.CalledProcessError as error:
        raise SystemExit('Wallet unlock failed. Check the wallet password and Docker/native tool availability.')
