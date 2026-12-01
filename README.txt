package xlog // import "github.com/azorg/xlog"

xlog - пакет реализует средства настройки *slog.Logger из стандартного пакета
"log/slog".

Пакет предоставляет возможности настройки логгера на основе структуры
конфигурации Config. Имеется возможность управления уровнем логирования в
процессе выполнения программы. Встроена поддержка ротации файлов журналов.
Имеется возможность одновременно вывода журналов в канал (stdout/stderr), в
файл и в кастомный io.Writer при необходимости. Добавлены дополнительные уровни
логирования и для них установлены метки (trace/notice/crit и т.п.). Имеется
возможность выбора нескольких хендлеров (Text/JSON). Есть опции управления видом
журнала (в т.ч. форматом) метки времени. Имеется возможность встраивания т.н.
middleware для реализации различных "хуков", "фильтров".

Есть возможность дополнения каждого сообщения в журнале специальным UUID
идентификатором содержащем монотонное время и контрольную сумму.

Пакет "log/slog" входит в стандартную поставку Go с версии 1.21; сам xlog
требует Go 1.27+ (часть файлов помечена `//go:build go1.27`), а зависимость от
google/uuid заменена стандартным пакетом "uuid".

Для реализации ротации файлов журналов используется пакет
"gopkg.in/natefinch/lumberjack.v2".

Заложены "мостики" единообразного поведения стандартного (legacy) логгера из
стандартного пакета "log" при работе через настроенный логгер slog.

В ряде случаев из всего пакета может быть полезна только одна функция Setup(),
которая на основе структуры конфигурации может настроить нужное поведение
глобального стандартного Go логгера "log" и структурного логгера "slog".

Для настройки логгера в перую очередь нужно обратить внимание на фабрику New(),
которая на основе заданной структуры конфигурации возвращает указатель на
структуру *Logger, которая в свою очередь содержит указатель *slog.Logger,
переменную slog.LevelVar и интерфейс Writer. Последние два поля могут
использоваться для изменения уровня логирования во время выполнения программы и
принудительной ротации логов соответственно.

Для создания логгеров с направлением журнала в заданный io.Writer может
использоваться фабрика NewWithWriter() или NewEx().

# Об архитектуре slog и xlog

Пакет slog предлагает "фронтенд" в виде структуры slog.Logger и ее методов
для формирования записей журнала и "бэкенд" в виде реализаций интерфейса
slog.Handler, который производит упаковку и отправку записей в заданный
io.Writer интерфейс. "Из коробки" slog предлагает несколько Handler'ов (хендлер
по умолчанию, slog.TextHandler и slog.JSONHandler).

Пакет xlog реализует расширение "фронтенда" в виде структуры xlog.Logger и её
методов. Реализованы дополнительные "сахарные" методы вроде Trace или Debugf.
В тоже время может использоваться "канонический фронтенд" slog и использование
"сахарных" методов не обязательно.

Пакет xlog обеспечивает гибкую настройку handler'ов с требуемыми обертками
и Middleware. Кроме форматов стандартного, Text и JSON handler'а возможно
использование "человеческого" хендлера с простым текстовым выводом (TintHandler)
в т.ч. с ANSI подкраской вывода.

Дополнительно API xlog позволяет направлять журнал сразу по нескольким
направлениям (например в канал stderr и в заданный файл с ротацией).
Для подробностей см. интерфейс Writer и функции его формирования. Имеется
возможность отправки данных журнала по произвольному числу направлений (см.
MultiWriter).

Как при создании Handler'ов, так и при создании Logger'а может быть задана
цепочка Middleware, которая позволяет оборачивать функцию Handle используемого
Handler'а.

# Сценарий простейшего использования глобальных log/slog логгеров

    // Заполнить структуру конфигурации
    cfg := xlog.Config{
      Level: "info",
    }

    // Обогатить структуру конфигурации переменными окружения
    xlog.Env(&cfg)

    // Настроить все глобальные логгеры однотипно
    xlog.Setup(cfg)

    // Обновить уровень логирования глобального логгера
    xlog.SetLevel(slog.LevelDebug)

    // Использовать глобальные логгеры log/slog
    slog.Debug("debug message", "value", 42)
    slog.Info("simple slog", "logLevel", xlog.GetLevel())
    slog.Error("error", "err", errors.New("some error"))
    log.Print("legacy logger")

# Сценарий использования xlog с обработкой переменных окружения и опций командной
строки

    logFlags := xlog.NewFlags()  // создать набор опций (*xlog.Flags)
    logCfg := xlog.Config{}      // подготовить структуру конфигурации логгера
    flag.Parse()                 // обогатить logFlags из опций командной строки
    logFlags.UpdateConfig(&logCfg) // обогатить logCfg опциями командной строки

    log := xlog.New(logCfg) // создать логгер (*xlog.Logger)
    logger := log.Logger    // получить указатель на *slog.Logger

    log.Notice("Привет, XLog", "version", "1.0.0")
    mylog := log.With("app", "helloworld")
    mylog.Info("application started")

    userLoginInfo := xlog.Fields{
      "user_id":   123,
      "ip":        "192.168.0.1",
      "timestamp": time.Now(),
    }

    mylog.Debug("user login", "userLoginInfo", userLoginInfo)

# Преобразование xlog.Logger в slog.Logger и обратно

X-logger (`*xlog.Logger`) может быть преобразован в `*slog.Logger` с помощью
метода Slog() или просто доступа к полю Logger.

Обратное преобразование тоже возможно с помощью функции FromSlog(). При этом
для логгера будут доступны "сахарные" методы типа Debugf(), Notice(), Log(),
но изменить уровень логирования "на лету" с помощью Leveler'а или вызвать
принудительную ротацию уже не получится.

# Перенаправление журналов в произвольные каналы

Функции-фабрики NewWithWriter() и NewEx() позволяют создавать логгеры,
вывод которых будет перенаправлен в заданный интерфейс io.Writer, что позволит
например отправлять журналы через какие-либо сокеты и FIFO, syslog.

# Интерфейс Writer

С помощью фабрики NewWriter может быть создан интерфейс Writer, который
используется при вызове функции NewEx(). В зависимости от аргументов в пакете
реализовано 12 возможных вариантов реализации интерфейса Writer. Вывод журнала
может производиться по нескольким направлениям:

 1. Канал/pipe (stdout/stderr)
 2. Файл журнала с ротацией или без
 3. Кастомный io.Writer заданный пользователем.

# Middleware

Имеется тип Middleware и тип методов MiddlewareFunc для их построения.
Middleware позволяет "оборачивать" (в т.ч. цепочками) методы Handle()
интерфейса slog.Handler. Middleware позволяет реализовывать "хуки/обёртки"
для дополнительного управления журналированием. В частности middleware могут
позволить записи журналов с определенным свойствами направлять особым путем.
С использованием Middleware реализовано обогащение журналов дополнительными
атрибутами (goroutine, logId, logSum). Данный middleware добавляется в конец
цепочки.

# Режим "Multi handler"

С использованием Middleware можно создать логгер, который к примеру будет
писать журнал в файл в формате JSON и на стандартный вывод в текстовом формате
одновременно. Для достижения данной возможности может использоваться middleware,
создаваемая с помощью функции NewMiddlewareMulti().

Ниже приведен пример соответствующего программного кода. В примере для журнала
выводимого на stdout и в файл используются различные опции конфигурации.

    // Настройки журнала для вывода в JSON файл с ротацией
    cfg := xlog.Config{
      Level:     "debug",
      File:      "logs/itcagent.log",
      FileMode:  "0640",
      Format:    "json", // JSON handler
      GoId:      true,
      IdOn:      true,
      SumOn:     true,
      SumFull:   true,
      SumAlone:  false,
      TimeUTC:   false, // локальное время (по умолчанию)
      Src:       true,
      SrcPkg:    true,
      SrcFunc:   true,
      SrcFields: &xlog.Fields{
        "id":   "xservice", // идентификатор сервиса
        "host": "xservice.example.com",
      },
      RateLimit: xlog.RateLimitConfig{
        Disable:       false, // не отключать Rate Limiter
        MaxNum:        100,   // максимальное число однотипных сообщений [шт]
        IntervalMs:    1000,  // за заданный период времени [мс]
    		FlushPeriodMs: 5000,  // период сброса задержанных сообщений [мс]
       },
      Rotate: xlog.RotateConfig{
        Enable:     true,
        MaxSize:    5,     // MB
        MaxAge:     7,     // days
        MaxBackups: 100,   // number
        TimeUTC:    false, // локальное время (по умолчанию)
        Compress:   true,
      },
    }

    // Создать логгер (хендлер) для вывода в файл
    log := xlog.New(cfg)

    // Настройки "человеческого" журнала для вывода на stdout
    cfg = xlog.Config{
      Level:      "trace",
      Pipe:       "stdout",
      Format:     "tint", // tinted handler
      GoId:       false,
      IdOn:       true,
      SumOn:      true,
      TimeUTC:    false,   // локальное время (по умолчанию)
      TimeFormat: "space", // 2006-01-02_15.04.05.999999999
      Src:        true,
      SrcPkg:     false,
      SrcFunc:    false,
      ColorOff:   false, // цвет включён
    }

    // Создать "Multi Handler" логгер (stdout/text + file/JSON)
    log = xlog.New(cfg, xlog.NewMiddlewareMulti(log))

    log.Debug("Hello, Multi Handler!", "cnt", 1) // попадет в JSON файл и на stdout
    log.Trace("Hello, Multi Handler!", "cnt", 2) // попадет только на stdout
    log.Flood("Hello, Multi Handler!", "cnt", 3) // будет пропущено

# Fields, FieldsProvider

Имеется простой биндинг для наполнения записей журнала из карты ключ/значение.
Это исключительно косметическая возможность. Утилита go fmt хорошо форматирует
литералы для карт, что благотворно влияет на читаемость программного кода.
Имеются функции и методы логгера WithFields, которые аналогичны методам With и
WithAttrs, но должны получать на вход интерфейсы FieldsProvider.

Пример использование Fields:

    xlog.Error(
      "error with fields (Args)",
      "err", errors.New("error"),
      slog.Group(
        "header",
        xlog.Fields{
          "type": "magic",
          "size": 16384,
        }.Args()...))

    log := xlog.WithAttrs(xlog.Fields{
      "application": "testAplication",
      "version":     "1.2.3",
    }.Attrs())

    log.Notice("notice with fields (Args)", "someFlag", true)

    log.Debug(
      "debug with fields",
      xlog.Fields{
       "superValue": 123,
       "now":        time.Now(),
       "str":        "some string",
       "pi":         3.1415926,
      }.Args()...)

    logXY := log.WithFields(xlog.Fields{
    	"x": 1,
    	"y": 2,
    })

    logXY.Debug("vector", "z", 3)

# Утилита xlogscan

Утилита предназначена для проверки целостности файлов журналов в JSON формате с
помощью сверки контрольных сумм (logSum или logId).

Утилита основана на работе функции ChecksumVerify(), которая возвращает
структуру типа ChecksumRes по результатам обработки каждой записи. Каждая
запись должна быть обработана JSON декодером перед передачей на вход функции
ChecksumVerify.

     # Исходные файлы пакета

    	ansi.go          - ANSI-последовательности для TintHandler
    	api.go           - API: With*, Log, LogAttrs, Logf, ...
    	api_generated.go - Сгенерированные методы и функции уровней
    	buffer.go        - Пул буферов форматирования
    	checksum.go      - Контрольные суммы записей (CRC16, UUID)
    	config.go        - Структура Config и подконфигурации
    	defaults.go      - DefaultConfig()
    	doc.go           - Документация пакета (godoc)
    	env.go           - Переменные окружения LOG_* (Env/Getenv)
    	errors.go        - Sentinel-ошибки и DiagWriter
    	fields.go        - Тип Fields, преобразования, LogValue
    	flags.go         - Флаги -log-* (Flags/UpdateConfig)
    	generate.go      - Кодогенератор для api_generated.go
    	handler.go       - NewHandler(), выбор формата
    	helpers.go       - Хелперы: Err, String, Int, Bool
    	idhandler.go     - Обёртка: goroutine, logId, logSum
    	internal.go      - Внутренние обёртки: logs, logf, logAttrs
    	level.go         - Тип Level, ParseLevel(), константы уровней
    	logger.go        - Тип Logger (встраивание *slog.Logger)
    	middleware.go    - Middleware и готовые обёртки
    	new.go           - Фабрики New/NewEx/NewWithWriter/NewLog
    	nop.go           - NewNop() для тестов и отключения журнала
    	ratelimit.go     - RateLimiter (группировка повторов)
    	setup.go         - Setup/SetupLog для глобальных логгеров
    	tint.go          - TintHandler (человекочитаемый формат)
    	time.go          - Форматы времени
    	writer.go        - Writer'ы: канал/файл/ротация/MultiWriter
    	logx/            - Лёгкий фасад над slog
    	signal/          - Мост сигналов ОС в каналы
    	cmd/xlogscan/    - Утилита проверки контрольных сумм

# С чего начать?

 1. Ознакомьтесь со структурой конфигурации Config
 2. Ознакомьтесь со структурой Logger
 3. Ознакомьтесь с интерфейсом Writer
 4. Ознакомьтесь с конструкторами для структуры Logger
 5. Ознакомьтесь с методами структуры Logger
 6. Ознакомиться с устройством Middleware
 7. Ознакомиться с устройством Rate Limiter'а

В пакете есть функции глобального логгера эквивалентные методам структуры Logger
(например Infof() или Fatal())

CONSTANTS

