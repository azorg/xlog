# xlog — СПЕЦИФИКАЦИЯ: ДОМЕННЫЕ ПРАВИЛА

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-C-domain-rules.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (pi) | Статус: действует |

Ссылки: SPEC §4-§12 (A/L/C/H/W/R/K/G)

## 1. Уровни

all(-20), flood(-12), trace(-8), debug(-4), info(0), notice(2), warn(4), error(8), crit(10), alert(12), emerg(14), fatal(16), panic(18), silent(20). Фильтрация до форматирования; LevelVar динамический; LevelOff скрывает метку, не фильтр.

## 2. Разбор уровня

Имя (регистр не важен) или число; смещение ±N; пустая строка - info; неизвестное - ошибка (ParseLevel) или default (ParseLevelOr); мусор не паникует.

## 3. Форматы

json|prod, logfmt|text|slog, tint|tinted|human, default|std; неизвестный - ошибка/умолчание с предупреждением. Tint: цвет, фиксированная ширина метки, ColorOff без ANSI.

## 4. Источники и время

DefaultConfig < Env(LOG_*) < flags(-log-*) < явная правка Config; каждый источник перекрывает только заданное. Время по умолчанию локальное; time-utc=true -> UTC; time-format/ time-micro; ротация local-time независимо.

## 5. Писатели и ротация

pipe (stderr/stdout), file (0600/0640), rotate (max-size/age/backups/ compress), MultiWriter. Ошибка writer'а не роняет приложение; двойное закрытие безопасно.

## 6. Идентификаторы и КС

UUIDv7 + CRC16; sum-on/full/chain/alone; КС обнаруживает случайные искажения/потери, не аутентифицирует. Формат стабилен (K7).

## 7. Middleware и rate limit

Порядок применения фиксирован; паника в хуке не ломает логгер; RateLimiter группирует и не теряет сообщения при Close.

## 8. Проверки

level_test, handler_extra_test, checksum_*, fields_middleware_test, api_extra_test; бенчмарки с ReportAllocs.
