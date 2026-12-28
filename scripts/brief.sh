#!/usr/bin/env bash
# brief.sh — сводка состояния проекта для первой реплики агента.
#
# Регламент §5.1: в начале сессии агент читает AGENTS.md и даёт краткую
# справку по открытым работам, а не начинает с правок. Состав справки:
# TODO, техдолг, планы, незакрытые аудиты, нереализованные ADR; порядок
# выбора — §5.14b.
#
#   scripts/brief.sh [путь]        # по умолчанию текущий каталог
#
# Выход: текст (≤ 12 строк). Код 0 всегда: справка — не гейт.

set -uo pipefail

if [ "${1:-}" = --self-test ]; then
	self=${BASH_SOURCE[0]}
	tmp=$(mktemp -d) || exit 1
	trap 'rm -rf -- "$tmp"' EXIT
	mkdir -p "$tmp/doc/ai/bugs" "$tmp/doc/ai/audit"
	printf '| Статус | В работе |\n' > "$tmp/doc/ai/audit/0001.open.md"
	printf '| Статус | ЗАКРЫТ |\n' > "$tmp/doc/ai/audit/0002.closed.md"
	printf '| Автор: a | Статус: Исправлен |\n' > "$tmp/doc/ai/bugs/0001.closed.md"
	printf '# Report\n\nNarrative: исправлен\n' > "$tmp/doc/ai/bugs/0002.no-status.md"
	printf '| Статус | НЕ ИСПРАВЛЕН |\n' > "$tmp/doc/ai/bugs/0003.open.md"
	out=$(LC_ALL=C bash "$self" "$tmp") || exit 1
	if [[ $out != *'аудиты: 1 | дефекты: 2 [0002 0003]'* ]]; then
		printf 'brief self-test: unexpected output:\n%s\n' "$out" >&2
		exit 1
	fi
	echo 'brief self-test: ok'
	exit 0
fi

kit=${AI_RND:-$HOME/work/ai-rnd}
case "$kit" in /*) ;; *) kit=$PWD/$kit ;; esac
ROOT=${1:-.}
cd "$ROOT" 2>/dev/null || { echo "brief: нет каталога $ROOT"; exit 0; }

# Только явное поле «Статус» в шапке, не упоминание в тексте отчёта.
report_status() {
	local line rows=0
	while IFS= read -r line || [ -n "$line" ]; do
		((++rows <= 20)) || break
		[[ $line == '## '* ]] && break
		if [[ $line =~ (^|[\|*\ -])Статус[\ *]*[:\|][\ *]*([^\|]*) ]]; then
			printf '%s\n' "${BASH_REMATCH[2]}"
			break
		fi
	done < "$1"
}

todo=0; todo_top=""
if [ -f TODO.md ]; then
	# пункты: строкой «[ ] …» или строкой таблицы «| [ ] ID …»
	todo=$(grep -cE '^(\|[[:space:]]*)?\[ \]' TODO.md 2>/dev/null || true)
	todo_top=$(grep -E '^(\|[[:space:]]*)?\[ \]' TODO.md 2>/dev/null \
		| grep -oE '\[[[:space:]]*\][^A-Za-zА-Яа-я]*[A-Za-zА-Яа-я]+-[0-9]+' \
		| grep -oE '[A-Za-zА-Яа-я]+-[0-9]+' | head -3 | tr '\n' ' ')
fi
todo=${todo:-0}

debt=0; debt_ids=""; debt_brief=""; debt_flag=""
for tool in "$kit/tools/debt_check.py"; do
	[ -f "$tool" ] && command -v python3 >/dev/null 2>&1 || continue
	line=$(python3 "$tool" --brief --root . 2>/dev/null || true)
	if [ -n "$line" ]; then
		debt_brief=$(printf '%s' "$line" | sed 's/^долг: //; s/ | красный флаг:.*//')
		debt_flag=$(printf '%s' "$line" | sed -n 's/.*красный флаг: //p')
		debt=$(printf '%s' "$debt_brief" | grep -oE '^[0-9]+' || true)
		debt_ids=$(printf '%s' "$debt_brief" | grep -oE 'TD-[0-9]+' | tr '\n' ' ')
		break
	fi
done
if [ -z "$debt_brief" ]; then
	f=doc/ai/debt/TECH-DEBT.md
	if [ -f "$f" ]; then
		debt=$(sed -n '/DEBT-SUMMARY:BEGIN/,/DEBT-SUMMARY:END/p' "$f" 2>/dev/null \
			| sed -n 's/^Активный долг: \([0-9]*\).*/\1/p' | head -1)
		debt_ids=$(sed -n '/DEBT-SUMMARY:BEGIN/,/DEBT-SUMMARY:END/p' "$f" 2>/dev/null \
			| sed -n 's/^Очередь возврата (FIFO): //p' | head -1 | grep -oE 'TD-[0-9]+' | tr '\n' ' ')
		debt_flag=$(sed -n '/DEBT-SUMMARY:BEGIN/,/DEBT-SUMMARY:END/p' "$f" 2>/dev/null \
			| sed -n 's/^Красный флаг: \([^— ]*\).*/\1/p' | head -1)
	fi
