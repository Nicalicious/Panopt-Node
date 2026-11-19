#!/usr/bin/env python3
"""One broad source/privacy/test/build pass for the public development package."""
import argparse
import hashlib
import ipaddress
import os
from pathlib import Path
import re
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--cross-build', action='store_true')
    args = parser.parse_args()
    files = subprocess.check_output(['git', 'ls-files', '-z'], cwd=ROOT).decode().split('\0')
    problems = []
    for name in filter(None, files):
        path = ROOT / name
        data = path.read_bytes()
        if len(data) > 3 * 1024 * 1024:
            problems.append(name + ': oversized file')
        if b'\0' in data or path.suffix.lower() in ('.png', '.ico'):
            continue
        if len(data.splitlines()) > 800:
            problems.append(name + ': over 800 lines')
        if re.search(rb'[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}', data, re.I):
            problems.append(name + ': email address')
        for raw in re.findall(rb'(?<![\d.])(?:\d{1,3}\.){3}\d{1,3}(?![\d.])', data):
            try:
                address = ipaddress.ip_address(raw.decode())
            except ValueError:
                continue
            if any(address in network for network in (ipaddress.ip_network('10.0.0.0/8'),
                ipaddress.ip_network('172.16.0.0/12'), ipaddress.ip_network('192.168.0.0/16'))):
                # These are scanner definitions, not an operator endpoint.
                if name != 'scripts/validate.py':
                    problems.append(name + ': private IPv4 address')
        if re.search(rb'(?:C:[\\/]Users[\\/]|/(?:home|Users)/)[^/\\\s]+', data, re.I):
            problems.append(name + ': personal home path')
        if re.search(rb'(?m)^-----BEGIN (?:OPENSSH |RSA |EC )?PRIVATE KEY-----', data):
            problems.append(name + ': private key')
        if path.suffix == '.md':
            for link in re.findall(r'\]\(([^)]+)\)', data.decode('utf-8')):
                if '://' not in link and not link.startswith('#') and not (path.parent / link.split('#')[0]).exists():
                    problems.append(name + ': broken local documentation link')
    for line in (ROOT / 'runtime/MANIFEST.sha256').read_text().splitlines():
        checksum, name = line.split('  ', 1)
        if hashlib.sha256((ROOT / 'runtime' / name).read_bytes()).hexdigest() != checksum:
            problems.append('runtime/' + name + ': source manifest mismatch')
    for name in ('setup.py', 'setup_helpers.py', 'wallet.py', 'validate.py'):
        compile((ROOT / 'scripts' / name).read_text(), name, 'exec')
    if problems:
        raise SystemExit('\n'.join(sorted(set(problems))))
    print('PASS: public files, source manifest, sizes, privacy and documentation links', flush=True)
    subprocess.run(['go', 'test', './...'], cwd=ROOT / 'runtime', check=True)
    if args.cross_build:
        output = ROOT / 'dist'
        output.mkdir(exist_ok=True)
        for system, architecture in [('linux', 'amd64'), ('linux', 'arm64'), ('windows', 'amd64'),
                                     ('darwin', 'amd64'), ('darwin', 'arm64')]:
            env = dict(os.environ, GOOS=system, GOARCH=architecture, CGO_ENABLED='0')
            for tool in ('panoptlab', 'panoptctl'):
                name = tool + '-' + system + '-' + architecture + ('.exe' if system == 'windows' else '')
                subprocess.run(['go', 'build', '-trimpath', '-buildvcs=false', '-o', str(output / name),
                                './cmd/' + tool], cwd=ROOT / 'runtime', env=env, check=True)
            print('PASS: compiled ' + system + '/' + architecture + ' (not a native runtime test)', flush=True)


if __name__ == '__main__':
    main()
