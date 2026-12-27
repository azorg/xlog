# xlog — СОСТОЯНИЕ РАЗРАБОТКИ

| Поле | Значение |
|---|---|
| doc/ai/STATE.md | Дата: 2026.12.12 |
| Автор: AI-ассистент (pi) | Статус: действует |

## 1. Где остановились

Репозиторий github.com/azorg/xlog, ветка main. Модуль без суффикса версии;
линия 1.x требует Go 1.27; старые версии (0.x..1.4.7) отозваны через retract;
первая публикуемая - v1.5.0. Последние коммиты: документация переноса
аргументов вызова, gofmt после переноса, модуль xlog (без /v3).

## 2. Что открыто

  - публикация линии 1.x и миграция потребителей (PLAN-0001);
  - полный охват трассировки (метрика TRACE-COVERAGE);
  - AST-снимок полей/тегов (отдельная задача, не долг).
Открытого техдолга нет: TD-001..008 закрыты, TD-009 передан в PLAN-0001.

## 3. Проверки

```
    make all   (fmt + generate + simplify + vet + doc + xlogscan)
    make test  (go test ./... + покрытие + html)
    make test-race
    test.sh    (xlog.env + живой вывод)
```

## 4. Потребители

cterm подключает модуль; cnet и legacy-project пока держат локальные копии
(заморожены, не трогать до решения). Источник истины - этот репозиторий.

## 5. Стенды/артефакты

Локально; logs/ и test-cover.* вне git. Внешних стендов нет.

## 6. Следующий шаг

Публикация линии 1.x по PLAN-0001; полный охват TRACE-COVERAGE; AST-снимок
полей - при следующем изменении API.

## Миграция ai-rnd 0007 (2026-12-15)

- Процесс: `doc/ai/PROCESS-0.0.2.md` §8; `PLAN-0005`.
- Практики 0007 по свойству; терминология — `doc/ai/GLOSSARY.md`/FAQ.
- Код и контракты не менялись; старые записи сохранены.

## Миграция ai-rnd §5.16 (2026-12-18)

- Процесс внешнего аудита, первопричины, явный upstream-ответ:
  `doc/ai/PROCESS-0.0.2.md` §9; `PLAN-0006`.
- Шаблоны: `templates/external-audit.md`,
  `templates/external-audit-report.md`, `templates/bug.md`; гейт
  `make audit-check`; SPEC `REQ-AUDIT-0001..005`.
- Внешний аудит не ведётся; старые записи не переписаны.

## Миграция ai-rnd §5.7: техдолг (2026-12-18)

- `PLAN-0007`; `doc/SPEC/SPEC-T-debt.md` (REQ-DEBT-001..008),
  `templates/debt.md`, реестр `doc/ai/debt/TECH-DEBT.md` (канонические
  TD-001..009, сводка генерируется), гейт `make debt-check` и
  `tests/debt-gate.sh`, `make brief` показывает очередь и флаг.
- Активного долга нет, красный флаг НЕТ; старые записи не переписаны.

## Миграция ai-rnd §6.9: безопасная разработка (2026-12-18)

- `PLAN-0008`; `doc/SPEC/SPEC-F-security.md`, `SPEC-J-external-norms.md`,
  `SPEC-U-normative-refs.md`, `REQ-SEC-001..005` (SPEC §16), чек-лист
  `checklists/secure-development.md`, `templates/bug.md` §0;
- внутренний аудит всех ошибок:
  `doc/ai/audit/2026-12-internal-audit-all-errors.md` (находки
  0001..0011 + BUG-0001);
- гейт `make secdev-check` (в `process-check`), тесты
  `secdev_process_test.go`; код и контракты не менялись.

## 2026-12-19: внедрение RS-0018 (безопасная разработка Go)

- Внесены safety/security, Go-профиль, class-sweep/валидация,
  RG-01/RG-02 и контрольный проход классификации в
`doc/SPEC/SPEC-F-security.md` и
  `checklists/secure-development.md`; обновлён шаблон бага.
- Добавлены скилы `.agents/skills/safe-go/SKILL.md` и
  `.agents/skills/security-audit/SKILL.md`.
- Код и контракты не менялись; гейты — см. журнал.

## 2026-12-19: волна 1 PLAN-0009 — safe-go-scan

- Добавлен `scripts/safe-go-scan.py` (D-001/004/006/008/010/012/014/
  020/022/024), цель `make safe-go-scan` в `process-check`, храповик
  `doc/ai/quality/SAFE-GO-BASELINE.tsv` (снимок ошибок; рост запрещён).
- Код и контракты не менялись; гейты — см. журнал.

## 2026-12-19: остатки 0018 закрыты

- `SAFE-GO-BASELINE.tsv`: 0 ошибок (baseline снижен до нуля).
- `safe-go-scan`: 0 errors; D-011/D-018 добавлены; D-001/D-006/
  D-014/D-020/D-022 уточнены; `make safe-go-scan` PASS.

## 2026-12-23: сверка каркаса (режим 1, плейбук B)

- Уточнены правила независимого ревью и участия ИИ в SPEC.
- Справка начала сессии учитывает незакрытые дефекты.
- Долг перенесён в отдельные записи с прежними ID.
- Стандарт кодирования и поведение продукта не менялись.

## 2026-12-27: реестр backlog и строгие ID документов

- Введён бэклог `doc/ai/backlog/` (`BL-NNNN`; `make backlog-check`):
  BL-0001 (v1.5.0: тег, артефакты, уведомление), BL-0002 (TRACE-COVERAGE
  и AST-снимок).
- Введены строгие ID документов `doc/ai` (`doc/ai/DOC-IDS.tsv`,
  `make doc-ids-check`); ссылки мигрированы, находок 0.
