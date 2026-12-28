## 2026-12-28 [Пн] (модель AI-ассистент, we) <AI/we>

- ДОКУМЕНТИРОВАНО: синхронизация с ai-rnd `9b812e3` (`PLAN-0010`).
- ИСПРАВЛЕНО: IDEA и FEATURES показывают xlog 1.5.0 в Markdown и PDF;
  генератору передаётся корень xlog. Добавлена проверка версии и свежести.
- ДОКУМЕНТИРОВАНО: в IDEA §3.3 изложен смысл `doc.go`; README по-прежнему
  генерируется из Go-документации. Изменение `doc.go` требует сверки IDEA.
- ДОБАВЛЕНО: реестры бэклога и уроков, проверки ID, рабочих документов
  и ссылок, самотест `brief`; старые отчёты сохранены.
- ДОКУМЕНТИРОВАНО: сообщение коммита описывает результат («Что сделано?»).
  Хук `commit-msg` принимает `core:` и `doc:` и отклоняет префиксы с областью в скобках.
- ИСПРАВЛЕНО: удалён оставшийся тег `doc` у `Config.Level` (BUG-0002).
  Ключи YAML/JSON и комментарий сохранены; добавлен регресс-тест,
  перегенерированы README и снимки API.
- ДОКУМЕНТИРОВАНО: в IDEA уточнены сценарии перехода со slog и границы
  журналирования, в FEATURES описаны настройка, поля, ограничение частоты
  и проверка JSON-журнала. Удалён устаревший OVERVIEW.md и ссылки на него
  из действующей документации. Код и контракты не менялись.

## 2026-12-27 (AI-ассистент) — реестр backlog и строгие ID документов

Введены реестр `doc/ai/backlog/` (`BL-NNNN`, статусы-степени внедрения;
`make backlog-check`; BL-0001..BL-0002 — В ПЛАНАХ) и строгие ссылки на
документы `doc/ai` с префиксом класса и номером (`doc/ai/DOC-IDS.tsv`,
`make doc-ids-check`: находок 0). `make brief` показывает бэклог.
IDEA.pdf пересобран, реестр долга перегенерирован. Проверки:
`make backlog-check doc-ids-check process-check` — PASS.
## 2026-12-18 [Пт] (модель AI-ассистент, pi) <AI/pi>

- Внедрение требований безопасной разработки ai-rnd (REGULATION §6.9):
  - `doc/SPEC/SPEC-F-security.md` (активы, границы доверия, модель
    угроз, классы C-01..C-12, внутренний аудит ошибок),
    `SPEC-J-external-norms.md` (§4a SSDF/ASVS, §4b),
    `SPEC-U-normative-refs.md`; `REQ-SEC-001..005` в SPEC.md §16;
  - чек-лист `checklists/secure-development.md`, блок
    «0. Классификация ошибки» в `templates/bug.md`;
  - внутренний аудит всех ошибок: `doc/ai/audit/
    2026-12-internal-audit-all-errors.md` (находки 0001..0011, баг
    0001; повторяющиеся C-11/C-02 — требование/гейт/регресс);
  - гейт `make secdev-check` (в `process-check`), тест
    `secdev_process_test.go`, PLAN-0008, решение D-018;
  - `make process-check`, `make check` — PASS; код и контракты не
    менялись.

## 2026-12-18 [Пт] (модель AI-ассистент, pi) <AI/pi>

- Внедрение строгого управления техдолгом ai-rnd (REGULATION §5.7,
  коммит `b8a3317`):
  - `doc/SPEC/SPEC-T-debt.md` (REQ-DEBT-001..008, AC-DEBT-01/02),
    `SPEC.md`, `SPEC-N-doc-tree.md`, `templates/debt.md`;
  - реестр `doc/ai/debt/TECH-DEBT.md` переведён на `### TD-NNN` с
    полями по статусу, сводка генерируется `debt_check.py --update`;
    TD-001..008 закрыты, TD-009 отменён (передан в PLAN-0001);
  - гейт `make debt-check` + `tests/debt-gate.sh` в `process-check`,
    `scripts/brief.sh` показывает очередь и красный флаг, тест
    трассировки `debt_process_test.go`, `PLAN-0007`;
  - `make process-check`, `make check` — PASS; код и контракты не
    менялись.

## 2026-12-18 [Пт] (модель AI-ассистент, pi) <AI/pi>

