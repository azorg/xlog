#!/usr/bin/env bash
# File: "api-snapshot.sh"
#
# Снимок публичного API xlog/logx/signal/crc16 (go doc -all).
#   scripts/api-snapshot.sh --write   обновить doc/SPEC/SPEC-contracts.snapshot
#   scripts/api-snapshot.sh           проверить (exit 1 при расхождении)
#
# Заголовок снимка (дата/ревизия) в сравнение не входит.

set -uo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT" || exit 2
SNAP=${SNAP:-doc/SPEC/SPEC-contracts.snapshot}
PKGS=(. ./logx ./signal ./crc16)

gen() {
    local p
    for p in "${PKGS[@]}"; do
        echo "================================================================"
        echo "PACKAGE $p"
        echo "================================================================"
        go doc -all "$p" 2>/dev/null || return 1
        echo
    done
}

if [ "${1:-}" = "--write" ]; then
    tmp=$(mktemp) || exit 2
    trap 'rm -f "$tmp"' EXIT
    gen > "$tmp" || { echo "api-snapshot: go doc failed" >&2; exit 2; }
    {
        echo "xlog                                    СНИМОК КОНТРАКТОВ (СГЕНЕРИРОВАНО)"
        echo "doc/SPEC/SPEC-contracts.snapshot                 Дата: $(date -u +%Y-%m-%d)"
        echo "Ревизия: $(git rev-parse --short HEAD 2>/dev/null || echo no-git)  Инструмент: go doc -all"
        echo "DO NOT EDIT: обновлять scripts/api-snapshot.sh --write."
        echo "Примечание: doc-текст + AST-снимок полей — doc/SPEC/SPEC-fields.snapshot."
        echo
        cat "$tmp"
    } > "$SNAP"
    go run ./tools/apisnap > doc/SPEC/SPEC-fields.snapshot || exit 2
    echo "api-snapshot: written $SNAP and SPEC-fields.snapshot"
    exit 0
fi

[ -f "$SNAP" ] || { echo "api-snapshot: missing $SNAP (run --write)" >&2; exit 2; }
tmp=$(mktemp) || exit 2
old=$(mktemp) || exit 2
trap 'rm -f "$tmp" "$old"' EXIT
gen > "$tmp" || { echo "api-snapshot: go doc failed" >&2; exit 2; }
tail -n +7 "$SNAP" > "$old"
if ! diff -u "$old" "$tmp" >/tmp/api-snapshot.diff; then
    echo "api-snapshot: API changed. Review diff and run scripts/api-snapshot.sh --write" >&2
    sed -n '1,80p' /tmp/api-snapshot.diff >&2
    exit 1
fi
if ! go run ./tools/apisnap | diff -u doc/SPEC/SPEC-fields.snapshot - >/tmp/api-fields.diff; then
    echo "api-check: AST fields changed. Review and run scripts/api-snapshot.sh --write" >&2
    sed -n '1,80p' /tmp/api-fields.diff >&2
    exit 1
fi
echo "api-check: ok"
