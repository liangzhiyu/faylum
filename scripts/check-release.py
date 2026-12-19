#!/usr/bin/env python3
"""Fail closed on private files or recognizable secrets. Never print matched data."""
import argparse
import json
import os
import re
from pathlib import Path

FORBIDDEN = {'auth.json', 'credentials.json', 'config.json', 'settings.json', '.env', '.git', '.DS_Store', 'sessions', 'workspace'}
PATTERNS = [re.compile(rb'tvly-(?:dev-|prod-)?[A-Za-z0-9_-]{24,}'), re.compile(rb'sk-(?:proj-|svcacct-)?[A-Za-z0-9_-]{32,}'), re.compile(rb'-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----')]

def check(root, known_secrets=()):
    failures=[]
    if not root.is_dir(): return ['missing package directory']
    for path in root.rglob('*'):
        relative=path.relative_to(root)
        if path.is_symlink():
            failures.append(f'{relative}: symlink is not allowed'); continue
        if any(part in FORBIDDEN or part.startswith('.env.') or part.endswith(('.p12','.pfx','.keychain-db')) for part in relative.parts):
            failures.append(f'{relative}: private or unexpected file'); continue
        if path.is_file():
            data=path.read_bytes()
            if any(pattern.search(data) for pattern in PATTERNS) or any(secret in data for secret in known_secrets if len(secret)>=12):
                failures.append(f'{relative}: potential secret detected')
    return failures

if __name__=='__main__':
    parser=argparse.ArgumentParser();parser.add_argument('bundle',type=Path);args=parser.parse_args()
    # Read only for comparison; never include or print any credential values.
    known=[]
    states=[Path.home()/'Library/Application Support'/name for name in ('Faylum',)]
    states.append(Path(os.environ.get('PI_CODING_AGENT_DIR',str(Path.home()/'.pi/agent'))))
    states.extend(Path(os.environ[name]).resolve() for name in ('FAYLUM_CONFIG_DIR',) if os.environ.get(name))
    def collect(v):
        if isinstance(v,dict):
            for k,x in v.items():
                if k in ('access','refresh','key','apiKey','accessToken','refreshToken') and isinstance(x,str):known.append(x.encode())
                else:collect(x)
        elif isinstance(v,list):
            for x in v:collect(x)
    for state in states:
        for filename in ('credentials.json','pi/auth.json','auth.json','models.json','tavily.json'):
            file=state/filename
            if file.exists():
                try:
                    value=json.loads(file.read_text())
                    if filename=='credentials.json':known.extend(v.encode() for v in value.values() if isinstance(v,str))
                    else:collect(value)
                except (OSError,ValueError):raise SystemExit('Cannot inspect local credential file; release check stopped')
    failures=check(args.bundle,known)
    if failures:raise SystemExit('\n'.join(failures))
    print('Release artifact scan passed (private files and recognizable secrets).')
