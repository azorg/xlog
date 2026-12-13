# xlog — СПЕЦИФИКАЦИЯ: АРХИТЕКТУРА

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-A-architecture.txt | Дата: 2026.12.12 |
| Автор: AI-ассистент (pi) | Статус: действует |

Ссылки: SPEC §1, §3; IDEA.md

## 1. Компоненты

```
    xlog        конфигурация, уровни, хендлеры, writer'ы, ротация,
                middleware, rate limiter, идентификаторы, контрольные суммы;
    logx        прикладной фасад над slog: sugar-методы, Fields, глобальные
                функции; не зависит от внутренностей xlog;
    signal      мост сигналов ОС в каналы с журналированием;
    xlogscan    утилита проверки контрольных сумм журнала;
    crc16       внутренняя копия CRC-16 (MIT), API совместим с источником.
```

## 2. Направления зависимостей

```
    xlog    -> log/slog, io, os, flag, lumberjack, crc16, stdlib uuid;
    logx    -> log/slog (только);
    signal  -> xlog;
    xlogscan-> xlog.
```

Запрещено: cgo, сеть, unsafe, глобальные побочные эффекты при импорте, зависимость xlog от logx, циклические импорты.

## 3. Жизненный цикл

Config -> New/NewWithWriter/NewEx -> Logger -> Handler -> Writer. Глобальные: Setup/SetupLog/SetDefault/SetCurrent; Current/Default никогда не nil. Fatal* -> FatalFunc; Panic* -> panic. Изменение уровня: LevelVar/SetLevel; ротация: Writer.Rotate.

## 4. Границы

xlog не собирает и не отправляет журналы по сети, не шифрует и не подписывает записи, не заменяет slog и не хранит конфигурацию приложения. Это библиотека, а не сервис.

## 5. Проверки

make arch (нет), make check (fmt/vet/test/api), -race, покрытие; запреты §2 проверяются ревью и тестами api_cover/api_extra.
