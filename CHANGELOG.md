# CHANGELOG — журнал выпусков (xlog)

Журнал Автора/для потребителя (Keep a Changelog); агент пишет по указанию или генератором. До 2026-12-13 файл назывался `CHANGELOG.md`; записи и порядок не менялись.


## 2026.12.01 (ВТ) 1.5.0

- обновлен проект на github
- по умолчанию время Local, а не UTC


## 2026.10.17 1.3.1

- доработка тестов (ai)


## 2026.10.03 1.3.0

- решено, что с выходом go1.27 можно избавиться от пакета google/uuid


## 2026.09.06

- добавлен lineWriter (см. NewLineWriter)
- теперь при выдаче журана в pipe (не файл) символ "\n" автоматически
  заменяется на "\r\n"


## 2026.07.30

- мелкие правки: К структуре Config добавлен метод Getenv


## 2026.07.16

- добавлена функция DefaultConfig


## 2026.06.23-26 1.2.1

- в API добавлен метод и функция WithLogValuer


## 2026.05.18 1.1.1

- мелкий рефакторинг
- добавил version.go


## 2026.05.04 1.1.0

- оптимизация сигнатур Level/TintLevel/ParseLevel..
- исправление кртитических ошибок в writer.go (NewWriter)
- исправлен ratelimit.go (обработка нулевой и отрицательной задержки)
- для мульти-writerов добавлен таки возврат ошибок
- добавлен FatalFunc
- исправлен ansi.go
- исправлен flag.go (SumFull)
- исправлен multiwriter.go
- исправлен idhandler...
- много критических исправлений!
- доводка грязного кода в checksum.go


## 2026.05.03 1.0.0

- решено отрефакторить опять...
- добавлена кодогенерация, небольшая уницикация с пакетом logx


## 2026.05.01 0.23.0

- Opt -> Flags и т.п.


## 2026.04.30 0.22.2

- os.Getenv() заменён на os.LookupEnv()


## 2026.04.28 0.22.1

- закоментировал методы Debug/Info/Warn/Error - встраивание это позволяет


## 2026.04.27 0.22.0

- РЕШЕНО:
  1. Структура конфигурации именуется как Config (как tls.Config), а не как Conf.
  2. Имя переменной с конфигуркцией - cfg, а не conf.
  3. Метод возвращающий структуру конфигурации по умолчанию - DefaultConfig()
  4. Метод струткруы *Config для валидации и коррекции - Validate() error
  5. Метод для загрузки флагов (Opt) в конфигурацию логгера - UpdateConfig()


## 2026.04.20 0.21.0

- добавлен уровень логирования "all"


## 2025.12.03 0.20.9

- в функцию Sprint внесены правки, чтоб выводился только первый токен до ","
  JSON тега (для того, чтобы в журнале не было omitempty)


## 2025.12.03 0.20.8

- добавлена расширенная функция NewOptSet (flag.go)
- добавлена bool опция -log-source и переменная окружения LOG_SOURCE
- добавлен shortcuts.go из clog


## 2025.11.20 0.20.7

- борьба с гонками в TintHandler
  (исправлено, не правильно использовался sync.Pool)


## 2025.10.18 0.20.5

- для того, чтобы к примеру net.TCPAddr выводился с помощью метода String()
  стандартной библиотеки, а не выводился как структура в TintHandler
  поправил код Sprint() опять (см. интерфейс Stringer и его использование)


## 2025.10.12 0.20.4

- небольшой рефакторинг кода RateLimiter'а
- добавлен параметр FlushPeriodMs в RateLimitConf
- для диагностики добавлены атрибуты delayed и flushed в дополнении к
  repeated
- в RateLimiter встроена "ленивая" горутина для своевременного сброса сообщений в журнал
- добавил переменную окружения LOG_RATE_LIMIT_FLUSH_PERIOD_MS
- добавил флаг -log-rate-limit-flush-period-ms


## 2025.09.07: 0.20.0

- big update/upgrade (перенос идей из проприетарного пакета clog)
- add signal subpackage
- по умолчанию установлен формат "tinted"