- Внедрение последних доработок ai-rnd (REGULATION §5.16, коммиты
  `cad06f0`/`e5e0840`): процесс внешнего аудита как процесс сессий,
  предварительная классификация первопричин (UPSTREAM/CORE/MIXED),
  обязательный явный upstream-ответ, итоговый отчёт MD+PDF с
  отпечатком.
  - Шаблоны `templates/external-audit.md`,
    `templates/external-audit-report.md`, `templates/bug.md`.
  - SPEC: `REQ-AUDIT-0001..005`; гейт `scripts/audit-check.py`
    (`make audit-check` в `process-check`).
  - `doc/ai/PROCESS-0.0.2.md` §9, `AGENTS.md`, `doc/ai/bugs/README.md`,
    `doc/ai/audit/README.md`, `SPEC-N`; IDEA: принцип I-07 дополнен,
    `IDEA.pdf` пересобран; тесты трассировки, `PLAN-0006`.
  - Код и контракты не менялись; старые записи не переписаны.

## 2026-12-17 [Чт] (модель AI-ассистент, pi) <AI/pi>

- Миграция на уточнённый регламент ai-rnd (IDEA-артефакт, протоколы
  испытаний, git-flow):
  - `IDEA.md` перенесён в корень (`git mv doc/SPEC/IDEA.md IDEA.md`),
    переработан по шаблону: принципы `I-01..I-08` (блок
    `idea:principles`), достаточность, оценка эффективности с
    фактами/ограничениями, карта `idea:spec-map` на `REQ-OBS-*`/
    `REQ-DOC-*`; собран производный `IDEA.pdf` (отпечаток
    `IDEA-SHA256`).
  - SPEC: новый `REQ-DOC-002` (IDEA — живой артефакт, `idea-check`
    в `make check`); дерево документов (SPEC-N) обновлено.
  - Makefile: цели `idea-check`/`idea-pdf` (`$(AI_RND)/tools/`),
    `idea-check` включён в `check`/`process-check`.
  - Протоколы (§2.6/§13.F): шаблон `templates/protocol.md` обновлён
    (методика по частям, воспроизводимость, метрики с порогом и
    ссылкой на SPEC, подпись, evidence); добавлен
    `templates/load-report.md`; `doc/ai/qa/README.md` — терминология
    «отчёт» (класс) / «протокол испытаний» (вид), именование
    `NNNN.protocol-<тема>.md`, серия `load/`.
  - AGENTS.md: объявлен регламент git-flow (§5.12.1.0): GitHub Flow,
    ствол `main`, тема-ветки `<тип>/<NNNN>-<slug>`, rebase +
    `merge --no-ff`, теги/release/hot-fix, запреты; legacy-ветки
    `develop`/`go1.20`/`latest` помечены вне регламента.
  - `make idea-check` PASS (principles=8 mapped=8); код и контракты
    не менялись.

## 2026.12.15 [Вт] (модель AI-ассистент, pi) <AI/pi>

- Миграция на актуальный каркас ai-rnd (PLAN-0007, RS-0016):
  процесс `doc/ai/PROCESS-0.0.2.md` §8, `PLAN-0005`;
  классы знания `CODE-INVARIANTS.md` и `PITFALLS.md`,
  терминология `GLOSSARY`/FAQ, шаблоны/проверки по свойству.
- Код и контракты не менялись; старые записи сохранены.

## 2026-12-14 [Пн] (модель AI-ассистент, pi) <AI/pi>

 * ЗАКРЫТ `XL-0103`: AST-снимок экспортируемых структур и тегов —
  `tools/apisnap` + `doc/SPEC/SPEC-fields.snapshot`; `scripts/api-snapshot.sh`
  пишет и проверяет оба снимка (`make api-write`/`api-check`).
 * `TODO.md` xlog пуст; долг 0.
## 2026-12-14 [Пн] (модель AI-ассистент, pi) <AI/pi>

 * ЗАКРЫТ `XL-0102`: введена метрика `TRACE-COVERAGE`
  (`scripts/trace-coverage.py`, `make trace-coverage`), базовая точка
  42/140 = 30.0 % в `doc/ai/quality/TRACE-COVERAGE.tsv`. По SPEC-H §4.3
  это метрика, не гейт: новые тесты/регрессы обязаны иметь `// spec:`.
