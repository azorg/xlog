#!/usr/bin/env bash
# File: "trace.sh"
#
# Матрица трассировки: теги // spec: в тестах -> требование/тест.
#   scripts/trace.sh --write   обновить doc/ai/index/TRACE.txt
#   scripts/trace.sh           проверить (exit 1 при расхождении)
#
# Формат тега: // spec: A1, L2   (над func Test...)

set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT" || exit 2
OUT=${TRACE_OUT:-doc/ai/index/TRACE.txt}

gen() {
    python3 - "$ROOT" <<'PY'
import glob, os, re, sys
root = sys.argv[1]
rows = []
for path in sorted(glob.glob(os.path.join(root, '*_test.go')) +
                   glob.glob(os.path.join(root, '**', '*_test.go'), recursive=True)):
    rel = os.path.relpath(path, root)
    if rel.startswith('vendor/') or rel.startswith('doc/'):
        continue
    lines = open(path, encoding='utf-8', errors='replace').read().splitlines()
    pending = []
    for i, line in enumerate(lines, 1):
        m = re.match(r'\s*//\s*spec:\s*(.+)$', line)
        if m:
            pending.extend(x.strip() for x in m.group(1).split(',') if x.strip())
            continue
        f = re.match(r'func\s+(Test\w+)\(', line)
        if f and pending:
            for tid in pending:
                rows.append((tid, f'{rel}:{f.group(1)}'))
            pending = []
print('xlog — матрица трассировки (сгенерировано scripts/trace.sh; DO NOT EDIT)')
print()
print('Требование | Тест')
print('-----------|-----')
for tid, test in sorted(set(rows)):
    print(f'{tid} | {test}')
PY
}

if [ "${1:-}" = "--write" ]; then
    gen > "$OUT.tmp" && mv "$OUT.tmp" "$OUT"
    echo "trace: written $OUT"
    exit 0
fi
[ -f "$OUT" ] || { echo "trace: missing $OUT (run --write)" >&2; exit 2; }
gen > "$OUT.tmp"
if ! diff -u "$OUT" "$OUT.tmp" >/tmp/trace.diff; then
    echo "trace: matrix is stale; run scripts/trace.sh --write" >&2
    sed -n '1,80p' /tmp/trace.diff >&2
    rm -f "$OUT.tmp"
    exit 1
fi
rm -f "$OUT.tmp"
echo "trace-check: ok"