const (
	// Метка времени в JSON/text журнале
	TimeKey = "time"
	// Метка уровня в JSON/text журнале
	LevelKey = "level"
	// Метка сообщения JSON/logfmt журнале
	MsgKey = "msg"
	// Метка исходных текстов в JSON журнале
	SourceKey = "source"
)
const (
	// Права доступа к файлу журнала по умолчанию
	// (при пустой строке конфигурации)
	FileModeDefault = 0640
	// Права доступа к файлу журнала в случае ошибки в строке конфигурации
	FileModeOnError = 0600 // разрешить чтение/запись только владельцу
	// Максимальный размер файла журнала в мегабайтах до его ротации по
	// умолчанию, если MaxSize=0
	RotateMaxSize = 10 // 10 мегабайт
	// Использовать JSON теги структур для форматированного их вывода
	// в журнал (только для TintHandler и для функции Sprint())
	UseJSONTags = true
)
const (
	// Формат журнала JSON, эксплуатируется slog.JSONHandler
	LogFormatJSON = "json"
	LogFormatProd = "prod"
	// Формат журнала Logfmt, эксплуатируется slog.TextHandler
	LogFormatText   = "text"
	LogFormatSlog   = "slog"
	LogFormatLogfmt = "logfmt"
	// Формат журнала HumanText, эксплуатируется кастомный TintHandler
	LogFormatTint   = "tint"
	LogFormatTinted = "tinted"
	LogFormatHuman  = "human"
	// Формат журнала, предоставляемый библиотекой Go по умолчанию
	LogFormatStd     = "std"
	LogFormatDefault = "default"
)
    Форматы журнала (4 типа)

const (
	// Ключ идентификации горутины (если GoId=true)
	GoKey = "goroutine"
	// Ключ UUID идентификатора записи в журнале (если LogId=true)
	IdKey = "logId"
	// Ключ контрольной суммы в журнале (если SumAlone=true)
	SumKey = "logSum"
)
    Дополнительные атрибуты для каждой записи в журнале, добавляемые с помощью
    IdHandler

const (
	LevelAll    = slog.Level(-20) // ALL    (-20) [включить все сообщения]
	LevelFlood  = slog.Level(-12) // FLOOD  (-12) [избыточные отладочные сообщения]
	LevelTrace  = slog.Level(-8)  // TRACE  (-8)  [подробная трассировка]
	LevelDebug  = slog.LevelDebug // DEBUG  (-4)  [обычная отладка или опытная эксплуатация]
	LevelInfo   = slog.LevelInfo  // INFO   (0)   [стандартный уровень логирования]
	LevelNotice = slog.Level(2)   // NOTICE (2)   [особые сообщения]
	LevelWarn   = slog.LevelWarn  // WARN   (4)   [предупреждения]
	LevelError  = slog.LevelError // ERROR  (8)   [ошибки]
	LevelCrit   = slog.Level(10)  // CRIT   (10)  [критические ошибки]
	LevelAlert  = slog.Level(12)  // ALERT  (12)  [ошибка - требуется немедленное действие]
	LevelEmerg  = slog.Level(14)  // EMERG  (14)  [ошибка - система неработоспособна]
	LevelFatal  = slog.Level(16)  // FATAL  (16)  [ошибка + os.Exit(1)]
	LevelPanic  = slog.Level(18)  // PANIC  (18)  [ошибка + panic()]
	LevelSilent = slog.Level(20)  // SILENT (20)  [отключить все сообщения]
)
    Уровни логирования

        DEBUG, INFO, WARN, ERROR - распространенные (стандартные) уровни (slog)
        TRACE - распространенный уровень для трассировки программ
        FLOOD - нестандартный уровень вывода избыточных данных в журнал
        NOTICE, CRIT, ALERT, EMERG - уровни принятые в syslog
        FATAL - уровень прерывания выполнения (по аналогии с log.Fatal())
        PANIC - уровень паники
        ALL - самый минимальный фиктивный уровень логирования из возможных
        SILENT - фиктивный уровень для отключения журналирования вовсе

const (
	TagAll    = "ALL"
	TagFlood  = "FLOOD"
	TagTrace  = "TRACE"
	TagDebug  = "DEBUG"
	TagInfo   = "INFO"
	TagNotice = "NOTICE"
	TagWarn   = "WARN"
	TagError  = "ERROR"
	TagCrit   = "CRIT"
	TagAlert  = "ALERT"
	TagEmerg  = "EMERG"
	TagFatal  = "FATAL"
	TagPanic  = "PANIC"
	TagSilent = "SILENT"
)
    Метки уровней логирования. Используются для вывода уровня в журнал.