## 2026-12-14 [Пн] (модель AI-ассистент, pi) <AI/pi>

 * ЗАКРЫТ `XL-0101`: cterm, cnet, legacy-project используют `github.com/azorg/xlog
  v1.5.0`; локальных копий `pkg/xlog` нет.
 * ЗАКРЫТ `XL-0104`: документы xlog переведены на Markdown; устаревшие
  ссылки на `.txt` заменены на `.md` (кроме разрешённых README.txt,
  VERSION.txt, TRACE.txt, AUDIT-WAIVERS и baselines). PLAN-0003 — выполнен.
## 2026-12-14 [Пн] (модель AI-ассистент, pi) <AI/pi>

 * ЗАКРЫТ `XL-0100`: линия 1.x опубликована — тег `v1.5.0` есть локально и в
  `origin`, PLAN-0001 выполнен. Запись удалена из `TODO.md`.

## 2026-12-13 [Вс] (модель AI-ассистент, pi) <AI/pi>

Доведено до 100% по аудиту ai-rnd (было 30/32, 93%).

- ДОБАВЛЕНО: `agents/` (STATUS, coord.sh, watcher, locks, README) —
  координация параллельных сессий; `doc/release/` + `scripts/build-docs.sh`
  и цель `make docs` (TXT/ODT/PDF из Markdown с подстановкой версии).
- ДОБАВЛЕНО: `scripts/sast-gate.sh` + база `SAST-BASELINE.tsv` (цель
  `sast-gate` в `make check`), `scripts/quality-metrics.sh` + история
  метрик; `.githooks/commit-msg` (формат коммита).
- ПРОВЕРЕНО: `make sast-gate`, `make metrics`, `make docs` (12 файлов);
  аудит ai-rnd: 32/32 (100%), P2 нет.

# AGENT-LOG — журнал ИИ-агента (xlog)

Ведётся агентом по каждому законченному изменению; не нормативный. До 2026-12-13 файл назывался `ChangeLog.ai` (переименование — ai-rnd D-09/D-16, playbook E); записи и их порядок не менялись.


## 2026.12.13 [Вс] (модель AI-ассистент, pi) <AI/pi>

- ПЕРЕВЕДЕНО (ai-rnd D-20): README.md пакетов генерируется
  ai-rnd/tools/godocmd вместо gomarkdoc (4 файла были его: корень,
  logx, signal, cmd/xlogscan); у crc16 README не было — созданы
  README.md и README.txt. Makefile (корень и пакетные) — цели `readme`
  и `readme-check`, `readme-check` входит в `make check`; исключения и
  режим ссылок — `godocmd.conf` (`@links relative`).
- ДОКУМЕНТЫ: AGENTS, `doc/SPEC/SPEC-R-tools.md` (утилита gomarkdoc →
  godocmd, раздел «Документация»).

## 2026.12.12 [Сб] (модель AI-ассистент, pi) <AI/pi>

- ЗАКРЫТО (TD-001..007, пилот ai-rnd): приложения SPEC-A..G; снимок API
  как гейт (scripts/api-snapshot.sh, make api-check в check, D-02,
  CR-0001); теги // spec: в ключевых тестах + scripts/trace.sh и
  doc/ai/index/TRACE.txt (trace-check); Makefile PRJ без /v3
  (CR-0002); IDEA, R/S/N/H, реестры. TD-009 передан в PLAN-0001.
- ПРОВЕРЕНО: make check (fmt/vet/test/api-check/trace-check), покрытие
  87.0%, make xlogscan.
- ДОКУМЕНТИРОВАНО: CHANGE-CONTROL (CR-0001/0002), DECISIONS D-02,
  SPEC-H §4, STATE, TECH-DEBT (открытого долга нет).


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- РЕШЕНО (Автор): модуль без суффикса версии - github.com/azorg/xlog
  ("просто import "github.com/azorg/xlog"" в cnet/cterm/legacy-project).
  Линия 1.x - только Go 1.27+; всё прежнее - 0.x.
- ПЕРЕПИСАНА ИСТОРИЯ (filter-branch, 89 коммитов): в go.mod убран суффикс
  /v2 и /v3, импорты github.com/azorg/xlog/vN -> без суффикса, VERSION.txt
  и заголовки CHANGELOG.md-ов перенумерованы по карте 0/1/2.x -> 0.x,
  3.x -> 1.x (v3.5.0 -> 1.5.0, v3.3.1 -> 1.3.1, v2.0.7 -> 0.20.7,
  v1.4.7 -> 0.14.7). Хеши коммитов изменились (бэкап: ~/work/xlog-backup.git).
