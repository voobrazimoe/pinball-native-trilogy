#!/usr/bin/env python3
"""Clone the games' repositories beside this one, at the commits in games.lock.

A repository that is there already is left alone; build.py checks its commit.
"""
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent

for line in (ROOT/'games.lock').read_text().split('\n'):
    if not line or line.startswith('#'):
        continue
    name, commit = line.split()
    target = ROOT.parent/name
    if target.exists():
        print(f'{target} is there already')
        continue
    subprocess.run(['git', 'clone', '--quiet', f'https://github.com/voobrazimoe/{name}', str(target)], check=True)
    subprocess.run(['git', '-C', str(target), 'checkout', '--quiet', '--detach', commit], check=True)
    print(name, commit)
