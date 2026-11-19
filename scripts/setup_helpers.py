"""Local-only installer prompts and per-install credentials; no cloud account."""
import getpass
import ipaddress
import json
import os
from pathlib import Path
import re
import secrets
import socket
import subprocess
import sys


def load_json(path, default=None):
    return json.loads(path.read_text(encoding='utf-8')) if path.exists() else default


def choose(message, options, default):
    while True:
        print(message)
        for key, text in options.items():
            print('  ' + key + '. ' + text)
        value = input('Choose [' + default + ']: ').strip() or default
        if value in options:
            return value
        print('Choose one of the listed numbers.')


def address_hint():
    try:
        with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as connection:
            connection.connect(('192.0.2.1', 9))  # Route lookup only; no packet sent.
            return connection.getsockname()[0]
    except OSError:
        return '127.0.0.1'


def valid_address(value):
    return bool(re.fullmatch(r'pnpt1[0-9a-fA-F]{40}', value))


def wallet_password(from_stdin=False):
    if from_stdin:
        value = sys.stdin.readline(1026).rstrip('\r\n')
        if len(value) < 12 or len(value.encode()) > 1024:
            raise ValueError('Wallet password must have at least 12 characters and at most 1024 bytes')
        return value
    while True:
        value = getpass.getpass('Choose a wallet password (12+ characters, hidden): ')
        if len(value) < 12 or len(value.encode()) > 1024:
            print('Use at least 12 characters and at most 1024 bytes.')
            continue
        if value == getpass.getpass('Repeat wallet password: '):
            return value
        print('Passwords did not match. Try again.')


def write_private(path, text, uid, gid):
    if path.is_symlink():
        raise ValueError('Installation metadata/credential files cannot be symlinks')
    path.write_text(text, encoding='utf-8')
    path.chmod(0o600)
    if hasattr(os, 'geteuid') and os.geteuid() == 0:
        os.chown(path, int(uid), int(gid))


def prepare_state(root):
    uid = str(os.getuid() or 65532) if hasattr(os, 'getuid') else '65532'
    gid = str(os.getgid() or 65532) if hasattr(os, 'getgid') else '65532'
    for path in (root / 'state', root / 'state/node', root / 'wallets'):
        if path.is_symlink():
            raise ValueError('Installation state and wallet directories cannot be symlinks')
        path.mkdir(mode=0o700, parents=True, exist_ok=True)
        if hasattr(os, 'geteuid') and os.geteuid() == 0:
            os.chown(path, int(uid), int(gid))
    token = root / 'state/rpc-token'
    if not token.exists():
        write_private(token, secrets.token_urlsafe(32) + '\n', uid, gid)
    if len(token.read_text().strip()) < 32:
        raise ValueError('Existing miner access password is invalid; restore it before continuing')
    return uid, gid


def run_tool(root, mode, tool, options, uid, gid, password=None):
    if mode == 'docker':
        mount = root / ('wallets' if tool == 'panoptctl' else 'state')
        target = '/wallets' if tool == 'panoptctl' else '/data'
        command = ['docker', 'run', '--rm', '--network', 'none', '--user', uid + ':' + gid,
                   '-v', str(mount) + ':' + target, '--entrypoint', '/usr/local/bin/' + tool,
                   'panopt-node:development']
        if password is not None:
            command.insert(3, '-i')
    else:
        command = [str(root / 'bin' / (tool + ('.exe' if sys.platform == 'win32' else '')))]
    subprocess.run(command + options, cwd=root, check=True,
                   input=None if password is None else password + '\n', text=True)


def show_access(root, metadata):
    host = metadata['host']
    print('\nYour private miner control: https://' + host + ':18777/admin/miner')
    print('Read-only explorer: http://' + host + ':28779/')
    print('Miner access password: ' + (root / 'state/rpc-token').read_text().strip())
    print('This password unlocks the miner panel. It is NOT your wallet password.')
    print('Keep this output private; the panel can remember a trusted browser for 30 days.')
    settings = load_json(root / 'state/node/miner-settings.json', {})
    payout = settings.get('address') or metadata.get('payout')
    if payout:
        print('Saved public payout address: ' + payout)
    if metadata.get('wallet_mode') == 'new':
        print('Wallet backup: wallets/wallet.pnpt plus the wallet password you chose.')
        print('The wallet password is not stored or recoverable by this installer.')
        print('Unlock locally: python3 scripts/wallet.py address (Windows: py -3 scripts/wallet.py address).')
    if not metadata.get('peers'):
        print('No peer is configured: this installation has NOT joined the existing network.')
    print('Mining stays off until you save/check the payout address and start it in the panel.')