fi
debt=${debt:-0}

plans=0; plans_ids=""; drafts=0
for f in doc/ai/plans/*.md; do
	[ -f "$f" ] || continue
	case "$(basename "$f")" in README*|PLANS-STATUS*|INDEX*) continue ;; esac
	# статус — в шапке; отдельно «в работе» и «черновик»
	frag=$(head -10 "$f" 2>/dev/null | grep -m1 -i 'статус' \
		| sed 's/.*[Сс]татус//' | sed 's/^[[:space:]:|]*//' | cut -d'|' -f1 | cut -d';' -f1 | cut -d',' -f1)
	[ -z "${frag// /}" ] && continue
	if printf '%s' "$frag" | grep -qiE 'исполнен|выполнен|закрыт|заверш|отмен|принят|действует'; then
		continue
	fi
	if printf '%s' "$frag" | grep -qiE 'в работе|ожида|идёт|идет'; then
		plans=$((plans + 1))
		plans_ids="$plans_ids$(basename "$f" | grep -oE '^[0-9]+' || true) "
	elif printf '%s' "$frag" | grep -qiE 'черновик|предложен|согласован'; then
		drafts=$((drafts + 1))
	fi
done

audits=0
for f in doc/ai/audit/*.md doc/ai/audit/*.txt; do
	[ -f "$f" ] || continue
	case "$(basename "$f")" in README*) continue ;; esac
	case "$(report_status "$f")" in
		ОТКРЫТ*|открыт*|Открыт*|В\ РАБОТЕ*|в\ работе*|В\ работе*|НЕ\ ЗАКРЫТ*|не\ закрыт*|Не\ закрыт*)
			audits=$((audits + 1)) ;;
	esac
done

bugs=0; bugs_ids=""
for f in doc/ai/bugs/*.md doc/ai/bugs/*.txt; do
	[ -f "$f" ] || continue
	case "$(basename "$f")" in README*) continue ;; esac
	case "$(report_status "$f")" in
		ИСПРАВЛЕН*|исправлен*|Исправлен*|ЗАКРЫТ*|закрыт*|Закрыт*|РЕШЕН*|решен*|Решен*|РЕШЁН*|решён*|Решён*|ОТМЕН*|отмен*|Отмен*|ПРИНЯТ*|принят*|Принят*|НЕ\ ВОСПРОИЗВЕДЁН*|НЕ\ ВОСПРОИЗВЕДЕН*|не\ воспроизведён*|не\ воспроизведен*|Не\ воспроизведён*|Не\ воспроизведен*) continue ;;
	esac
	bugs=$((bugs + 1)); bugs_ids="$bugs_ids$(basename "$f" | grep -oE '^[0-9]+' || true) "
done

adr=0; adr_ids=""
for f in doc/ai/adr/*.md; do
	[ -f "$f" ] || continue
	case "$(basename "$f")" in README*) continue ;; esac
	if grep -qiE 'Статус.*(ПРЕДЛОЖ|ОБСУЖД|НЕ ПРИНЯТ|ЧЕРНОВИК|ОТКРЫТ)' "$f" 2>/dev/null; then
		adr=$((adr + 1))
		adr_ids="$adr_ids$(basename "$f" | grep -oE '^[0-9]+' || true) "
	fi
done

debt_ids=$(printf '%s' "$debt_ids" | xargs 2>/dev/null || true)
echo "[BRIEF] TODO: $todo${todo_top:+ (${todo_top% })} | долг: $debt${debt_ids:+ [$debt_ids]}${debt_flag:+ | красный флаг: $debt_flag}"
echo "Планы: $plans${plans_ids:+ [${plans_ids% }]}${drafts:+ +${drafts} черновик} | аудиты: $audits | дефекты: $bugs${bugs_ids:+ [${bugs_ids% }]} | ADR: $adr${adr_ids:+ [${adr_ids% }]}"
if [ "$todo" -gt 6 ]; then
	echo "Внимание: открытых пунктов больше 6 — §5.14a (список стал хранилищем)"
fi
if [ "$debt_flag" = "ДА" ]; then
	echo "КРАСНЫЙ ФЛАГ ДОЛГА: новые функции не брать до решения владельца (SPEC-T §6)."
fi
for registry in backlog lessons; do
	tool="$kit/tools/${registry}_check.py"
	[ -f "$tool" ] || tool="scripts/${registry}_check.py"
	if [ -d "doc/ai/$registry" ] && [ -f "$tool" ]; then
		python3 "$tool" --brief --root .
	fi
done
echo "Порядок: класс I (без решений) → II (§5.14b): TODO, долг, аудит, планы, остатки."
