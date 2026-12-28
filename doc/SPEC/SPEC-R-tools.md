# xlog — СПЕЦИФИКАЦИЯ: ИНСТРУМЕНТЫ

| Поле | Значение |
|---|---|
| doc/SPEC/SPEC-R-tools.md | Дата: 2026.12.12 |
| Автор: AI-ассистент (pi) | Статус: действует (v0.1) |

Область: внешние утилиты сборки, тестов, документации; версии -

снимок на дату

## 1. Правила

1.1. Любая внешняя утилита, от которой зависит результат, указывается здесь; скрытая зависимость - дефект сборки.

1.2. Для каждой: назначение, минимум, обязательность, проверка, поведение при отсутствии (FAIL/SKIP), альтернатива.

1.3. Текущая среда разработки - Linux; Windows допускается как будущая инструментальная среда (WSL/Git Bash), другие ОС - цели библиотеки, не среда.

## 2. Базовая среда (всегда)

| Утилита | Мин. | Обяз. | Проверка | При отсутствии |
|---|---|---|---|---|
| bash | 4.4 | да | bash --version | FAIL |
| git | 2.30 | да | git --version | FAIL |
| make | 4.3 | да | make --version | FAIL |
| go | 1.27 | да | go version | FAIL |
| go tool cover | с Go | да | go tool cover -h | FAIL (make test) |
| godocmd | ai-rnd | да | `make readme-check` | FAIL (make doc) |
| golangci-lint | 1.60 | optional | golangci-lint --version | SKIP |
| staticcheck | 0.5 | optional | staticcheck -version | SKIP |

## 3. Проверки

```
    make all        fmt + generate + simplify + vet + doc + xlogscan
    make readme     README.md (godocmd) + README.txt (go doc -all)
    make readme-check  гейт свежести README; входит в make check
    make test       go test ./... + покрытие + html
    make test-race  go test -race ./...
    make cover      покрытие по готовому профилю
    test.sh         прогон с xlog.env и проверкой живого вывода
```

## 4. Документация

README.txt — `go doc -all`; README.md — ai-rnd/tools/godocmd.
Оба генерируются из Go-документации, а не из IDEA или SPEC; руками их
не правят. Исключения задаёт `godocmd.conf`. Свежесть обоих файлов
проверяет `make readme-check` (входит в `make check`). Корневой `doc.go`
при изменении сверяется по смыслу с IDEA §3.3 и SPEC. `make
presentation-check` проверяет отметку ревью `doc-go-sha256`; она не
заменяет смысловую сверку.

IDEA и FEATURES: `make idea-pdf features-pdf` вызывает генератор
ai-rnd с явным корнем xlog. Для сборки нужны Python 3, Pandoc и
PDF-движок (предпочтительно WeasyPrint); для `make presentation-check`
нужен `pdftotext`. Версия обоих документов сверяется с `VERSION.txt`.

Для новых процессных целей в `process-check` проверена ревизия ai-rnd
`9b812e3` (MIT); путь к комплекту задаёт `AI_RND`. Инструменты обязательны
для полного гейта, но не для сборки библиотеки.

## 5. Зависимости

Единственная внешняя - gopkg.in/natefinch/lumberjack.v2 (v2.2.1). Внутренний crc16 - MIT. Новые зависимости - только по решению Автора, с оценкой лицензии и цепочки поставки.

## 6. Обновление

6.1. Новая утилита -> строка здесь + проверка в Makefile.

6.2. Мажорное обновление -> совместимость + AGENT-LOG.md.

6.3. Удаление -> DEPRECATED, дата, замена.