- ТЕГИ: v1.x -> v0.1x.y, v2.x -> v0.2x.y, v0.x - без изменений, тег v3.4.0
  удалён; новая версия - v1.5.0 на текущем коммите.
- ВАЖНО (прокси): proxy.golang.org уже закэшировал старые v1.0.0..v1.4.7;
  кэш неизменяем, поэтому публиковать "v1.0.0" нельзя. В go.mod добавлен
  retract [v0.0.0, v1.4.7]: @latest выбирает v1.5.0, старое помечено как
  отозванное.
- ДОКУМЕНТАЦИЯ: SPEC 1.3/V1/19.6, AGENTS (модуль, Go 1.27, retract),
  README/README.txt/README подпакетов перегенерированы без /v3.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИЗМЕНЕНО (решение Автора): время по умолчанию - ЛОКАЛЬНОЕ, и это выражено
  самим полем. Config.TimeLocal заменён на Config.TimeUTC, RotateConfig.
  LocalTime - на RotateConfig.UTCTime (yaml time-utc / utc-time): пустой
  конфиг даёт локальное время в метке журнала и в именах ротируемых файлов.
  Env: LOG_TIME_UTC и LOG_ROTATE_UTC_TIME (вместо LOG_TIME_LOCAL/
  LOG_ROTATE_LOCAL_TIME); флаги: -log-time-utc, -log-rotate-utc-time.
  Внутри: handler.timeUTC = cfg.TimeUTC; lumberjack.LocalTime = !UTCTime.
- ТЕСТЫ: Test_NewHandler_TimeUTC_Mapping (инверсия не перепутана),
  Test_NewWriter_RotateUTCTime (маппинг в lumberjack), DefaultConfig
  проверяет TimeUTC=false/UTCTime=false; env/flags-тесты переведены на
  новые имена.
- ИСПРАВЛЕНО (попутно): в NewHandler условие "if true || ..." заменено на
  безусловную обёртку IdHandler с комментарием (поведение прежнее).
- ДОКУМЕНТАЦИЯ: SPEC C1/C2/C9/H9/W9/E2 и журнал решений 19.5,
  XLOG-JSON-FORMAT.md, xlog.env, doc.go, CODING-STANDARD (примеры ключей),
  README/README.txt подпакетов перегенерированы.
- СОВМЕСТИМОСТЬ: переименование полей несовместимо для v3, но выполнено до
  появления реальных потребителей модуля (cterm подключает v3.4.0, поля не
  использует); зафиксировано в SPEC 19.5.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ИСПРАВЛЕНО (документация, ревизия против кода): doc.go - примеры
  вызывали несуществующие GetLvl()/UpdateConf(), упоминали go1.20 и
  x/exp/slog, использовали старые типы RateLimitConf/RotateConf и поле
  Color (нет в Config); default.go - "вывод на stdout" (фактически
  stderr); config.go - "структура конфигурации Conf" (теперь Config),
  ratelimit.go - RateLimitConf; logx/doc.go - "Go 1.21+" (модуль 1.27);
  OVERVIEW.md - go1.21/flag.go; xlog.env - опечатка LOG_RATE_LIMT
  (переменная не читалась) и flush 3000 вместо 5000; SPEC.md - A8
  (SlogWithFields), C3 (Validate), W9 (каталоги); README/README.txt
  подпакетов перегенерированы.
- РЕШЕНО (Автор, 2026.12.01): Pipe - пустая строка означает stdout (как
  в стандартном log), а DefaultConfig() задаёт stderr; комментарий и
  документация приведены к этому.
- РЕШЕНО (Автор, 2026.12.01): время по умолчанию - ЛОКАЛЬНОЕ, единообразно
  для метки журнала и имён ротируемых файлов (TimeLocal=true,
  Rotate.LocalTime=true - уже так в DefaultConfig); исправлены
  комментарии Config.TimeLocal/Rotate.LocalTime, XLOG-JSON-FORMAT.md,
  SPEC C9/H9, примеры doc.go; xlog.env: LOG_TIME_LOCAL=yes,
  LOG_ROTATE_LOCAL_TIME=yes.
- ТЕСТЫ: Test_DefaultConfig_Values проверяет TimeLocal=true и
  Rotate.LocalTime=true.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ПУБЛИКАЦИЯ v3 (PLAN-0001): репозиторий github.com/azorg/xlog приведён к
  линии v3.3.1+ (Config/DefaultConfig/Validate, logx, stdlib uuid на
  go1.27, кодогенерация api_generated.go). Модуль - /v3, go 1.27;
  единственная внешняя зависимость - lumberjack. Импорты cssh/cnet
  заменены на github.com/azorg/xlog/v3.
