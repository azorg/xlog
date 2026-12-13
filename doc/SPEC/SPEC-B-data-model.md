# xlog — СПЕЦИФИКАЦИЯ: ДАННЫЕ И СОСТОЯНИЕ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-B-data-model.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (pi) | Статус: действует |

Ссылки: SPEC §2, §6, §11

## 1. Основные сущности

```
    Config      level, pipe, file, file-mode, format, go-id, id-on,
                sum-on, sum-full, sum-chain, sum-alone, time-*, src*,
                color-off, level-off, prefix, add-key/value, rate-limit,
                rotate (см. SPEC C1-C10).
    Logger      *slog.Logger + Level *slog.LevelVar + Writer Writer.
    Handler     slog.Handler: Text/JSON/Tint + middleware-обёртки.
    Writer      канал/файл/ротация/мульти/кастомный io.Writer.
    Record      время, уровень, сообщение, атрибуты, source, logId, КС.
    RateLimit   max-num, interval-ms, flush-period-ms; группировка.
    ID/КС       UUIDv7 (stdlib) + CRC16 в младших битах (logId/logSum).
```

## 2. Состояние

Глобальные логгеры (log/slog) и current xlog; SetDefault/SetCurrent потокобезопасны, восстанавливаются тестами через t.Cleanup. Уровень - LevelVar, виден производным логгерам. Writer хранит файл/ротацию; закрытие идемпотентно.

## 3. Инварианты

B1. Config не валидируется скрыто: Normalize при создании логгера. B2. «Не задано» и «явно отключено» различаются (пусто vs 0/off/false). B3. logId монотонен по времени; КС не меняет формат между версиями. B4. nil-аргументы и пустые значения не паникуют (Helpers). B5. Глобальное состояние не течёт между тестами (Cleanup).

## 4. Проверки

api_cover_test, api_extra_test, config_cover_test, level_test, checksum_cover_test, checksum_verify_test, fields_middleware_test.
