# xlog — РЕЕСТР ТЕХНИЧЕСКОГО ДОЛГА

| Поле | Значение |
|---|---|
| Файл | `doc/ai/debt/TECH-DEBT.md` |
| Дата | 2026-12-18 |
| Владелец | Автор проекта |
| Норматив | `doc/SPEC/SPEC-T-debt.md` |
| Статус | действует |

Реестр — единственный источник состояния долга. Правила —
`doc/SPEC/SPEC-T-debt.md` (`REQ-DEBT-001..008`), краткий указатель —
`doc/ai/debt/README.md`. Запись `TD-NNN` не удаляется, ID не
переиспользуется. Сводка ниже генерируется
`python3 $AI_RND/tools/debt_check.py --update --root .` (гейт
`make debt-check`) и руками не правится. Очередь возврата — FIFO внутри
приоритета (P1 -> P4, затем ID); красный флаг — стоп новой разработки
(SPEC-T §6).

## Сводка (генерируется; не править вручную)

<!-- DEBT-SUMMARY:BEGIN -->
Активный долг: 0 (ОТКРЫТ 0, В РАБОТЕ 0, ЗАБЛОКИРОВАН 0)
Не активный: 9 (ПРИНЯТ 0, ПЕРЕДАНО 0, ЗАКРЫТ 8, ОТМЕНЁН 1)
Очередь возврата (FIFO): нет
Красный флаг: НЕТ
<!-- DEBT-SUMMARY:END -->

## Реестр

### TD-001
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: Приложения A-G к SPEC не выделены
- Пакеты: SPEC, doc/ai/debt
- Источник: аудит 2026-12-12, TD-001
- Доказательство: Созданы doc/SPEC/SPEC-A-architecture.md .. SPEC-G-test-basis.md; смысл не менялся
- Ссылки: doc/SPEC/SPEC-A-architecture.md..SPEC-G-test-basis.md

### TD-002
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: Нет снимка публичного API
- Пакеты: scripts/api-snapshot.sh, doc/SPEC
- Источник: аудит 2026-12-12, TD-002
- Доказательство: doc/SPEC/SPEC-contracts.snapshot + scripts/api-snapshot.sh; make api-check в check (D-02, CR-0001)
- Ссылки: doc/ai/quality/DECISIONS.md D-02; scripts/api-snapshot.sh; make api-check

### TD-003
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: Трассировка требований не привязана к тестам
- Пакеты: scripts/trace.sh, doc/ai/index
- Источник: аудит 2026-12-12, TD-003
- Доказательство: Теги // spec:, scripts/trace.sh, doc/ai/index/TRACE.txt, make trace-check в check
- Ссылки: scripts/trace.sh; doc/ai/index/TRACE.txt; make trace-check

### TD-004
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: IDEA отсутствовала
- Пакеты: IDEA.md, doc/SPEC
- Источник: аудит 2026-12-12, TD-004
- Доказательство: IDEA.md создан и перенесён в корень 2026-12-17; IDEA.pdf; make idea-check
- Ссылки: IDEA.md; IDEA.pdf; make idea-check

### TD-005
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: Приложения R/S/N/H отсутствовали
- Пакеты: doc/SPEC
- Источник: аудит 2026-12-12, TD-005
- Доказательство: Созданы SPEC-R-tools, SPEC-S-certification, SPEC-N-doc-tree, SPEC-H-traceability
- Ссылки: doc/SPEC/SPEC-R-tools.md; SPEC-S-certification.md; SPEC-N-doc-tree.md; SPEC-H-traceability.md

### TD-006
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: Реестры долга и решений, STATE отсутствовали
- Пакеты: doc/ai/debt, doc/ai/quality, doc/ai/STATE.md
- Источник: аудит 2026-12-12, TD-006
- Доказательство: Созданы doc/ai/debt/, doc/ai/quality/DECISIONS.md, doc/ai/STATE.md
- Ссылки: doc/ai/debt/TECH-DEBT.md; doc/ai/quality/DECISIONS.md; doc/ai/STATE.md

### TD-007
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: Makefile: PRJ с суффиксом /v3 при модуле без суффикса
- Пакеты: Makefile
- Источник: аудит 2026-12-12, TD-007
- Доказательство: PRJ = github.com/azorg/xlog; make xlogscan PASS (CR-0002)
- Ссылки: Makefile:1; CR-0002; make xlogscan

### TD-008
- Приоритет: P2
- Статус: ЗАКРЫТ 2026-12-12
- Тема: AGENTS.md без раздела «Запреты»
- Пакеты: AGENTS.md
- Источник: аудит 2026-12-12, TD-008
- Доказательство: Раздел «Запреты» добавлен 2026-12-12
- Ссылки: AGENTS.md раздел «Запреты»

### TD-009
- Приоритет: P3
- Статус: ОТМЕНЁН 2026-12-12
- Тема: Публикация линии 1.x и миграция потребителей
- Пакеты: релиз, потребители
- Источник: аудит 2026-12-12, TD-009
- Решение: передано в план 0001 (публикация линии 1.x); не долг
- Ссылки: doc/ai/plans/0001.plan-publication.md; PLAN.md

## Журнал изменений состояний (append-only)

2026-12-18: реестр переведён на канонический формат `### TD-NNN`
(SPEC-T-debt.md, REQ-DEBT-001..008); сводка генерируется debt_check.py;
старые записи не переписываются, статусы сохранены.