- ДОБАВЛЕНО (crc16): пакет перенесён из internal/crc16 в корень (crc16/),
  doc.go с происхождением (порт sigurn/crc16, MIT); тесты алгоритмов
  (эталонные Check) восстановлены, покрытие 100 %.
- ДОБАВЛЕНО (документация): SPEC.md (требования A/L/C/E/H/W/R/K/G/V/Q/P/B/X),
  TODO.md (XL-0001..XL-0040), AGENTS.md, doc/CODING-STANDARD.md (ред. 1),
  doc/ai/ (README, plans/0001-0002 + PLANS-STATUS, bugs/README,
  audit/0001-0003 + findings/0001-0011, quality/README).
- ИСПРАВЛЕНО (находка 0001): Env больше не применяет пустые/пробельные
  значения LOG_* - контракт "не задано" соблюдён (lookupEnv).
- ИСПРАВЛЕНО (находка 0002): time-off имеет приоритет над time-format в
  Tinted-хендлере; Env не затирает TimeFormat при LOG_TIME=off.
- ИСПРАВЛЕНО (находка 0003): DEFAULT_RATE_LIMIT_FLUSH_PERIOD_MS приведён к
  5000 мс (как DefaultConfig и документация поля).
- ИСПРАВЛЕНО (находка 0004): ограничено число топиков RateLimiter
  (DEFAULT_RATE_LIMIT_MAX_TOPICS=10000); сверх лимита запись выводится
  без группировки, память не растёт.
- ИСПРАВЛЕНО (находка 0005, утечка секретов): NewMiddlewareNoPasswd без
  аргументов ничего не скрывал. Добавлен DefaultPasswdKeys
  (password/passwd/pwd/secret/token), сравнение ключей без учёта регистра.
- ИСПРАВЛЕНО (находка 0006): диагностика библиотеки идёт через публичный
  DiagWriter (по умолчанию os.Stderr), а не жёстко в os.Stderr.
- ИСПРАВЛЕНО (находка 0007): tint не обрезает значение на невалидном
  UTF-8 (замена на U+FFFD, хвост сохраняется).
- ИСПРАВЛЕНО (находка 0008): SetDefault(nil) игнорируется - Current()
  всегда рабочий.
- ИСПРАВЛЕНО (находка 0011): удалён мусорный файл logx/ctxfields.go_removed.
- ИЗМЕНЕНО (config.go): сняты устаревшие doc-теги полей Config (36 шт.) -
  описание осталось в комментариях; комментарии YAML генерируются
  средствами yconf у потребителей.
- ИЗМЕНЕНО (middleware.go): цепочка middleware собирается один раз в
  конструкторе (MiddlewareHandler), а не на каждую запись.
- ТЕСТЫ: regress_test.go (10 регрессов на находки), api_extra_test.go
  (14 тестов API: DefaultConfig, OriginalConfig, NewLog, NewStdHandler,
  FromSlog/Slog, NewNop, helpers, NewLineWriter, NewMultiWriter, IdHandler,
  NoPasswd, Sprint, Version). Покрытие: корень 92.7 %, logx 97.0 %,
  signal 97.2 %, crc16 100 %, итого 86.9 %.
- СБОРКА: Makefile - цель test печатает покрытие по пакетам и итоговое,
  пишет test-cover.html; добавлены test-race и cover; clean чистит
  logs/, log/, профили. .gitignore: logs/, log/, *.log, артефакты
  покрытия.
- ПРАВИЛО (маркеры): "// File:"/"// EOF:" - только в исходники; из всех
  документов маркеры EOF удалены (SPEC/TODO/doc/ai). Зафиксировано в
  AGENTS.md и doc/CODING-STANDARD.md.
- ПРИНЯТ РИСК (находка DEPT-0009): signal выполняет работу в init()
  (подписка, горутина, запись в stderr) - несовместимое изменение
  отложено до v4 (TODO XL-0017).
- ОТКРЫТО: xlogscan без тестов (находка 0010, XL-0018), fuzz (XL-0014),
  паритет env/flags (XL-0013), экранирование ANSI в color-режиме.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО (TD-062/TD-063): гигиена маркеров Go-файлов - маркер
  `// EOF:` приведён к концу файла с верным именем. Код и поведение не
  менялись. Файлы: cmd/xlogscan/doc.go, logx/generate.go.


