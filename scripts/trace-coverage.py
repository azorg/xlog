#!/usr/bin/env python3
"""TRACE-COVERAGE: доля ID SPEC, у которых есть тег // spec:."""
import re
import sys
from pathlib import Path


def ids(path, pat):
    out = set()
    for line in Path(path).read_text(encoding='utf-8').splitlines():
        m = re.match(pat, line)
        if m:
            out.add(m.group(1))
    return out


spec = ids('doc/SPEC/SPEC.md', r'^\s{2,}([A-Z][0-9]+)\s{2,}')
trace = ids('doc/ai/index/TRACE.txt', r'^([A-Z][0-9]+) \|')
covered = len(spec & trace)
print(f'TRACE-COVERAGE covered={covered} total={len(spec)} '
      f'percent={100*covered/max(len(spec),1):.1f}')
missing = sorted(spec - trace)
if '--list' in sys.argv:
    for x in missing:
        print(x)
