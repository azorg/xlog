# xlog — СПЕЦИФИКАЦИЯ: ИНТЕРФЕЙСЫ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-D-interfaces.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (pi) | Статус: действует |

Ссылки: SPEC §4 (A1-A16), §6 (C1-C10), §7 (E), §8 (H)

Контракт: SPEC-contracts.snapshot (генерируется; гейт make api-check)

## 1. Публичный API (ядро)

New, NewWithWriter, NewEx, NewLog, Setup, SetupLog, SetupLogWithWriter, Current, SetDefault, SetCurrent, Default, NewNop, FromSlog, Slog, Version; уровневые методы и функции (A9), Fatal*/Panic* (A10), With*/WithFields (A11), Helpers (A12), Sprint (A13), ParseLevel* (A14).

## 2. Конфигурация

Config (C1), DefaultConfig (C2), Normalize (C3), приоритет источников (C4), «не задано/отключено» (C5), форматы (C6), теги yaml/json (C7), пути (C8), время (C9), source (C10). Изменение полей - только по CR и с обновлением снимка.

## 3. Переменные и флаги

LOG_* и -log-*: приоритет, пустые значения, отключение; не влиять на чужие флаги; ошибки разбора - диагностика, не паника.

## 4. Ошибки и коды

Ошибки настройки не фатальны, но журналируются; ErrUnsupported для недоступных возможностей; xlogscan - код 0/1/2 и понятный вывод.

## 5. Совместимость

SemVer; линия 1.x требует Go 1.27; старые версии отозваны; обратная совместимость API/формата - правило, breaking - по D-*.