## 2026.12.01 [Вт] (модель AI-ассистент, pi) <AI/pi>

- ДОКУМЕНТИРОВАНО (TD-062/TD-063): гигиена маркеров Go-файлов - маркер
  `// EOF:` добавлен (92 файла) или приведён к концу файла с верным
  именем (34 файла). Код и поведение не менялись. Файлы: generate.go,
  stringtobool.go.


## 2026.11.02 (ПН)

- ТЕСТЫ: добавлены unit-тесты всех уровней/глобальных функций,
  writers, env/flags, checksum (включая Verify), tint, handler,
  IdHandler, Fields и Middleware; покрытие 90.1%.


## 2026.10.24 [СБ] (модель deepseek-v4.1-flash, opencode)

- ДОБАВЛЕНО: yaml-теги (kebab-case) для всех полей Config,
  RateLimitConfig и RotateConfig - xlog.Config можно использовать как
  раздел logging в YAML-конфигурации приложений (csshd.yaml).
  JSON-теги не изменены.


## 2026.10.22 [ЧТ] (модель deepseek-v4.1-flash, opencode)

- ИСПРАВЛЕНО: test.sh переходит в каталог пакета, поэтому запускается
  из произвольного каталога.


## 2026.10.20 [ВТ] (модель deepseek-v4.1-flash, opencode)

- ИСПРАВЛЕНО (0040/F4): logWriter.Write возвращает ошибку handler'а
  (io.Writer-контракт); в middleware ошибки дополнительных журналов
  игнорируются явно с комментарием.


## 2026.10.16 [ПТ] (модель deepseek-v4.1-flash, opencode)

- ИСПРАВЛЕНО: signal/signal_windows.go импортировал устаревший путь
  устаревший путь пакета xlog (модуль называется cssh) - Windows-сборка
  cmd/cssh падала. Заменено на "cssh/pkg/xlog".


## 2026.10.03 (СБ)

- МИГРАЦИЯ (doc/ai/14): checksum.go, idhandler.go и cmd/xlogscan/scan.go
  переведены с github.com/google/uuid на стандартный uuid (go1.27).
- uuid.Nil (переменная) -> uuid.Nil() (функция) в 5 местах.
- idhandler.go: удалён мёртвый fallback "logId = uuid.UUID{}" на случай
  ошибки генерации - в std NewV7 ошибку не возвращает. Идентификатор
  каждой записи журнала генерируется так же, CRC/checksum не изменились
  (сравнение с uuid.Nil() даёт тот же результат, что с nil-константой).

## 2026-12-19 [Пт] (модель AI-ассистент, pi) <AI/pi>

 * ВНЕДРЕНЫ результаты RS-0018 (ai-rnd): safety/security,
   Go-профиль, class-sweep/валидация, RG-01/RG-02, контрольный проход
   классификации; обновлены `doc/SPEC/SPEC-F-security.md`,
`checklists/secure-development.md`, `templates/bug.md;
   добавлены скилы `.agents/skills/safe-go/SKILL.md` и
   `.agents/skills/security-audit/SKILL.md`. Код и контракты не менялись.
 * ПРОВЕРЕНО: гейты проекта (docs/links/secdev/process-check) — см. STATE.

## 2026-12-19 [Пт] (модель AI-ассистент, pi) <AI/pi>

 * ВОЛНА 1 PLAN-0009: в `scripts/safe-go-scan.py` добавлен детектор
   безопасного Go (10 правил RS-0018), цель `make safe-go-scan`
   включена в `process-check`; храповик ошибок —
   `doc/ai/quality/SAFE-GO-BASELINE.tsv` (текущие значения зафиксированы,
   рост запрещён). Код и контракты не менялись.
 * ПРОВЕРЕНО: `make safe-go-scan` и гейты проекта.

## 2026-12-19 [Пт] (модель AI-ассистент, pi) <AI/pi>

 * ЗАКРЫТЫ ОСТАТКИ RS-0018: `SAFE-GO-BASELINE.tsv` — 0 ошибок
   (снимок снижен до нуля); `make safe-go-scan` — PASS. Детекторы
   D-001/D-006/D-014/D-020/D-022 уточнены (warn/контекст/исключения
   с причиной); @latest запинены; D-011/D-018 добавлены.
