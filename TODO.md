# # TODO — только открытые/текущие задачи. История — git, планы, AGENT-LOG.md.

| Поле | Значение |
|---|---|
| [ ] XL-0100 | Публикация линии 1.x (v1.5.0) по плану 0001 |
| [ ] XL-0101 | Миграция потребителей (cterm уже; cnet/legacy-project — по решению) |
| [ ] XL-0102 | Полный охват трассировки (метрика TRACE-COVERAGE) |
| [ ] XL-0103 | AST-снимок полей/тегов (после go doc-снимка) |
| [~] XL-0104 | Миграция документов на Markdown (+ журналы) по ai-rnd §4.10 |

Заведено 2026.12.13 по указанию Автора: doc/SPEC, doc/ai,

TODO, OVERVIEW, CODING-STANDARD - в .md; попутно журналы

AGENT-LOG.md -> AGENT-LOG.md, CHANGELOG.md -> CHANGELOG.md (содержимое и порядок записей сохраняются). Не трогаем: README.txt/README.md (go doc), VERSION.txt, doc/ai/index, AUDIT-WAIVERS, snapshots, лицензии. Основание: D-03, ai-rnd REGULATION §4.10, D-13/D-15/D-16. План: doc/ai/plans/0003.plan-md-migration.md. Тесты: make check (fmt-check, vet, test, api-check, trace-check), make doc, make index.