const (
	DEFAULT_RATE_LIMIT_MAX_NUM     = 100  // максимальное число однотипных сообщений [шт]
	DEFAULT_RATE_LIMIT_INTERVAL_MS = 1000 // за заданный период времени [мс]
	// Период проверки наличия готовых сгруппированных сообщений [мс]
	DEFAULT_RATE_LIMIT_FLUSH_PERIOD_MS = 5000
	// Максимальное число различных топиков (level+msg) в карте группировки.
	// Ограничивает память при потоке уникальных сообщений: сверх лимита
	// сообщения выводятся без группировки.
	DEFAULT_RATE_LIMIT_MAX_TOPICS = 10000
)
    Параметры ограничителя (Rate Limiter'а) по умолчанию

const (
	// Ключ для числа сообщений объединенных в одно в случае срабатывания
	// ограничений RateLimiter'а.
	// Передается значение больше 1.
	RepeatedKey = "repeated"
	// Ключ для булевого атрибута, передается, если сообщение было задержано
	// но не было объединения атрибутов с другими однотипными сообщениями.
	DelayedKey = "delayed"
	// Ключ для булевого атрибута, который свидетельствует о том,
	// что выброс задержанных сообщений в журнал был в
	// соответствии с заданным значением FlushPeriodMs
	FlushedKey = "flushed"
)
    Дополнительные атрибуты для записей в журнале, сгруппированных с помощью
    Rate Limiter'а

const (
	// Метка времени как у стандартного логгера в Go
	StdTime  = "2006/01/02 15:04:05"
	DateTime = time.DateTime // "2006-01-02 15:04:05"
	// Стандартная метка времени с миллисекундами
	StdTimeMilli  = "2006/01/02 15:04:05.999"
	DateTimeMilli = "2006-01-02 15:04:05.999"
	// Стандартная метка времени с микросекундами
	StdTimeMicro  = "2006/01/02 15:04:05.999999"
	DateTimeMicro = "2006-01-02 15:04:05.999999"
	// Формат RFC3339 с наносекундами (slog.TextHandler использует по умолчанию)
	RFC3339Nano = time.RFC3339Nano // "2006-01-02T15:04:05.999999999Z07:00"
	// Формат RFC3339 с микросекундами
	RFC3339Micro = "2006-01-02T15:04:05.999999Z07:00"
	// Формат RFC3339 с миллисекундами
	RFC3339Milli = "2006-01-02T15:04:05.999Z07:00"
	// Только время с миллисекундами
	TimeOnlyMilli = "15:04:05.999"
	// Только время с микросекундами
	TimeOnlyMicro = "15:04:05.999999"
	// Формат простых цифровых часов (по аналогии с time.Kitchen)
	Office = "15:04"
	// Форматы времени дата+время без пробелов (с долями секунд)
	File    = "2006-01-02_15.04.05"
	Home    = "2006-01-02_15.04.05.9"
	Lab     = "2006-01-02_15.04.05.999"
	Science = "2006-01-02_15.04.05.999999"
	Space   = "2006-01-02_15.04.05.999999999"
)
    Форматы временной метки для TintHandler'а

const DefaultEnvPrefix = "LOG_"
    Префикс для переменных окружения по умолчанию

const DefaultFlagPrefix = "log-"
    Префикс для флагов по умолчанию

const DefaultLevel = LevelInfo
    Уровень логирования по умолчанию (INFO)

const ErrKey = "err"
    Ключ для ошибки в журнале при использовании обертки Err()


VARIABLES

var DefaultPasswdKeys = []string{
	"password", "passwd", "pwd", "secret", "token",
}
    DefaultPasswdKeys - ключи атрибутов (в нижнем регистре), значения которых
    скрываются middleware NewMiddlewareNoPasswd, если список ключей не задан.

var DiagWriter io.Writer = os.Stderr
    DiagWriter - приёмник диагностических сообщений самой библиотеки (ошибки
    прав файла, каталога, открытия файла журнала). По умолчанию os.Stderr.
    Хозяин может перенаправить вывод в свой журнал или отключить его
    (io.Discard): библиотека не должна печатать в консоль неявно, но обязана
    сообщать о деградации конфигурации.

var ErrNilHandler = errors.New("handler is nil")
    Ошибка: не передан хендлер (nil)

var ErrNotRotatable = errors.New("logger is not rotatable")
    Ошибка: "ротация файла журнала не предусмотрена конфигурацией"

var FatalFunc func(int) = os.Exit
    FatalFunc - глобальная функция, используемая при вызовах FatalXXX. Значение
    по умолчанию - os.Exit, но можно переопределить.


FUNCTIONS

func Alert(msg string, args ...any)
    Alert логирует на уровне LevelAlert в глобальный логгер. Использует
    глобальный логгер, установленный через SetDefault().

    Пример: xlog.Alert("message", "key", value)

func AlertContext(ctx context.Context, msg string, args ...any)
    AlertContext логирует на уровне LevelAlert в глобальный логгер с передачей
    контекста. Использует глобальный логгер, установленный через SetDefault().

    Пример: xlog.AlertContext(ctx, "message", "key", value)

func Alertf(format string, args ...any)
    Alertf логирует форматированное сообщение на уровне LevelAlert в глобальный
    логгер

    Пример: xlog.Alertf("user %s logged in", username)

func AlertfContext(ctx context.Context, format string, args ...any)
    AlertfContext логирует форматированное сообщение на уровне LevelAlert в
    глобальный логгер с передачей контекста

    Пример: xlog.AlertfContext(ctx, "user %s logged in", username)

func Bool(key string, value bool) slog.Attr
    Bool возвращает slog.Attr, если key != "" и value == true или возвращает
    slog.Attr{} (пустую структуру), который игнорируется большинством
    обработчиков slog при выводе. Данная обёртка позволяет исключить из журнала
    значения false.

func Checksum(
	sum uint16, full, timeOn bool, r slog.Record, logId uuid.UUID) uint16
    Checksum вычисляет контрольную сумму (на основе CRC16) записи в журнале.
    Используется один из двух алгоритмов (full=true/false).

    На входе:

        full - признак для вычисления контрольной суммы по всем атрибутам рекурсивно
        sum - значение контрольной суммы предыдущей записи или 0
        timeOn - включить в расчет CRC метку времени
        r - подготовленная для выдачи в slog-журнал запись
        logId - UUID записи

func ChecksumAttr(key string, value any) uint16
    ChecksumAttr вычисляет контрольную сумму записи для одного произвольного
    атрибута key/value. Контрольная сумма вычисляется рекурсивно для всех
    вложенных структур с использованием рефлексии. Контрольные суммы смежных
    атрибутов складываются по модулю 2 (XOR). Контрольные суммы key и value
    складываются по правилу сложения в дополнительном коде.

func ChecksumAttrSlog(key string, value slog.Value) uint16
    ChecksumAttrSlog - вычисляет контрольную сумму записи для одного атрибута
    slog key/value. Анализируется тип slog значения и если тип, не стандартный
    (см. slogg.Kind) применяется рефлексия (таким образом рассчитываем немного
    поднять производительность). Контрольная сумма вычисляется рекурсивно для
    всех вложенных структур. Контрольные суммы смежных атрибутов складываются
    по модулю 2 (XOR). Контрольные суммы key и value складываются по правилу
    сложения в дополнительном коде. Функция принимает key и slog.Value. Функция
    корректно обрабатывает slog группы.

func ChecksumFull(
	sum uint16, timeOn bool, r slog.Record, logId uuid.UUID) uint16
    ChecksumFull вычисляет контрольную сумму записи в журнале. Контрольная сумма
    вычисляется специальным образом по всем атрибутам JSON.

    Контрольные суммы для последовательности пар ключ/значение складываются
    по модулю 2 (XOR), таким образом обеспечивается инвариантность контрольной
    суммы в случае перестановки атрибутов при обработке журналов разными
    фильтрами. Контрольная сумма для каждой пары ключ/значение формируется путем
    простого сложения в дополнительном коде CRC16 сумм. Перед вычислением CRC16
    каждое значением приводится к строке.

    Контрольная сумма включает в себя:

      - временную метку в RFC3339Milli, если timeOn=true (time=<string>);
      - уровень сообщения журнала (level=<int>)
      - текст сообщения r.Message (msg=<string>)
      - "рекурсивную сумму" всех атрибутов не зависящую от любых перестановок
      - первые (старшие) 14 байт UUID идентификатора (logId=<bytes>)

    На входе:

        sum - начальное значение контрольной суммы или 0
        timeOn - включить в расчет суммы метку времени
        r - подготовленная для выдачи в slog-журнал запись
        logId - UUID записи

func ChecksumSimple(
	sum uint16, timeOn bool, r slog.Record, logId uuid.UUID) uint16
    ChecksumSimple вычисляет контрольную сумму (CRC16) записи в журнале.
    Контрольная сумма включает в себя:

      - time (RFC3339Milli или RFC3339Micro как в журнале)
      - level (как строка типа ERROR, WARN и т.п.)
      - msg (как строка)
      - logId (старшие 14 байт)
      - err, если есть (как строку)

    На входе:

        sum - значение контрольной суммы предыдущей записи или 0
        timeOn - включить в расчет CRC метку времени
        r - подготовленная для выдачи в slog-журнал запись
        logId - UUID записи

func Crit(msg string, args ...any)
    Crit логирует на уровне LevelCrit в глобальный логгер. Использует глобальный
    логгер, установленный через SetDefault().

    Пример: xlog.Crit("message", "key", value)

func CritContext(ctx context.Context, msg string, args ...any)
    CritContext логирует на уровне LevelCrit в глобальный логгер с передачей
    контекста. Использует глобальный логгер, установленный через SetDefault().

    Пример: xlog.CritContext(ctx, "message", "key", value)

func Critf(format string, args ...any)
    Critf логирует форматированное сообщение на уровне LevelCrit в глобальный
    логгер

    Пример: xlog.Critf("user %s logged in", username)

func CritfContext(ctx context.Context, format string, args ...any)
    CritfContext логирует форматированное сообщение на уровне LevelCrit в
    глобальный логгер с передачей контекста

    Пример: xlog.CritfContext(ctx, "user %s logged in", username)

func Debug(msg string, args ...any)
    Debug логирует на уровне LevelDebug в глобальный логгер. Использует
    глобальный логгер, установленный через SetDefault().

    Пример: xlog.Debug("message", "key", value)

func DebugContext(ctx context.Context, msg string, args ...any)
    DebugContext логирует на уровне LevelDebug в глобальный логгер с передачей
    контекста. Использует глобальный логгер, установленный через SetDefault().

    Пример: xlog.DebugContext(ctx, "message", "key", value)

func Debugf(format string, args ...any)
    Debugf логирует форматированное сообщение на уровне LevelDebug в глобальный
    логгер

    Пример: xlog.Debugf("user %s logged in", username)

func DebugfContext(ctx context.Context, format string, args ...any)
    DebugfContext логирует форматированное сообщение на уровне LevelDebug в
    глобальный логгер с передачей контекста

    Пример: xlog.DebugfContext(ctx, "user %s logged in", username)

func Emerg(msg string, args ...any)
    Emerg логирует на уровне LevelEmerg в глобальный логгер. Использует
    глобальный логгер, установленный через SetDefault().

    Пример: xlog.Emerg("message", "key", value)

func EmergContext(ctx context.Context, msg string, args ...any)
    EmergContext логирует на уровне LevelEmerg в глобальный логгер с передачей
    контекста. Использует глобальный логгер, установленный через SetDefault().

    Пример: xlog.EmergContext(ctx, "message", "key", value)

func Emergf(format string, args ...any)
    Emergf логирует форматированное сообщение на уровне LevelEmerg в глобальный
    логгер

    Пример: xlog.Emergf("user %s logged in", username)

func EmergfContext(ctx context.Context, format string, args ...any)
    EmergfContext логирует форматированное сообщение на уровне LevelEmerg в
    глобальный логгер с передачей контекста

    Пример: xlog.EmergfContext(ctx, "user %s logged in", username)

func Env(cfg *Config, prefix ...string)
    Env - обогащает структуру конфигурации логгера данными из переменных
    окружения.

        cfg - обогащаемая структура конфигурации логгера
        prefix - опциональный префикс (по умолчанию "LOG_")

    Анализируются следующие переменные окружения, соответствующие (возможно с
    инверсией) полям структуры Config:

        LOG_LEVEL       (string/int: "debug", "trace", "error", "0", "-20"...)
        LOG_PIPE        (string: "stdout", "stderr", "null")
        LOG_FILE        (string: ~"logs/app.log")
        LOG_FILE_MODE   (string: ~"0640")
        LOG_FORMAT      (string: "json", "logfmt", "tinted", "default")
        LOG_GOID        (bool)
        LOG_ID          (bool)
        LOG_SUM         (bool)
        LOG_SUM_FULL    (bool)
        LOG_SUM_CHAIN   (bool)
        LOG_SUM_ALONE   (bool)
        LOG_TIME        (bool)
        LOG_TIME_UTC    (bool: UTC, по умолчанию локальное время)
        LOG_TIME_MICRO  (bool)
        LOG_TIME_FORMAT (string: "default", "lab", "15.04.05"...)
        LOG_SRC         (bool)
        LOG_SRC_PKG     (bool)
        LOG_SRC_FUNC    (bool)
        LOG_SRC_EXT     (bool)
        LOG_COLOR       (bool)
        LOG_LEVEL_OFF   (bool)
        LOG_ROTATE      (bool)
        LOG_ROTATE_MAX_SIZE    (int: мегабайт)
        LOG_ROTATE_MAX_AGE     (int: суток)
        LOG_ROTATE_MAX_BACKUPS (int: число файлов)
        LOG_ROTATE_TIME_UTC    (bool: UTC в именах, по умолчанию локальное)
        LOG_ROTATE_COMPRESS    (bool)

    Для получения bool значений используется функция StringToBool(), допускаются
    определенные "вольности", кроме традиционных true/false.

    Если соответствующая переменная окружения не найдена (или имеет значение
    в виде пустой строки), то соответствующее поле структуры Config не
    модифицируется.

    Типовое использование:

        cfg := xlog.Config{} // подготовить структуру конфигурации логгера
        xlog.Env(&cfg)       // обогатить структуру конфигурации переменными окружения

func Err(err error) slog.Attr
    Err возвращает slog.Attr с ключом "err" если err != nil или возвращает
    slog.Attr{} (пустую структуру), который игнорируется большинством
    обработчиков slog при выводе. Таким образом можно логировать сообщения и
    исключать не информативные записи типа "err=nil".

func Error(msg string, args ...any)
    Error логирует на уровне LevelError в глобальный логгер. Использует
    глобальный логгер, установленный через SetDefault().

    Пример: xlog.Error("message", "key", value)

func ErrorContext(ctx context.Context, msg string, args ...any)
    ErrorContext логирует на уровне LevelError в глобальный логгер с передачей
    контекста. Использует глобальный логгер, установленный через SetDefault().

    Пример: xlog.ErrorContext(ctx, "message", "key", value)

func Errorf(format string, args ...any)
    Errorf логирует форматированное сообщение на уровне LevelError в глобальный
    логгер

    Пример: xlog.Errorf("user %s logged in", username)

func ErrorfContext(ctx context.Context, format string, args ...any)
    ErrorfContext логирует форматированное сообщение на уровне LevelError в
    глобальный логгер с передачей контекста

    Пример: xlog.ErrorfContext(ctx, "user %s logged in", username)

func Fatal(msg string, args ...any)
    Fatal логирует на уровне LevelFatal в глобальный логгер. Использует
    глобальный логгер, установленный через SetDefault().

    Пример: xlog.Fatal("message", "key", value)

func FatalContext(ctx context.Context, msg string, args ...any)
    FatalContext логирует на уровне LevelFatal в глобальный логгер с передачей
    контекста. Использует глобальный логгер, установленный через SetDefault().

    Пример: xlog.FatalContext(ctx, "message", "key", value)

func Fatalf(format string, args ...any)
    Fatalf логирует форматированное сообщение на уровне LevelFatal в глобальный
    логгер

    Пример: xlog.Fatalf("user %s logged in", username)

func FatalfContext(ctx context.Context, format string, args ...any)
    FatalfContext логирует форматированное сообщение на уровне LevelFatal в
    глобальный логгер с передачей контекста

    Пример: xlog.FatalfContext(ctx, "user %s logged in", username)

func Flood(msg string, args ...any)
    Flood логирует на уровне LevelFlood в глобальный логгер. Использует
    глобальный логгер, установленный через SetDefault().

    Пример: xlog.Flood("message", "key", value)

func FloodContext(ctx context.Context, msg string, args ...any)
    FloodContext логирует на уровне LevelFlood в глобальный логгер с передачей
    контекста. Использует глобальный логгер, установленный через SetDefault().

    Пример: xlog.FloodContext(ctx, "message", "key", value)

func Floodf(format string, args ...any)
    Floodf логирует форматированное сообщение на уровне LevelFlood в глобальный
    логгер

    Пример: xlog.Floodf("user %s logged in", username)

func FloodfContext(ctx context.Context, format string, args ...any)
    FloodfContext логирует форматированное сообщение на уровне LevelFlood в
    глобальный логгер с передачей контекста

    Пример: xlog.FloodfContext(ctx, "user %s logged in", username)

func GetLevel() slog.Level
    GetLevel возвращает текущий уровень логирования для глобального логгера

func Info(msg string, args ...any)
    Info логирует на уровне LevelInfo в глобальный логгер. Использует глобальный
    логгер, установленный через SetDefault().

    Пример: xlog.Info("message", "key", value)

func InfoContext(ctx context.Context, msg string, args ...any)
    InfoContext логирует на уровне LevelInfo в глобальный логгер с передачей
    контекста. Использует глобальный логгер, установленный через SetDefault().

    Пример: xlog.InfoContext(ctx, "message", "key", value)

func Infof(format string, args ...any)
    Infof логирует форматированное сообщение на уровне LevelInfo в глобальный
    логгер

    Пример: xlog.Infof("user %s logged in", username)

func InfofContext(ctx context.Context, format string, args ...any)
    InfofContext логирует форматированное сообщение на уровне LevelInfo в
    глобальный логгер с передачей контекста

    Пример: xlog.InfofContext(ctx, "user %s logged in", username)

func Int(key string, value int) slog.Attr
    Int возвращает slog.Attr, если key != "" и value != 0 или возвращает
    slog.Attr{} (пустую структуру), который игнорируется большинством
    обработчиков slog при выводе. Данная обёртка позволяет исключить из журнала
    нулевые значения.

func IsRotatable() bool
    IsRotatable возвращает признак возможности ротации файла журнала для
    глобального логгера

func Log(
	ctx context.Context,
	level slog.Level, msg string, args ...any) error
    Log записывает сообщение в структурированный журнал по умолчанию с заданным
    уровнем и заданным контекстом

func LogAttrs(
	ctx context.Context,
	level slog.Level, msg string, attrs ...slog.Attr) error
    LogAttrs записывает сообщение с атрибутами в структурированный журнал по
    умолчанию с заданным уровнем и заданным контекстом

func Logf(
	level slog.Level, format string, args ...any) error
    Logf записывает сообщение в журнал по умолчанию с заданным уровнем
    журналирования с традиционным форматированием в стиле fmt.Printf

func LogfContext(
	ctx context.Context,
	level slog.Level, format string, args ...any) error
    LogfContext записывает сообщение в журнал по умолчанию с заданным уровнем
    журналирования с традиционным форматированием в стиле fmt.Printf с передачей
    контекста

func NewHandler(
	cfg Config, writer io.Writer, mws ...Middleware) (
	handler slog.Handler, _ *slog.LevelVar)
    NewHandler создаёт новый *slog.Handler на основе заданной структуры
    конфигурации cfg с выдачей журнала через заданный writer. Возвращаемый
    хендлер в соответствии с конфигурацией будет формировать требуемые
    дополнительные атрибуты (goroutine, logId, logSum, repeated). Заодно
    возвращается указатель на slog.LevelVar для возможности безопасного
    управления уровнем логирования в будущем.

        cfg - параметры конфигурации логгера
        writer - писатель журнала
        mws - дополнительные обёртки для метода Handle() интерфейса slog.Handler

func NewLineWriter(w io.Writer) io.Writer
    NewLineWriter образует обертку над io.Writer для замены переводов строки
    "\n" на "\r\n"

func NewLog(cfg Config) *log.Logger
    NewLog создает стандартный (legacy) логгер и настраивает его с учётом
    унифицированной структуры конфигурации Config для X-logger

func NewLogWriter(
	ctx context.Context,
	logger *slog.Logger, level slog.Level) io.Writer
    NewLogWriter создает io.Writer на основе заданного slog логгера, в который
    может быть перенаправлен поток байт с заданным уровнем логирования.
    Записываемые в заданный io.Writer будут направляться в заданный slog.Logger
    в виде сообщений (атрибуты использоваться не будут). Функция может
    использоваться для построения legacy логгеров на основе пакета "log" с
    перенаправлением журнала в структурированный журнал slog.

func NewStdHandler(
	cfg Config, mws ...Middleware) (
	slog.Handler, *slog.LevelVar)
    Создать модернизированный хендлер стандартного slog логгера по умолчанию с
    возможностью управления уровнем логирования и с формированием дополнительных
    атрибутов (goroutine, logId, logSum) и middleware

        cfg - параметры конфигурации логгера
        mws - обёртки для метода Handle() интерфейса slog.Handler

func Notice(msg string, args ...any)
    Notice логирует на уровне LevelNotice в глобальный логгер. Использует
    глобальный логгер, установленный через SetDefault().

    Пример: xlog.Notice("message", "key", value)

func NoticeContext(ctx context.Context, msg string, args ...any)
    NoticeContext логирует на уровне LevelNotice в глобальный логгер с передачей
    контекста. Использует глобальный логгер, установленный через SetDefault().

    Пример: xlog.NoticeContext(ctx, "message", "key", value)

func Noticef(format string, args ...any)
    Noticef логирует форматированное сообщение на уровне LevelNotice в
    глобальный логгер

    Пример: xlog.Noticef("user %s logged in", username)

func NoticefContext(ctx context.Context, format string, args ...any)
    NoticefContext логирует форматированное сообщение на уровне LevelNotice в
    глобальный логгер с передачей контекста

    Пример: xlog.NoticefContext(ctx, "user %s logged in", username)

func Panic(msg string, args ...any)
    Panic логирует на уровне LevelPanic в глобальный логгер. Использует
    глобальный логгер, установленный через SetDefault().

    Пример: xlog.Panic("message", "key", value)

func PanicContext(ctx context.Context, msg string, args ...any)
    PanicContext логирует на уровне LevelPanic в глобальный логгер с передачей
    контекста. Использует глобальный логгер, установленный через SetDefault().

    Пример: xlog.PanicContext(ctx, "message", "key", value)

func Panicf(format string, args ...any)
    Panicf логирует форматированное сообщение на уровне LevelPanic в глобальный
    логгер

    Пример: xlog.Panicf("user %s logged in", username)

func PanicfContext(ctx context.Context, format string, args ...any)
    PanicfContext логирует форматированное сообщение на уровне LevelPanic в
    глобальный логгер с передачей контекста

    Пример: xlog.PanicfContext(ctx, "user %s logged in", username)

func ParseLevel(str string) (slog.Level, error)
    ParseLevel парсит уровень из строки. Возвращает ошибку, если строка не
    распознана.

    Допустимые форматы:
      - метка: "info", "DEBUG", "trace" (регистр не важен)
      - метка + смещение: "Info+2", "warn-1"
      - целое число: "0", "-4", "10"

func ParseLevelOr(str string, fallback slog.Level) slog.Level
    ParseLevelOr парсит уровень, возвращая fallback при ошибке. Удобно для
    конфигураций, где допустим нестрогий парсинг.

func Rotate() error
    Rotate производит ротацию файла журнала (если это возможно) для глобального
    логгера. К примеру, в реальных приложениях возможна организация ротации
    логов по сигналу SIGHUP.

func SetDefault(log *Logger)
    SetDefault устанавливает заданный логгер текущим. nil игнорируется:
    Current() обязан всегда возвращать рабочий логгер.

func SetDefaultLogs(log *Logger)
    SetDefaultLogs устанавливает данный логгер текущим, в том числе log/slog
    логгером по умолчанию

func SetLevel(level slog.Level)
    SetLevel обновляет уровень логирования для глобального логгера

func Setup(cfg Config)
    Setup - мега функция, которая настраивает все глобальные логгеры в
    соответствии с заданной структурой конфигурации Config. Функция не
    потокобезопасная!

func SetupLog(logger *log.Logger, cfg Config)
    SetupLog производит настройку стандартного *log.Logger на основе
    унифицированной структуры конфигурации Config с направлением вывода в
    файл с ротацией (если предусмотрено конфигурацией). Функция вызывает
    последовательно NewWriter() и SetupLogWithWriter().

func SetupLogWithWriter(logger *log.Logger, cfg Config, writer io.Writer)
    SetupLogWithWriter производит настройку стандартного *log.Logger на основе
    унифицированной структуры конфигурации Config с направлением вывода в
    заданный io.Writer вместо заданного файла

func Slog() *slog.Logger
    Slog возвращает указатель *slog.Logger из текущего (глобального) логгера

func Sprint(val any) string
    Sprint - преобразует структуру данных в строку в формате близком к
    стандартному формату "%+v", но с обработкой указателей и вложенных структур.
    Используется рефлексия. Опционально могут поддерживаться JSON теги (если
    UseJSONTags=true) Функция используется для отображения структур данных в
    TintHandler'е. Если интерфейс имеет метод String, то для преобразования к
    строке используется он.

        val - значение произвольного типа, включая структуры, указатели
        на структуры, ошибки и карты.

func String(key, value string) slog.Attr
    String возвращает slog.Attr, если key != "" и value != "" или возвращает
    slog.Attr{} (пустую структуру), который игнорируется большинством
    обработчиков slog при выводе. Данная обёртка позволяет исключить из журнала
    пустые строки.

func StringToBool(s string) bool
    StringToBool преобразует строку в булево значение. Допустимы следующие
    варианты входных значений:

        true:  "true", "True", "yes", "YES", "on", "1", "2", "99"
        false: "false", "FALSE", "no", "Off", "0", "Abra-Cadabra", ""

    В случае ошибки (по умолчанию) возвращается false. Функция используется при
    обработке переменных окружения и флагов.

func StringToInt(s string) int
    StringToInt преобразует строку к целому числу. В случае ошибки возвращается
    0. Функция используется при обработке переменных окружения и флагов.

func TimeFormat(alias string) (format string, ok bool)
    TimeFormat возвращает строку форматирования временной метки в соответствии с
    заданной строкой идентификатором. Идентификатор (псевдоним) обрабатывается
    без учета регистра. Если псевдоним не найден, то входная строка используется
    как формат времени в Go нотации (аля "2006-01-02 15:04:05").

    На выходе ok=true, если псевдоним найден. Функция используется только для
    Tinted хендлера. Допустимы следующие псевдонимы:

        Стандартные форматы из библиотеки Go начиная с версии go1.20:
        "Layout":        time.Layout       "01/02 03:04:05PM '06 -0700"
        "ANSIC":         time.ANSIC        "Mon Jan _2 15:04:05 2006"
        "UnixDate":      time.UnixDate     "Mon Jan _2 15:04:05 MST 2006"
        "RubyDate":      time.RubyDate     "Mon Jan 02 15:04:05 -0700 2006"
        "RFC822":        time.RFC822       "02 Jan 06 15:04 MST"
        "RFC822Z":       time.RFC822Z      "02 Jan 06 15:04 -0700"
        "RFC850":        time.RFC850       "Monday, 02-Jan-06 15:04:05 MST"
        "RFC1123":       time.RFC1123      "Mon, 02 Jan 2006 15:04:05 MST"
        "RFC1123Z":      time.RFC1123Z     "Mon, 02 Jan 2006 15:04:05 -0700"
        "RFC3339":       time.RFC3339      "2006-01-02T15:04:05Z07:00"
        "RFC3339Nano":   time.RFC3339Nano  "2006-01-02T15:04:05.999999999Z07:00"
        "Kitchen":       time.Kitchen      "3:04PM"
        "Stamp":         time.Stamp        "Jan _2 15:04:05"
        "StampMilli":    time.StampMilli   "Jan _2 15:04:05.000"
        "StampMicro":    time.StampMicro   "Jan _2 15:04:05.000000"
        "StampNano":     time.StampNano    "Jan _2 15:04:05.000000000"
        "DateTime":      time.DateTime     "2006-01-02 15:04:05"
        "DateTimeMilli": DateTimeMilli     "2006-01-02 15:04:05.999"
        "DateTimeMicro": DateTimeMicro     "2006-01-02 15:04:05.999999"
        "DateOnly":      time.DateOnly     "2006-01-02"
        "TimeOnly":      time.TimeOnly     "15:04:05"

        Дополнительные форматы времени, предоставляемые пакетом xlog:
        "StdTime":       StdTime        "2006/01/02 15:04:05"
        "StdTimeMilli":  StdTimeMilli   "2006/01/02 15:04:05.999"
        "StdTimeMicro":  StdTimeMicro   "2006/01/02 15:04:05.999999"
        "RFC3339Micro":  RFC3339Micro   "2006-01-02T15:04:05.999999Z07:00"
        "RFC3339Milli":  RFC3339Milli   "2006-01-02T15:04:05.999Z07:00"
        "TimeOnlyMicro": TimeOnlyMicro  "15:04:05.999999"
        "TimeOnlyMilli": TimeOnlyMilli  "15:04:05.999"
        "Default":       StdTimeMilli   "2006/01/02 15:04:05.999"
        "DefaultMicro":  StdTimeMicro   "2006/01/02 15:04:05.999999"
        "File":          File           "2006-01-02_15.04.05"
        "Office":        Office         "15:04" по аналогии с "Kitchen" в Go
        "Home":          Home           "2006-01-02_15.04.05.9"
        "Lab":           Lab            "2006-01-02_15.04.05.999"
        "Science":       Science        "2006-01-02_15.04.05.999999"
        "Space":         Space          "2006-01-02_15.04.05.999999999"

        Идентификаторы, которые подразумевают отключение метки времени в журнале:
        "" (пустая строка), "off", "no", "false", "disable", "0"

func Trace(msg string, args ...any)
    Trace логирует на уровне LevelTrace в глобальный логгер. Использует
    глобальный логгер, установленный через SetDefault().

    Пример: xlog.Trace("message", "key", value)

func TraceContext(ctx context.Context, msg string, args ...any)
    TraceContext логирует на уровне LevelTrace в глобальный логгер с передачей
    контекста. Использует глобальный логгер, установленный через SetDefault().

    Пример: xlog.TraceContext(ctx, "message", "key", value)

func Tracef(format string, args ...any)
    Tracef логирует форматированное сообщение на уровне LevelTrace в глобальный
    логгер

    Пример: xlog.Tracef("user %s logged in", username)

func TracefContext(ctx context.Context, format string, args ...any)
    TracefContext логирует форматированное сообщение на уровне LevelTrace в
    глобальный логгер с передачей контекста

    Пример: xlog.TracefContext(ctx, "user %s logged in", username)

func Value(value any) slog.Value
    Value эффективно преобразует значение произвольного типа в slog.Value без
    лишних аллокаций для часто используемых типов.

    Поддерживаемые оптимизации:
      - string, int, int64, uint64, float64, bool
      - time.Time, time.Duration
      - []byte (кодируется в base64 URL-safe)
      - net.IP (преобразуется в строковое представление)
      - error (извлекается сообщение через Error())

    Для остальных типов используется slog.AnyValue.

func Version() string
    Version возвращает текущую версию библиотеки на этапе компиляции (например,
    "0.0.25")

func Warn(msg string, args ...any)
    Warn логирует на уровне LevelWarn в глобальный логгер. Использует глобальный
    логгер, установленный через SetDefault().

    Пример: xlog.Warn("message", "key", value)

func WarnContext(ctx context.Context, msg string, args ...any)
    WarnContext логирует на уровне LevelWarn в глобальный логгер с передачей
    контекста. Использует глобальный логгер, установленный через SetDefault().

    Пример: xlog.WarnContext(ctx, "message", "key", value)

func Warnf(format string, args ...any)
    Warnf логирует форматированное сообщение на уровне LevelWarn в глобальный
    логгер

    Пример: xlog.Warnf("user %s logged in", username)

func WarnfContext(ctx context.Context, format string, args ...any)
    WarnfContext логирует форматированное сообщение на уровне LevelWarn в
    глобальный логгер с передачей контекста

    Пример: xlog.WarnfContext(ctx, "user %s logged in", username)


TYPES

type ChecksumRes struct {
	Time      time.Time      // метка времени записи
	Level     slog.Level     // уровень сообщения
	Source    map[string]any // ссылка на исходные тексты (если есть)
	Message   string         // сообщение журнала
	Goroutine int            // идентификатор горутины (если есть)
	LogId     uuid.UUID      // идентификатор записи в журнале
	Err       string         // ошибка в сообщении с ключом "err"
	LogSum    uint16         // контрольная сумма извлеченная их журнала
	Sum       uint16         // контрольная сумма вычисленная
}
    ChecksumRes - это результат проверки контрольной суммы JSON записи.
    Пользователь может сверить поля LogSum и Sum. Заполняется по результатам
    выполнения функции ChecksumVerify().

func ChecksumVerify(full bool, rec map[string]any) (ChecksumRes, error)
    ChecksumVerify производит вычисление контрольной суммы JSON записи и
    заполняет структуру ChecksumRes. Ошибка возвращается, если не удалось
    распарить данные. Сравнение Sum и LogSum должен делать внешний код (при
    несовпадении ошибка не возвращается). Если в записи журнала нет одновременно
    и logId, и logSum, то возвращается ошибка.

        full - признак для вычисления контрольной суммы по всем атрибутам рекурсивно
        rec - запись извлекаемая из журнала с помощью JSON декодера

func ChecksumVerifyFull(rec map[string]any) (ChecksumRes, error)
    ChecksumVerifyFull производит вычисление контрольной суммы JSON записи и
    заполняет структуру ChecksumRes. Контрольная сумма вычисляется специальным
    образом по всем атрибутам JSON.

    Ошибка возвращается, если не удалось распарить данные. Сравнение Sum и
    LogSum должен делать внешний код (при несовпадении ошибка не возвращается).
    Если в записи журнала нет одновременно и logId, и logSum, то возвращается
    ошибка.

        rec - запись извлекаемая из журнала с помощью JSON декодера

func ChecksumVerifySimple(rec map[string]any) (ChecksumRes, error)
    ChecksumVerify производит вычисление контрольной суммы JSON записи и
    заполняет структуру ChecksumRes. Контрольная сумма вычисляется упрощенно не
    по всем атрибутам JSON (time, level, msg, logId, err).

    Ошибка возвращается, если не удалось распарить данные. Сравнение Sum и
    LogSum должен делать внешний код (при несовпадении ошибка не возвращается).
    Если в записи журнала нет одновременно и logId, и logSum, то возвращается
    ошибка.

        rec - запись извлекаемая из журнала с помощью JSON декодера

func (res ChecksumRes) SourceToString() string
    SourceToString - преобразуем map/JSON представление ссылки на исходные
    тексты (file/function/line) в строку вида "file:function():line". Функция
    может быть полезна для визуализации поля Source структуры ChecksumRes.

type Config struct {

	// Заданный исходный уровень журналирования.
	// Задается или строкой (trace/debug/info/warn/error/crit/fatal/...),
	// или строкой, содержащей целое десятичное число в нотации `slog.Level`
	// (см. константы типа LevelTrace/LevelInfo/...).
	// Доступ к полю Level структуры Logger позволяет изменять текущий уровень
	// логирования в процессе выполнения программы.
	// Пустая строка интерпретируется как уровень "info".
	//
	//  all    = slog.Level(-20) - выводить все сообщения
	//  flood  = slog.Level(-12) - чрезвычайно избыточный уровень журналирования
	//  trace  = slog.Level(-8)  - уровень трассировки всех вызовов и переходов (syslog)
	//  debug  = slog.LevelDebug - уровень вывода отладочных сообщений (опытная эксплуатация)
	//  info   = slog.LevelInfo  - уровень вывода только информационных сообщений (эксплуатация)
	//  notice = slog.Level(2)   - дополнительный уровень важных уведомлений (syslog)
	//  warn   = slog.LevelWarn  - уровень предупреждений
	//  error  = slog.LevelError - уровень стандартных ошибок
	//  crit   = slog.Level(10)  - уровень критических ошибок
	//  alert  = slog.Level(12)  - уровень серьезных ошибок (syslog)
	//  emerg  = slog.Level(14)  - уровень аварии (syslog)
	//  fatal  = slog.Level(16)  - уровень вывода чрезвычайных ошибок с завершением программы
	//  panic  = slog.Level(18)  - уровень вывода чрезвычайных сообщений перед паникой
	//  silent = slog.Level(20)  - не выводит ничего
	Level string "yaml:\"level\" json:\"level\" doc:\"Заданный исходный уровень журналирования. Задается или строкой (trace/debug/info/warn/error/crit/fatal/...), или строкой, содержащей целое десятичное число в нотации `slog.Level` (см. константы типа LevelTrace/LevelInfo/...). Доступ к полю Level структуры Logger позволяет изменять текущий уровень логирования в процессе выполнения программы. Пустая строка интерпретируется как уровень \\\"info\\\". all    = slog.Level(-20) - выводить все сообщения flood  = slog.Level(-12) - чрезвычайно избыточный уровень журналирования trace  = slog.Level(-8)  - уровень трассировки всех вызовов и переходов (syslog) debug  = slog.LevelDebug - уровень вывода отладочных сообщений (опытная эксплуатация) info   = slog.LevelInfo  - уровень вывода только информационных сообщений (эксплуатация) notice = slog.Level(2)   - дополнительный уровень важных уведомлений (syslog) warn   = slog.LevelWarn  - уровень предупреждений error  = slog.LevelError - уровень стандартных ошибок crit   = slog.Level(10)  - уровень критических ошибок alert  = slog.Level(12)  - уровень серьезных ошибок (syslog) emerg  = slog.Level(14)  - уровень аварии (syslog) fatal  = slog.Level(16)  - уровень вывода чрезвычайных ошибок с завершением программы panic  = slog.Level(18)  - уровень вывода чрезвычайных сообщений перед паникой silent = slog.Level(20)  - не выводит ничего\""

	// Заданный выходной поток ("stdout", "stderr", "null" или пустая строка).
	// Пустая строка при пустом File означает "stdout" (поведение
	// стандартного log), а DefaultConfig() задаёт "stderr" - для приложений
	// диагностика по умолчанию идёт в stderr, а stdout остаётся для данных.
	// Если задан File, журнал идёт в файл (и в Pipe, если он задан явно).
	// Отключить полностью формирование журнала можно только установкой
	// Pipe="null" и File="".
	Pipe string `yaml:"pipe" json:"pipe"`

	// Заданный выходной файл журнала (пустая строка, если не задан).
	// Если задан File, а Pipe="", то журналирование производится только
	// в файл. Если явно задать Pipe (stdout или stderr) и File, то
	// журналирование будет производиться в двух направлениях.
	// К примеру, поток stdout может обрабатывать systemd/journald,
	// а для журнала в файле может применяться заданная политика хранения
	// и ротации.
	File string `yaml:"file" json:"file"`

	// Права доступа к файлу журнала (строка в восьмеричной Unix нотации).
	// Если FileMode - пустая строка, то устанавливаются права 0640
	// (см. константу FileModeDefault).
	// Если, к примеру, необходимо ограничить права доступа к файлу журнала
	// всем кроме владельца, то необходимо задать "0600".
	// Если требуется сделать логи доступными для чтения всем, то допустимо
	// установить значение "0644".
	// В случае ошибки преобразования данной строки (неверные символы),
	// устанавливаются самые "строгие" права доступа 0600
	// (см. константу FileModeOnError).
	FileMode string `yaml:"file-mode" json:"file-mode"`

	// Формат журнала ("json", "logfmt", "tinted", "default").
	// По умолчанию используется формат "tinted" (!).
	// Вместо "json" допускается псевдоним "prod".
	// Вместо "logfmt" допускаются псевдонимы "slog" и "text".
	// Вместо "tinted" допускаются псевдонимы "tint" и "human".
	// Вместо "default" допускается псевдоним "std".
	// Для формата JSON используется slog.JSONHandler.
	// Для формата Logfmt - slog.TextHandler.
	// Для Tinted - кастомный TintHandler.
	// Для Default - slog.defaultHandler "из коробки Go".
	// Форматы JSON и Logfmt - это промышленные стандарты для журналов.
	// Формат Tinted - предназначен для стендовой отработки, удобен для
	// анализа человеку (есть возможность изменить формат метки времени,
	// включить ANSI/Escape подкраску).
	// Формат Default сохранен для совместимости с примитивными приложениями,
	// которые используют log/slog без каких-либо настроек.
	// Регистр строки формата не имеет значения.
	Format string `yaml:"format" json:"format"`

	// Добавлять в каждую запись в журнале идентификатор горутины с ключом "goroutine"
	GoId bool `yaml:"go-id" json:"go-id"`

	// Обогатить журнал уникальным UUID идентификатором каждую запись.
	// К каждому сообщению в журнале добавляется UUIDv7
	// идентификатор с ключом "logId". В UUID идентификаторе младшие биты могут
	// быть перезаписаны контрольной суммой.
	IdOn bool `yaml:"id-on" json:"id-on"`

	// Добавить в журнал контрольную сумму для каждой записи.
	// Контрольная сумма помещается в младшие биты UUID идентификатора или
	// в шестнадцатеричном формате добавляется в журнал с ключом "logSum".
	SumOn bool `yaml:"sum-on" json:"sum-on"`

	// Вычислять контрольную сумму по ВСЕМ атрибутам рекурсивно.
	// При включении данной опции используется более сложный алгоритм
	// вычисления контрольной суммы.
	SumFull bool `yaml:"sum-full" json:"sum-full"`

	// Вычислять контрольную сумму с использованием начального значения
	// контрольной суммы предыдущей записи в журнале.
	// Данная опция позволяет отслеживать систематические потери или
	// подмену записей в журнале.
	SumChain bool `yaml:"sum-chain" json:"sum-chain"`

	// Не упаковать контрольную сумму (КС) в младшие биты UUID
	// идентификатора записи (что делается по умолчанию).
	// При упаковке КС в UUID есть небольшая вероятность нарушения
	// монотонности возрастания идентификаторов от записи к записи.
	// С данной опцией КС записывается в журнал как отдельный атрибут с
	// ключом "logSum" в шестнадцатеричном формате.
	SumAlone bool `yaml:"sum-alone" json:"sum-alone"`

	// Признак отключения вывода метки времени (timestamp) в журнал.
	// В некоторых случаях метка времени не требуется. К примеру
	// при сохранении записей в журнале systemd/journald к ним метка
	// времени добавляется автоматически и этого достаточно.
	TimeOff bool `yaml:"time-off" json:"time-off"`

	// Признак использования времени UTC в метке времени.
	// По умолчанию (пустой конфиг, DefaultConfig) TimeUTC=false -
	// используется ЛОКАЛЬНОЕ время; TimeUTC=true переключает метку на UTC.
	TimeUTC bool `yaml:"time-utc" json:"time-utc"`

	// Признак использования метки времени с микросекундами.
	// По умолчанию метка времени для форматов Tinted/JSON/Logfmt
	// указывается с миллисекундами. Для формата Default доли секунд
	// не используются. Данная опция "унаследована" ещё от legacy
	// логгера из пакета "log".
	TimeMicro bool `yaml:"time-micro" json:"time-micro"`

	// Формат метки времени для TintHandler'а (если Format="tinted").
	// Допускаются значения типа "Kitchen", "DateTime", "space" и другие,
	// или строка в стандартной Go-нотация для формата времени вида
	// "2006-01-02_15.04.05.999".
	// Подробнее см. функцию TimeFormat(), которая используется для обработки
	// данного параметра конфигурации.
	// Регистр строки не имеет значение.
	TimeFormat string `yaml:"time-format" json:"time-format"`

	// Признак для включения в журнал информации с ссылками на исходные тексты
	// в месте вызова функции журналирования (файл:номер_строки).
	//
	// ВНИМАНИЕ: для сервисов ЦУГИ в продуктовой среде данное значение
	// должно быть ОБЯЗАТЕЛЬНО задано как true для возможности обогащения всех
	// записей журнала идентификатором сервиса (поле id, см. ниже SrcFields).
	Src bool `yaml:"src" json:"src"`

	// Признак добавления к имени файла с исходным текстом каталога (пакета)
	// (пакет/файл:номер_строки)
	SrcPkg bool `yaml:"src-pkg" json:"src-pkg"`

	// Признак добавления в журнал имен функций (методов) из контекста которых
	// осуществляется вызов функций журналирования
	// (пакет/файл:функция():номер_строки)
	SrcFunc bool `yaml:"src-func" json:"src-func"`

	// Признак вывода расширения ".go" в именах файлов исходных текстов.
	// По умолчанию расширение упраздняется для краткости.
	SrcExt bool `yaml:"src-ext" json:"src-ext"`

	// Дополнительные атрибуты добавляемые в блок "source".
	// Обычно блок source содержит поля file, function, line
	// (см. тип slog.Source), но имеется возможность добавить
	// любые другие атрибуты.
	// Пример: id="superService", ver="1.2.3", instanceId=1234.
	SrcFields *Fields `yaml:"src-fields" json:"src-fields"`

	// Признак отключения "подкраски" журналов с помощью ANSI/Escape
	// последовательностей, если Format="tinted"
	ColorOff bool `yaml:"color-off" json:"color-off"`

	// Признак отключения вывода в журнал метки уровня журналирования
	// (типа level="INFO"). Может использоваться, для имитации
	// "традиционного" логгера без уровней логирования.
	LevelOff bool `yaml:"level-off" json:"level-off"`

	// Дополнительный префикс для сообщений legacy логгера (log.Print())
	Prefix string `yaml:"prefix" json:"prefix"`

	// Ключ дополнительного значения, добавляемого ко всем записям в журнале
	AddKey string `yaml:"add-key" json:"add-key"`

	// Дополнительное значение, добавляемое ко всем записям в журнале
	AddValue any `yaml:"add-value" json:"add-value"`

	// Настройка ограничителя вывода в журнал большого числа сходных сообщений
	// за единицу времени, т.н. Rate Limiter.
	RateLimit RateLimitConfig `yaml:"rate-limit" json:"rateLimit"`

	// Настройка параметров ротации журналов, если вывод направлен в файл
	Rotate RotateConfig `yaml:"rotate" json:"rotate"`
}
    Config - структура конфигурации для настройки логгера

func DefaultConfig() Config
    DefaultConfig возвращает конфигурацию логгера по умолчанию

func OriginalConfig() Config
    OriginalConfig - конфигурация максимально приближенная к стандартному
    slog.TextHandler "из коробки" и совместимая с некоторыми проектами

func SetupOriginalConfig() Config
    SetupOriginalConfig устанавливает конфигурацию логгера максимально близкую
    к стандартному slog.TextHandler "из коробки" и совместимую с некоторыми
    проектами

func (cfg *Config) Getenv(prefix ...string)
    Getenv - обогащает структуру конфигурации логгера данными из переменных
    окружения.

type Fields map[string]any
    Fields - простая обёртка для добавления атрибутов в запись журнала на основе
    карты ключ/значение.

    Ключи с пустыми строками или значениями nil автоматически исключаются.
    При преобразовании в аргументы или атрибуты ключи сортируются по алфавиту
    для детерминированного порядка в выводе.

func (fields Fields) Args() []any
    Args преобразует Fields в последовательность аргументов []any для вызова
    методов типа Log, Info, Debug, With и т.п.

      - Значения nil и пустые ключи исключаются из результата
      - Ключи возвращаются в отсортированном порядке
      - Возвращаемый слайс готов к передаче в ...any-параметр

func (fields Fields) Attrs() []slog.Attr
    Attrs преобразует Fields в последовательность []slog.Attr для вызова
    высокоэффективного slog метода LogAttrs. Значение nil и пустые строки
    исключаются. Атрибуты возвращаются в отсортированном порядке.

func (f Fields) Fields() Fields
    Fields реализует интерфейс FieldsProvider, что позволяет передавать Fields
    напрямую в методы, ожидающие FieldsProvider.

func (fields Fields) Value() slog.Value
    Value преобразует Fields в групповое значение с помощью slog.GroupValue()

type FieldsProvider interface {
	Fields() Fields
}
    FieldsProvider - интерфейс для получения атрибутов в виде ключ/значение.
    Позволяет передавать в методы логирования как готовые карты, так и
    пользовательские типы, реализующие этот интерфейс.

type Flags struct {
	Level                  string // -log-level
	Pipe                   string // -log-pipe
	File                   string // -log-file
	FileMode               string // -log-file-mode
	Format                 string // -log-format
	GoId                   string // -log-goid
	Id                     string // -log-id
	Sum                    string // -log-sum
	SumFull                string // -log-sum-full
	SumChain               string // -log-sum-chain
	SumAlone               string // -log-sum-alone
	Time                   string // -log-time
	TimeUTC                string // -log-time-utc
	TimeMicro              string // -log-time-micro
	TimeFormat             string // -log-time-format
	Src                    string // -log-src
	SrcPkg                 string // -log-src-pkg
	SrcFunc                string // -log-src-func
	Source                 bool   // -log-source
	SrcExt                 string // -log-src-ext
	Color                  string // -log-color
	LevelOff               string // -log-level-off
	RateLimit              string // -log-rate-limit
	RateLimitMaxNum        string // -log-rate-limit-max-num
	RateLimitIntervalMs    string // -log-rate-limit-interval-ms
	RateLimitFlushPeriodMs string // -log-rate-limit-flush-period-ms
	Rotate                 string // -log-rotate
	RotateMaxSize          string // -log-rotate-max-size
	RotateMaxAge           string // -log-rotate-max-age
	RotateMaxBackups       string // -log-rotate-max-backups
	RotateTimeUTC          string // -log-rotate-time-utc
	RotateCompress         string // -log-rotate-compress
}
    Flags - структура управления журналированием на основе опций командной
    строки. Типовое использование:

        flags := xlog.NewFlags() // создать набор опций (*xlog.Flags)
        cfg := xlog.Config{}     // подготовить структуру конфигурации логгера
        xlog.Env(&cfg)           // обогатить cfg переменными окружения
        flag.Parse()             // обогатить flags из опций командной строки
        flags.UpdateConfig(&cfg) // обогатить cfg опциями командной строки

        log := xlog.New(cfg) // создать логгер (*xlog.Logger)
        logger := log.Logger  // получить указатель на *slog.Logger

        log.Notice("Привет, Логгер", "version", "1.0.0")
        mylog := logger.With("app", "helloworld")
        mylog.Info("application started")

func FlagSet(fs *flag.FlagSet, prefix ...string) *Flags
    FlagSet создаёт набор опций командной строки с параметрами логгера для
    заданного flag.FlagSet.

    Данная расширенная версия функции NewFlags может использоваться в
    мультифункциональных приложениях, где апплеты могут иметь индивидуальные
    опции командной строки для настройки собственного логгера.

func NewFlags(prefix ...string) *Flags
    NewFlags создаёт набор опций командной строки с параметрами логгера.
    После создания опций Flags можно использовать стандартный вызов flag.Parse()
    для заполнения полей структуры. Булевы переменные обрабатываются так же как
    и переменные окружения.

    Данная функция вызывает функцию FlagSet с передачей глобального набора
    флагов flag.CommandLine в качестве первого аргумента.

        prefix - опциональный префикс (по умолчанию "log-")

    Приложения могут включить в свой usage-вывод следующий текст:

        -log-level <level>                   - log level (flood/trace/debug/info/notice/warm/error/crit)
        -log-pipe <pipe>                     - log pipe (stdout/stderr/null)
        -log-file <file>                     - log file path
        -log-file-mode <perm>                - log file mode (0640, 0600, 0644)
        -log-format <format>                 - log format (json|prod/text|logfmt/tint|tinted|human/default|std)
        -log-goid <on/off>                   - force on/off goroutine id for each record (goroutine)
        -log-id <on/off>                     - force on/off id (UUID) for each record (logId)
        -log-sum <on/off>                    - force on/off check sum for each record
        -log-sum-full <on/off>               - force on/off calculate full sum for earch record
        -log-sum-chain <on/off>              - force on/off check sum chain
        -log-sum-alone <on/off>              - force on/off add check sum as alone atribute (logSum)
        -log-time <on/off>                   - force on/off timestamp
        -log-time-utc <on/off>               - use UTC time (local by default)
        -log-time-micro <on/off>             - force on/off microseconds in timestamp
        -log-time-format <fmt>               - override tinted log time format (e.g. 15:04:05.999 or timeOnly)
        -log-src <on/off>                    - force on/off log source file name and line number
        -log-src-pkg <on/off>                - force on/off log source directory/file name and line number
        -log-src-func <on/off>               - force on/off log function name
        -log-src-ext <on/off>                - force enable/disable show ".go" extension of source file name
        -log-source                          - force log source info (package/file/function)
        -log-color <on/off>                  - force enable/disable tinted colors (ANSI/Escape)
        -log-level-off <true/false>          - force disable/enable level output
        -log-rate-limit <on/off>             - force enable/disable rate limiter
        -log-rate-limit-max-num <int>        - maximal number of rate limit messages
        -log-rate-limit-interval-ms <ms>     - rate limiter interval [ms]
        -log-rate-limit-flush-period-ms <ms> - rate limiter flush period [ms]
        -log-rotate <on/off>                 - force on/off log rotate
        -log-rotate-max-size <mb>            - rotate max size (begabytes)
        -log-rotate-max-age <days>           - rotate max age (days)
        -log-rotate-max-backups <num>        - rotate max backup files
        -log-rotate-time-utc <yes/no>        - use UTC in rotated names (local by default)
        -log-rotate-compress <on/off>        - on/off compress (gzip)

func (f *Flags) UpdateConfig(cfg *Config)
    UpdateConfig обогащает структуру конфигурации логгера опциями командной
    строки. Если соответствующие опции командной строки не заданы, то поля
    структуры конфигурации cfg не модифицируются.

type HandleFunc func(context.Context, slog.Record) error
    HandlerFunc - это тип основной функции Handle() интерфейса slog.Handler для
    упаковки и отправки записи журнала в заданный канал/файл

type IdHandler struct {
	// Has unexported fields.
}
    IdHandler - это обертка заданного slog.Handler'а для возможности обогащения
    журнала дополнительными атрибутами (goroutine, logId, logSum). Кроме того,
    IdHandler поддерживает Middleware для метода Handle интерфейса slog.Handler.

func NewIdHandler(
	handler slog.Handler, opts *IdOptions, sum uint16,
	mws ...Middleware,
) *IdHandler
    NewIdHandler создает новый Id-хендлер обертку для slog.Handler'а,
    который позволяет добавлять в журнал дополнительные атрибуты "goroutine",
    "logId" (на основе UUID) и "logSum" (при необходимости), а также позволяет
    оборачивать метод Handle() заданного handler'а произвольной цепочной
    Middleware.

        handler - оборачиваемый slog handler
        opts - опции Id-хендлера или nil
        sum - начальное значение контрольной суммы (обычно 0)
        mws - цепочка Middleware для оборачивания метода Handle()

func (h *IdHandler) Enabled(ctx context.Context, level slog.Level) bool
    Метод Enabled() реализует интерфейс slog.Handler

func (h *IdHandler) Handle(ctx context.Context, r slog.Record) error
    Handle() является методом интерфейса slog.Handler

func (h *IdHandler) WithAttrs(attrs []slog.Attr) slog.Handler
    Метод WithAttrs() реализует интерфейс slog.Handler

func (h *IdHandler) WithGroup(name string) slog.Handler
    Метод WithGroup() реализует интерфейс slog.Handler

type IdOptions struct {

	// Добавить в журнал идентификатор горутины ("goroutine")
	GoId bool `json:"go-id"`

	// Добавлять UUID идентификатор к каждой записи в журнале ("logId")
	LogId bool `json:"log-id"`

	// Добавить подсчёт контрольной суммы (КС)
	AddSum bool `json:"add-sum"`

	// Вычислять контрольную сумму по всем атрибутам рекурсивно
	SumFull bool `json:"sum-full"`

	// Включить в расчет контрольной суммы метку времени
	SumTime bool `json:"sum-time"`

	// Подсчет контрольной суммы с учётом предыдущей записи
	SumChain bool `json:"sum-chain"`

	// Не упаковать КС в последний байт UUID, а добавить ключ "LogSum"
	SumAlone bool `json:"sum-alone"`
}
    Структура конфигурации для IdHandler'а

type Level slog.Level
    Level описывает уровень логирования. Указатель на Level соответствует
    интерфейсу slog.Leveler. Метод String предоставляет уровень в форме метки
    журнала.

func (l *Level) Level() slog.Level
    Level возвращает slog.Level. Метод интерфейса slog.Leveler.

func (level Level) String() string
    String преобразует уровень логирования к строке/метке для представления в
    журнале ("INFO", "ERROR" и др.) в стиле slog подобно одноименному методам
    String() типов slog.Level/slog.LevelVar. Поддерживаются дополнительные
    уровни (TRACE, NOTICE, CRIT и др.). Для неизвестных уровней может быть
    вывод вида DEBUG-2 или INFO+1. Поведение копирует метод String для типа
    slog.Level, но добавляет новые уровни.

type Logger struct {

	// Logger - указатель на стандартный slog-логгер.
	// Допустимо (и рекомендуется) использовать сигнатуры стандартного
	// пакета "log/slog" при организации процесса логгирования в приложениях,
	// потому именно данный указатель является основной целью функций (фабрик)
	// инициализирующих структуру Logger.
	*slog.Logger

	// Level - структура для безопасного управления уровнем логирования.
	// Для изменения уровня логирования в процессе
	// выполнения программы может использоваться её метод Set().
	// Метод Level() возвращает текущий уровень логирования.
	Level *slog.LevelVar

	// Writer - это обобщенный интерфейс писателя логов.
	// Данный интерфейс имеет метод Rotate() который может
	// использоваться для принудительной ротации логов в приложении,
	// например, по сигналу SIGHUP.
	// Метод IsRotatable() возвращает признак возможности ротации файла журнала.
	// Интерфейс содержит так же стандартный метод Write(),
	// который может использоваться для прямой записи в канал и/или
	// в файл журнала.
	// Пакет имеет фабрику для данных интерфейсов NewWriter().
	Writer
}
    Logger описывает полную структуру управления логгером.

func Current() *Logger
    Current возвращает текущий (глобальный) логгер

func Default() *Logger
    Default() создает логгер по умолчанию на основе первородного slog логгера
    по умолчанию (без каких-либо опций, с выводом туда же, куда пишет slog по
    умолчанию - в stderr), но с возможностью управления уровнем логирования.

func FromSlog(logger *slog.Logger) *Logger
    FromSlog создает X-logger из *slog.Logger. У результирующего "суррогатного"
    логгера нет возможности изменять уровень логирования, но можно использовать
    его "сахарные" методы типа Trace() или Noticef().

func New(cfg Config, mws ...Middleware) *Logger
    New - создаёт новый X-logger на основе заданной структуры конфигурации
    Config с возможностью вывода журнала в заданный канал (stdout/stderr)
    и/или с записью журнала в заданный файл с возможностью ротации (при
    необходимости), с формированием журнала в заданном формате (JSON/Text).
    Функция является простой надстройкой над NewWriter() и NewEx().

        cfg - обобщенная конфигурация логгера
        mws - обёртки (middleware) для метода Handle() интерфейса slog.Handler

func NewEx(cfg Config, writer Writer, mws ...Middleware) *Logger
    NewEx - создаёт новый X-logger на основе заданной структуры конфигурации
    Config с выдачей журнала через заданный Writer. Поля Pipe и File структуры
    cfg при этом игнорируются, направления вывода журнала определяются только
    заданным writer. Может быть задана произвольная цепочка Middleware.

        cfg - обобщенная конфигурация логгера
        writer - заданный писатель логов (в т.ч. возможно с ротацией)
        mws - обёртки (middleware) для метода Handle() интерфейса slog.Handler

func NewNop() *Logger
    NewNop возвращает логгер, который игнорирует все записи на любом уровне.
    Полезно для тестов или полного отключения логирования. Методы WithXXX для
    Nop логгера не имеют смысла.

func NewWithWriter(cfg Config, writer io.Writer, mws ...Middleware) *Logger
    NewWithWriter - создаёт новый X-logger на основе заданной структуры
    конфигурации Config с возможностью вывода журнала в заданный канал
    (stdout/stderr) и/или с записью журнала в заданный файл с возможностью
    ротации (при необходимости), с формированием журнала в заданном формате
    (JSON/Text), а если указан writer, то с отправкой журналов в заданный
    io.Writer. Функция является простой надстройкой над NewWriter() и NewEx().

        cfg - обобщенная конфигурация логгера
        writer - заданный писатель логов
        mws - обёртки (middleware) для метода Handle() интерфейса slog.Handler

func With(args ...any) *Logger
    With создает дочерний логгер с добавлением заданных атрибутов на основе
    глобального логгера

func WithAttrs(attrs []slog.Attr) *Logger
    WithAttrs создает дочерний логгер с добавлением заданных атрибутов на основе
    глобального логгера

func WithFields(fields ...FieldsProvider) *Logger
    WithFields создает дочерний логгер с добавлением заданных атрибутов на
    основе глобального логгера

        fields - интерфейс для получения дополнительных атрибутов

func WithGroup(name string) *Logger
    WithGroup создает дочерний логгер с добавлением группы на основе глобального
    логгера

func WithLogValuer(
	valuer slog.LogValuer, groups ...string) *Logger
    WithLogValuer создаёт дочерний логгер с атрибутами из LogValuer на основе
    логгера по умолчанию. Это дополнительный метод обогащения логгера для любых
    типов, реализующих slog.LogValuer.

func WithMiddleware(mws ...Middleware) *Logger
    WithMiddleware создает дочерний логгер с добавлением Middleware на основе
    глобального логгера

func (log *Logger) Alert(msg string, args ...any)
    Alert логирует на уровне LevelAlert

    Пример: log.Alert("message", "key", value)

func (log *Logger) AlertContext(ctx context.Context, msg string, args ...any)
    AlertContext логирует на уровне LevelAlert с передачей контекста

    Пример: log.AlertContext(ctx, "message", "key", value)

func (log *Logger) Alertf(format string, args ...any)
    Alertf логирует форматированное сообщение на уровне Alert. Использует
    синтаксис форматирования как в fmt.Printf.

    Пример: log.Alertf("user %s logged in", username)

func (log *Logger) AlertfContext(ctx context.Context, format string, args ...any)
    AlertfContext логирует форматированное сообщение на уровне LevelAlert с
    передачей контекста

    Пример: log.AlertfContext(ctx, "user %s logged in", username)

func (log *Logger) Crit(msg string, args ...any)
    Crit логирует на уровне LevelCrit

    Пример: log.Crit("message", "key", value)

func (log *Logger) CritContext(ctx context.Context, msg string, args ...any)
    CritContext логирует на уровне LevelCrit с передачей контекста

    Пример: log.CritContext(ctx, "message", "key", value)

func (log *Logger) Critf(format string, args ...any)
    Critf логирует форматированное сообщение на уровне Crit. Использует
    синтаксис форматирования как в fmt.Printf.

    Пример: log.Critf("user %s logged in", username)

func (log *Logger) CritfContext(ctx context.Context, format string, args ...any)
    CritfContext логирует форматированное сообщение на уровне LevelCrit с
    передачей контекста

    Пример: log.CritfContext(ctx, "user %s logged in", username)

func (log *Logger) Debug(msg string, args ...any)
    Debug логирует на уровне LevelDebug

    Пример: log.Debug("message", "key", value)

func (log *Logger) DebugContext(ctx context.Context, msg string, args ...any)
    DebugContext логирует на уровне LevelDebug с передачей контекста

    Пример: log.DebugContext(ctx, "message", "key", value)

func (log *Logger) Debugf(format string, args ...any)
    Debugf логирует форматированное сообщение на уровне Debug. Использует
    синтаксис форматирования как в fmt.Printf.

    Пример: log.Debugf("user %s logged in", username)

func (log *Logger) DebugfContext(ctx context.Context, format string, args ...any)
    DebugfContext логирует форматированное сообщение на уровне LevelDebug с
    передачей контекста

    Пример: log.DebugfContext(ctx, "user %s logged in", username)

func (log *Logger) Emerg(msg string, args ...any)
    Emerg логирует на уровне LevelEmerg

    Пример: log.Emerg("message", "key", value)

func (log *Logger) EmergContext(ctx context.Context, msg string, args ...any)
    EmergContext логирует на уровне LevelEmerg с передачей контекста

    Пример: log.EmergContext(ctx, "message", "key", value)

func (log *Logger) Emergf(format string, args ...any)
    Emergf логирует форматированное сообщение на уровне Emerg. Использует
    синтаксис форматирования как в fmt.Printf.

    Пример: log.Emergf("user %s logged in", username)

func (log *Logger) EmergfContext(ctx context.Context, format string, args ...any)
    EmergfContext логирует форматированное сообщение на уровне LevelEmerg с
    передачей контекста

    Пример: log.EmergfContext(ctx, "user %s logged in", username)

func (log *Logger) Error(msg string, args ...any)
    Error логирует на уровне LevelError

    Пример: log.Error("message", "key", value)

func (log *Logger) ErrorContext(ctx context.Context, msg string, args ...any)
    ErrorContext логирует на уровне LevelError с передачей контекста

    Пример: log.ErrorContext(ctx, "message", "key", value)

func (log *Logger) Errorf(format string, args ...any)
    Errorf логирует форматированное сообщение на уровне Error. Использует
    синтаксис форматирования как в fmt.Printf.

    Пример: log.Errorf("user %s logged in", username)

func (log *Logger) ErrorfContext(ctx context.Context, format string, args ...any)
    ErrorfContext логирует форматированное сообщение на уровне LevelError с
    передачей контекста

    Пример: log.ErrorfContext(ctx, "user %s logged in", username)

func (log *Logger) Fatal(msg string, args ...any)
    Fatal логирует на уровне LevelFatal

    Пример: log.Fatal("message", "key", value)

func (log *Logger) FatalContext(ctx context.Context, msg string, args ...any)
    FatalContext логирует на уровне LevelFatal с передачей контекста

    Пример: log.FatalContext(ctx, "message", "key", value)

func (log *Logger) Fatalf(format string, args ...any)
    Fatalf логирует форматированное сообщение на уровне Fatal. Использует
    синтаксис форматирования как в fmt.Printf.

    Пример: log.Fatalf("user %s logged in", username)

func (log *Logger) FatalfContext(ctx context.Context, format string, args ...any)
    FatalfContext логирует форматированное сообщение на уровне LevelFatal с
    передачей контекста

    Пример: log.FatalfContext(ctx, "user %s logged in", username)

func (log *Logger) Flood(msg string, args ...any)
    Flood логирует на уровне LevelFlood

    Пример: log.Flood("message", "key", value)

func (log *Logger) FloodContext(ctx context.Context, msg string, args ...any)
    FloodContext логирует на уровне LevelFlood с передачей контекста

    Пример: log.FloodContext(ctx, "message", "key", value)

func (log *Logger) Floodf(format string, args ...any)
    Floodf логирует форматированное сообщение на уровне Flood. Использует
    синтаксис форматирования как в fmt.Printf.

    Пример: log.Floodf("user %s logged in", username)

func (log *Logger) FloodfContext(ctx context.Context, format string, args ...any)
    FloodfContext логирует форматированное сообщение на уровне LevelFlood с
    передачей контекста

    Пример: log.FloodfContext(ctx, "user %s logged in", username)

func (log *Logger) GetLevel() slog.Level
    GetLevel возвращает текущий уровень логирования - обёртка для вызова
    c.Leveler.Level()

func (log *Logger) Info(msg string, args ...any)
    Info логирует на уровне LevelInfo

    Пример: log.Info("message", "key", value)

func (log *Logger) InfoContext(ctx context.Context, msg string, args ...any)
    InfoContext логирует на уровне LevelInfo с передачей контекста

    Пример: log.InfoContext(ctx, "message", "key", value)

func (log *Logger) Infof(format string, args ...any)
    Infof логирует форматированное сообщение на уровне Info. Использует
    синтаксис форматирования как в fmt.Printf.

    Пример: log.Infof("user %s logged in", username)

func (log *Logger) InfofContext(ctx context.Context, format string, args ...any)
    InfofContext логирует форматированное сообщение на уровне LevelInfo с
    передачей контекста

    Пример: log.InfofContext(ctx, "user %s logged in", username)

func (log *Logger) IsRotatable() bool
    IsRotatable возвращает признак возможности ротации файла журнала

func (log *Logger) Log(
	ctx context.Context,
	level slog.Level, msg string, args ...any) error
    Log записывает сообщение в структурированный журнал с заданным уровнем и
    заданным контекстом

func (log *Logger) LogAttrs(
	ctx context.Context,
	level slog.Level, msg string, attrs ...slog.Attr) error
    LogAttrs записывает сообщение с атрибутами в структурированный журнал с
    заданным уровнем и заданным контекстом

func (log *Logger) Logf(
	level slog.Level, format string, args ...any) error
    Logf записывает сообщение в журнал с заданным уровнем журналирования с
    традиционным форматированием в стиле fmt.Printf

func (log *Logger) LogfContext(
	ctx context.Context,
	level slog.Level, format string, args ...any) error
    LogfContext записывает сообщение в журнал с заданным уровнем журналирования
    с традиционным форматированием в стиле fmt.Printf с передачей контекста

func (log *Logger) Notice(msg string, args ...any)
    Notice логирует на уровне LevelNotice

    Пример: log.Notice("message", "key", value)

func (log *Logger) NoticeContext(ctx context.Context, msg string, args ...any)
    NoticeContext логирует на уровне LevelNotice с передачей контекста

    Пример: log.NoticeContext(ctx, "message", "key", value)

func (log *Logger) Noticef(format string, args ...any)
    Noticef логирует форматированное сообщение на уровне Notice. Использует
    синтаксис форматирования как в fmt.Printf.

    Пример: log.Noticef("user %s logged in", username)

func (log *Logger) NoticefContext(ctx context.Context, format string, args ...any)
    NoticefContext логирует форматированное сообщение на уровне LevelNotice с
    передачей контекста

    Пример: log.NoticefContext(ctx, "user %s logged in", username)

func (log *Logger) Panic(msg string, args ...any)
    Panic логирует на уровне LevelPanic

    Пример: log.Panic("message", "key", value)

func (log *Logger) PanicContext(ctx context.Context, msg string, args ...any)
    PanicContext логирует на уровне LevelPanic с передачей контекста

    Пример: log.PanicContext(ctx, "message", "key", value)

func (log *Logger) Panicf(format string, args ...any)
    Panicf логирует форматированное сообщение на уровне Panic. Использует
    синтаксис форматирования как в fmt.Printf.

    Пример: log.Panicf("user %s logged in", username)

func (log *Logger) PanicfContext(ctx context.Context, format string, args ...any)
    PanicfContext логирует форматированное сообщение на уровне LevelPanic с
    передачей контекста

    Пример: log.PanicfContext(ctx, "user %s logged in", username)

func (log *Logger) Rotate() error
    Rotate производит ротацию файла журнала (если это возможно) - обёртка
    для вызова c.Writer.Rotable()/c.Writer.Rotate(). К примеру, в реальных
    приложениях возможна организация ротации логов по сигналу SIGHUP.

func (log *Logger) SetLevel(level slog.Level)
    SetLevel обновляет уровень логирования - обёртка для вызова log.Level.Set()

func (log *Logger) Slog() *slog.Logger
    Slog возвращает текущий указатель *slog.Logger

func (log *Logger) Trace(msg string, args ...any)
    Trace логирует на уровне LevelTrace

    Пример: log.Trace("message", "key", value)

func (log *Logger) TraceContext(ctx context.Context, msg string, args ...any)
    TraceContext логирует на уровне LevelTrace с передачей контекста

    Пример: log.TraceContext(ctx, "message", "key", value)

func (log *Logger) Tracef(format string, args ...any)
    Tracef логирует форматированное сообщение на уровне Trace. Использует
    синтаксис форматирования как в fmt.Printf.

    Пример: log.Tracef("user %s logged in", username)

func (log *Logger) TracefContext(ctx context.Context, format string, args ...any)
    TracefContext логирует форматированное сообщение на уровне LevelTrace с
    передачей контекста

    Пример: log.TracefContext(ctx, "user %s logged in", username)

func (log *Logger) Warn(msg string, args ...any)
    Warn логирует на уровне LevelWarn

    Пример: log.Warn("message", "key", value)

func (log *Logger) WarnContext(ctx context.Context, msg string, args ...any)
    WarnContext логирует на уровне LevelWarn с передачей контекста

    Пример: log.WarnContext(ctx, "message", "key", value)

func (log *Logger) Warnf(format string, args ...any)
    Warnf логирует форматированное сообщение на уровне Warn. Использует
    синтаксис форматирования как в fmt.Printf.

    Пример: log.Warnf("user %s logged in", username)

func (log *Logger) WarnfContext(ctx context.Context, format string, args ...any)
    WarnfContext логирует форматированное сообщение на уровне LevelWarn с
    передачей контекста

    Пример: log.WarnfContext(ctx, "user %s logged in", username)

func (log *Logger) With(args ...any) *Logger
    With создает дочерний логгер с добавлением заданных атрибутов. Метод
    аналогичен методу With для *slog.Logger.

func (log *Logger) WithAttrs(attrs []slog.Attr) *Logger
    WithAttrs создает дочерний логгер с добавлением заданных атрибутов. Атрибуты
    добавляются через slog.Handler.WithAttrs.

func (log *Logger) WithFields(fields ...FieldsProvider) *Logger
    WithFields создает дочерний логгер с добавлением заданных атрибутов

        fields - интерфейс для получения дополнительных атрибутов

func (log *Logger) WithGroup(name string) *Logger
    WithGroup создает дочерний логгер с добавлением группы. Метод аналогичен
    методу WithGroup для *slog.Logger.

func (log *Logger) WithLogValuer(
	valuer slog.LogValuer, groups ...string) *Logger
    WithLogValuer создаёт дочерний логгер с атрибутами из LogValuer.
    Это дополнительный метод обогащения логгера для любых типов, реализующих
    slog.LogValuer. Если valuer == nil, возвращается исходный логгер без
    изменений. Пустые группы игнорируются

func (log *Logger) WithMiddleware(mws ...Middleware) *Logger
    WithMiddleware создает дочерний логгер с добавлением Middleware

type Middleware func(next HandleFunc) HandleFunc
    Middleware - описывает тип функции для построения обёрток для
    slog.Handler'ов (т.н. middleware)

func NewMiddleware(mwf MiddlewareFunc) Middleware
    NewMiddleware создает новый Middleware на основе заданного метода-обёртки с
    использованием замыканий

        mwf - метод обёртки типа MiddlewareFunc

func NewMiddlewareForError(logErr *Logger) Middleware
    Пример Middleware, который все сообщения с ошибками (с атрибутом "err")
    дополнительно направляет в заданный логгер. Данная функция приведена скорее
    для примера использования Middleware, чем для практического применения.

func NewMiddlewareMulti(log *Logger) Middleware
    Пример Middleware, который дублирует вывод записей в дополнительный логгер
    (имитация режима "Multi Handler")

        log - дополнительный логгер в который направляются сообщения

func NewMiddlewareNoPasswd(passwdKeys ...string) Middleware
    NewMiddlewareNoPasswd - middleware, который заменяет значения атрибутов с
    "секретными" ключами на "********" (SPEC B2).

        passwdKeys - ключи атрибутов (регистр не важен); если список не задан,
                     используются DefaultPasswdKeys (password, passwd, pwd,
                     secret, token).

    Скрываются значения строкового и целочисленного типов; остальные типы
    (например, структуры) не изменяются, чтобы не терять структуру записи.

        passwdKeys - набор имен атрибутов, для которых нужно скрыть значения в журнале

    Пример:

        mw := NewMiddlewareNoPasswd("password", "secret", "pin")

func NewMiddlewareRateLimit(cfg RateLimitConfig) Middleware
    NewMiddlewareRateLimit возвращает Middleware для реализации ограничителя
    большого числа повторяющихся в журнале сообщений т.н. RateLimiter'а.

    Определение повторов сообщений производится по уровню логированию (level) и
    тексту сообщения (msg).

        cfg - конфигурация RateLimiter'а

func NewMiddlewareWithFields(fields FieldsProvider) Middleware
    Пример Middleware, который добавляет (в начало) записи заданные
    дополнительные поля. Пример не корректно работает с группами - все поля
    добавляются в последнюю открытую группу. Данная функция приведена скорее для
    примера использования Middleware, чем для практического применения.

type MiddlewareFunc func(
	ctx context.Context, r slog.Record,
	next HandleFunc) error
    MiddlewareFunc - описывает метод обёртку для построения Middleware

    Функция может обрабатывать входные значение ctx и r, после чего может
    вызывать следующий в цепочке Middleware или Handle.

type MiddlewareHandler struct {
	// Has unexported fields.
}
    Вспомогательная обёртка для создания Handler'ов с Middleware

func NewMiddlewareHandler(handler slog.Handler, mws ...Middleware) *MiddlewareHandler
    Создать обертку MiddlewareHandler'а с заданными middleware(s)

func (h *MiddlewareHandler) Enabled(ctx context.Context, level slog.Level) bool
    Enabled() требуется для интерфейса slog.Handler

func (h *MiddlewareHandler) Handle(ctx context.Context, r slog.Record) error
    Handle() требуется для интерфейса slog.Handler

func (h *MiddlewareHandler) WithAttrs(attrs []slog.Attr) slog.Handler
    WithAttrs() требуется для интерфейса slog.Handler

func (h *MiddlewareHandler) WithGroup(name string) slog.Handler
    WithGroup() требуется для интерфейса slog.Handler

type MultiWriter []io.Writer
    MultiWriter - это обёртка для io.Writer для направления журналов по
    нескольким направлениям. Может использоваться, если необходимо отправлять
    журналы по нескольким направлениям одновременно (например syslog + NATS).

func NewMultiWriter() MultiWriter
    NewMultiWriter создает "пустой" MultiWriter. Далее в MultiWriter могут быть
    добавлены io.Writer'а с помощью метода Add.

func (mw *MultiWriter) Add(w io.Writer)
    Add добавляет заданный io.Writer в MultiWriter

func (mw MultiWriter) Write(data []byte) (n int, err error)
    Write реализует интерфейс io.Writer для MultiWriter'а. Производится
    последовательная запись данных data во все io.Writer'ы MultiWriter'а.
    Ошибки не возвращаются.

type RateLimitConfig struct {

	// Деактивировать Rate Limiter (по умолчанию активирован)
	Disable bool `yaml:"disable" json:"disable"`

	// Максимальное число сообщение с однотипным level/msg допустимое
	// за заданное время.
	// Нулевое значение по умолчанию соответствует 100 шт сообщений.
	// Чем большее число задано, тем больше оперативной памяти потребуется
	// для работы ограничителя при группировке сообщений.
	MaxNum int `yaml:"max-num" json:"maxNum"`

	// Временной интервал (размер временного скользящего окна) в течение
	// которого однотипные сообщение до MaxNum штук не группируются,
	// задается в миллисекундах.
	// Нулевое значение по умолчанию принимается за интервал в 1000 мс.
	IntervalMs int `yaml:"interval-ms" json:"intervalMs"`

	// Период проверки и выброса в журнал сгруппированных сообщений,
	// необходимый для того, чтобы сгруппированные сообщения своевременно
	// попадали в журнал в условиях, когда других сообщений нет,
	// задается в миллисекундах.
	//
	// Нулевое значение по умолчанию принимается за интервал в 5000 мс.
	//
	// При задании отрицательного значения таймер проверки не создается
	// и сгруппированные сообщения попадают в журнал в момент формирования
	// новых записей (сгруппированные выдаются перед).
	FlushPeriodMs int `yaml:"flush-period-ms" json:"flushPeriodMs"`
}
    Настройка ограничителя вывода в журнал большого числа сходных сообщений за
    единицу времени, т.н. Rate Limiter.

    Для параметров MaxNum и IntervalMs при активации функции ограничителя по
    умолчанию используются значения 100 и 1000 соответственно, что соответствует
    ограничению однотипных сообщений на уровне 100 шт/сек.

    Однотипными сообщениями считаются сообщения с одинаковым уровнем логирования
    (level) и одинаковым сообщением (msg).

    При превышении заданного лимита однотипные сообщение "группируются" путем
    объединения всех заданных атрибутов общий key/value список (последние
    значения переписывают более ранние) и добавляется дополнительный атрибут
    `repeated` целого типа, который указывает сколько сообщений было объединено
    в одно. В качестве метки времени сообщения передается время последнего
    сообщения.

    Данный Rate Limiter не ограничивает сообщения с разными строками сообщений.
    Другими словами, при использовании сахарных методов типа Infof/Errorf
    логгера, если у сообщений будет меняться основная строка, то такие сообщения
    не будут считаться однотипными. В целом этот эффект может использоваться
    и тогда, когда требуется обойти работу ограничителя для особо важной
    последовательности событий (в этом случае в текст сообщения нужно добавить
    изменяющуюся уникальную часть).

type RotateConfig struct {

	// Включить ротацию логов.
	// По умолчанию (если задан false) ротация отключена.
	Enable bool `yaml:"enable" json:"enable"`

	// Максимальный размер файла журнала в мегабайтах до его ротации.
	// По умолчанию (если задан 0) - 10 мегабайт.
	MaxSize int `yaml:"max-size" json:"max-size"`

	// Максимальное количество дней для хранения старых файлов журнала зависит от
	// временной метки, закодированной в их имени. Обратите внимание, что день
	// определяется как 24 часа и могут не совсем соответствовать календарным
	// дням из-за перехода на летнее время, високосных секунд и т.д.
	// По умолчанию (если задано 0), то  старые файлы журналов после ротации
	// не удаляются в зависимости от возраста.
	//
	// На практике рекомендуется задать значение около 10 дней.
	MaxAge int `yaml:"max-age" json:"max-age"`

	// Максимальное количество сохраняемых старых файлов журналов.
	// По умолчанию (если задано 0), то сохраняются все старые файлы
	// журналов (хотя MaxAge все равно может привести к их удалению).
	//
	// На практике рекомендуется задать ограничение, например в 100.
	MaxBackups int `yaml:"max-backups" json:"max-backups"`

	// TimeUTC определяет, используется ли время UTC для форматирования
	// временных меток в именах ротируемых файлов. По умолчанию (пустой
	// конфиг, DefaultConfig) TimeUTC=false - локальное время (единообразно
	// с меткой журнала); true переключает имена резервных копий на UTC.
	TimeUTC bool `yaml:"time-utc" json:"time-utc"`

	// Compress определяет, следует ли сжимать ротируемые файлы журнала
	// с помощью gzip. По умолчанию (если задано false) сжатие не выполняется.
	Compress bool `yaml:"compress" json:"compress"`
}
    Параметры ротации файлов журналов (унаследовано от lumberjack). См.
    https://github.com/natefinch/lumberjack Структура встроена в структуру
    конфигурации Config.

type Stringer interface {
	String() string
}
    Типы данных, соответствующие данному интерфейсу выводятся с помощью
    метода String() без рефлексии с помощью функции Sprint() при использовании
    TintHandler

type TintHandler struct {
	// Has unexported fields.
}
    TintHandler - это минималистский slog.Handler с подсветкой
    на основе исходных текстов "github.com/lmittmann/tint"
    (https://github.com/lmittmann/tint/blob/main/handler.go).

    Особенности исходного проекта:
      - MIT License
      - отсутствие зависимостей (только slog)
      - компактный выходной формат схож с zerolog.ConsoleWriter и
        slog.TextHandler
      - "тонирование" меток и ключей атрибутов
      - подсветка ошибок
      - всю подсветку на основе ANSI символов можно отключить
      - поддержка `ReplaceAttr` как у slog.TextHandler/slog.JSONHandler

    Что изменено в рамках данного проекта:
      - упрощена подкраска ошибок
      - добавлен вывод имени пакета/функции (по опциям: sourcePkg/source/Func)
      - есть возможность отключить метку уровня (noLevel)
      - добавлена возможность исключения вывода расширения файла ".go"
      - добавлена возможность вывода метки времени в UTC
      - добавлена возможность вывода вложенных структур, в т.ч. по указателям
        (см. функцию Sprint())
      - несколько улучшено представление чисел с плавающей точкой в журнале (как
        в JSON)
      - время в атрибутах выводится в формате time.RFC3339Nano (а не просто как
        t.String())

func NewTintHandler(w io.Writer, opts *TintOptions) *TintHandler
    NewTintHandler создает новый Tinted хендлер

func (h *TintHandler) Enabled(_ context.Context, level slog.Level) bool
    Enabled - метод интерфейса slog.Handler

func (h *TintHandler) FormatString(r slog.Record) string
    FormatString производит форматирование записи журнала в простую строку.
    Данный метод не требуется для реализации интерфейса slog.Handler и является
    дополнительной функцией.

func (h *TintHandler) Handle(ctx context.Context, r slog.Record) error
    Handle() - метод интерфейса slog.Handler

func (h *TintHandler) WithAttrs(attrs []slog.Attr) slog.Handler
    WithAttrs - метод интерфейса slog.Handler

func (h *TintHandler) WithGroup(name string) slog.Handler
    WithGroup - метод интерфейса slog.Handler

type TintLevel slog.Level
    TintLevel описывает уровень логирования. Указатель на Level соответствует
    интерфейса slog.Leveler. Метод String() выводит строку уровня с Ansi
    подсветкой.

func (l *TintLevel) Level() slog.Level
    Level возвращает slog.Level. Метод интерфейса slog.Leveler.

func (level TintLevel) String() string
    String преобразует уровень логирования к строке/метке для представления
    в журнале с применением Escape/Ansi символов подсветки. Используется в
    TintHandler'е, если в структуре конфигурации Config заданы Format="tinted"
    и Color=true. Поддерживаются дополнительные уровни (FLOOD, EMERG, ALERT и
    др.).

type TintOptions struct {

	// Управление уровнем журналирования
	// (по умолчанию DefaultLevel=slog.LevelInfo).
	// Сообщения ниже заданного уровня не выводятся в журнал.
	Level slog.Leveler

	// Добавить ссылки на исходный код (файл:строка)
	AddSource bool

	// Добавить имя пакета к имени файла исходного текста (пакет/файл:строка)
	SourcePkg bool

	// Добавить имя функций/методов
	SourceFunc bool

	// Удалить расширение ".go" из имени файла
	NoExt bool

	// Отключить вывод метки уровня журналирования
	NoLevel bool

	// Отключить подсветку и исключить вывод ANSI/Escape символов
	NoColor bool

	// Выводить метку времени в UTC
	TimeUTC bool

	// Формат метки времени
	TimeFormat string

	// Функция "хук" для подмены атрибутов перед формированием
	// записей в журнале.
	// См. https://pkg.go.dev/log/slog#HandlerOptions for details.
	ReplaceAttr func(groups []string, attr slog.Attr) slog.Attr
}
    TintOptions - структура конфигурации для создания TintHandler'а

type Writer interface {
	IsRotatable() bool // проверить возможность ротации
	Rotate() error     // выполнить ротацию журнала (если она возможна)
	Close() error      // закрыть файл журнала
	io.Writer          // интерфейс со стандартным методом Write([]byte) (int, error)
}
    Writer - обобщенный интерфейс писателя логов (с ротацией или без,
    с дублированием журнала на stdout/stderr или без, с выдачей в кастомный
    io.Writer или без).

func NewWriter(
	pipeName, fileName, mode string, rotate *RotateConfig,
	writer io.Writer) Writer
    NewWriter создаёт писатель логов с интерфейсом Writer на основе заданных
    параметров логирования.

        pipeName - имя канала ("stdout", "stderr", "nil" или пустая строка)
        fileName - имя файла журнала или пустая строка
        mode - режим доступа к файлу или пустая строка (например "0644" или "0660")
        rotate - параметры ротации файла журнала или nil
        writer - кастомный io.Writer или nil

    Возвращаемый Writer осуществляет вывод логов по нескольким направлениям в
    зависимости от заданных параметров (от нуля до трех направлений). Возможны
    следующие направления:

     1. Канал (pipe): stdout или stderr
     2. Файл журнала (file) с ротацией или без
     3. Кастомный io.Writer

    Данная фабрика может возвращать 12 типов различных реализаций интерфейса
    Writer: от писателя в "/dev/null" до писателя в три направления.

    При записи в канал (stdout, stderr) строки журнала завершаются символами
    "\r\n" вместо "\n", что позволяет выводить журнал на raw терминалы что
    иногда бывает важно.