## 2025.02.13: 0.14.6

- add LOG_PIPE env variable


## 2025.01.06: 0.14.4

- fix bug with levelKey (panic: interface conversion)


## 2025.01.03: 0.14.3

- update Makefile
- fix GetFuncName()
- add CropFuncName()


## 2024.12.21: 0.14.2

- change Logger.Leveler from interface to pointer
- add NewWriter() method to *xlog.Logger
  - remove method Write() from *xlog.Logger
- some fixed


## 2024.12.21: 0.14.0

- add pipe (stdout/stderr) + file output
- add null log writer
- rename Rotator to Writer (rotator.go to writer.go)


## 2024.12.21: 0.13.4

- add -lonlevel option
- fix bugs in "flag.go"


## 2024.12.21: 0.13.3

- set correct directory/file mode
- update Logger struct
- add Rotable() method to Rotator intrerface
- NoExt set by default
- add NewEx/NewCustom, SetupLogEx/SetupLogCustom
- update "doc.go"


## 2024.12.20: 0.13.0

- add log rotation by https://github.com/natefinch/lumberjack
  (import "gopkg.in/natefinch/lumberjack.v2")
- add "rotator.go"
- test/debug log rotation
- update/fix env.go


## 2024.12.19: 0.12.0

- remove ".go" from source file name by NoExt option
- add SrcFunc option (add functions name to log)


## 2024.10.10: 0.11.5

- add "DateTime*" time format to "time.go"


## 2024.10.08: 0.11.3-go1.20

- fix bug with copy noLevel for With()


## 2024.10.05: 0.11.2-go1.20

- build for legacy go1.20


## 2024.10.02: 0.11.0

- add Tint::Format() method


## 2024.05.17: 0.10.1

- add -lfile option


## 2024.03.01: 0.10.0

- change xlog.Xlog то xlog.Logger (more traditional name)


## 2024.02.05:

- add TimeFormat and etc ("time.go")


## 2024.02.04:

- fix "flag.go"
- fix (may be) Tint time zero align bug


## 2024.02.02-03:

- add "env.go", "xlog.env" for example


## 2024.01.22:

- add vet target to Makefile


## 2024.01.20:

- update docs
- try go-1.21.6
- add Xlog.With()
- add Xlog.WithAttrs()
- add Xlog.WithGroup()
- fix bug in TintHandler (copy sourceLong)
- add zeros to time in TintHandler


## 2024.01.19:

- add SetLevel()/GetLevel()/GetLvl()/SetLvl() methods
  and function to change log level in runtime


## 2023.12.15:

- parse `-log` optiona (Lvl is string now) as numeric too:
  -12:flood, -8:trace, -4:debug: 0:info,
  2:notice, 4:warn, 8:error, 12:critical,
  16:fatal,  18:panic, 20:silent)
- add yet another "critical" level
- add "interface.go" as doc


## 2023.12.12:

- add Write() method to Xlog (~io.Writer)
- add NewLog() method to Xlog


## 2023.12.06:

- add `-lpkg` option (Src + SrcLong)


## 2023.12.02:

- fix colors for Astra Linux fly-term
- add FLOOD level


## 2023.11.26:

- update "xlog_test.go"
- update "README.md"


## 2023.11.25:

- check TimeUS in ReplaceAttr() for Text/JSON handler
- pull to github


## 2023.11.24:

- add "flag.go"


## 2023.11.22-23:

- add "buffer.go" from "github.com/lmittmann/tint" sources
- add "tint.go" based on "github.com/lmittmann/tint" sources (experimental)
- update "level.go" (xlog.Level implements slog.Lever intrerface now)
- add "color.go"
- add Current() and Slog() functions to "xlog.go"


## 2023.11.17:

- deleted some functions like SLog(), SInfo() SDebugf() etc
- deleted "sugar.go"
- update "level.go"


## 2023.11.12:

- add "silent" log level


## 2023.11.11:

- first version based on old sources (log.go)
