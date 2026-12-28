# xlog — СПЕЦИФИКАЦИЯ: ДЕРЕВО ДОКУМЕНТОВ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-N-doc-tree.md | Дата: 2026.12.12 |
| Автор: AI-ассистент (pi) | Статус: действует (v0.1) |

## 1. Принцип

Корень нормативного дерева — SPEC.md (источник требований). IDEA и
FEATURES — информативные документы проекта. Пакетные README —
производные от Go-документации, не от IDEA или SPEC. Документ вне
дерева создаётся по решению Автора.

## 2. Узлы

```
    SPEC.md            нормативное ядро (разделы 1-19)
    IDEA.md/IDEA.pdf   замысел (информативный живой артефакт, корень;
                       PDF производный, make idea-pdf/idea-check)
    FEATURES.md/FEATURES.pdf  обзор возможностей для версии xlog
                       (make features-pdf/presentation-check)
    doc/SPEC/SPEC-T-debt.md управление техническим долгом (приложение T)
    doc/SPEC/SPEC-F-security.md безопасность (приложение F)
    doc/SPEC/SPEC-J-external-norms.md внешние нормы, SSDF/ASVS (§4a)
    doc/SPEC/SPEC-U-normative-refs.md нормативные ссылки (приложение U)
    AGENTS.md           правила работы агента (операционные)
    doc/CODING-STANDARD.md  стандарт кода
    checklists/         чек-листы (secure-development.md)
    doc/ai/             plans/ bugs/ audit/ debt/ quality/ qa/ index/
                        backlog/ lessons/ STATE.md
                        (долг — debt/TECH-DEBT.md, SPEC-T)
    templates/          заготовки (protocol, load-report, bug, backlog,
                        lesson, external-audit, external-audit-report, debt)
    README.md/.txt      пакетная документация (генерируется)
    CHANGELOG.md           дневник Автора (агент не пишет)
    AGENT-LOG.md        журнал AI-сессий
    cmd/xlogscan/       утилита проверки КС
    crc16/              внутренняя копия CRC16 (MIT)
```

## 3. Статусы

действует / черновик / в работе / выполнено / отклонено (с причиной) / DEPRECATED (с заменой). История не сокращается.

## 4. Правила

4.1. README каталога - указатель, не дубль правил.

4.2. Генерируемое (README, api_generated.go) не правится руками.

4.3. Ссылки на код/тесты - файл:строка.

4.4. Новые документы - в существующие узлы; новый узел - по решению Автора.
