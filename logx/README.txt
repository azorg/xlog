package logx // import "github.com/azorg/xlog/v3/logx"

Package logx предоставляет лёгкую и выразительную надстройку над стандартным
пакетом log/slog для структурированного логирования.

Тип Logger реализует исключительно фронтенд-обёртку над slog.Logger.

# Возможности

Пакет logx расширяет стандартный slog следующими возможностями:
  - Дополнительные уровни логирования: Trace, Notice, Crit, Alert, Emerg, Fatal,
    Panic
  - Сигнатуры методов With, WithGroup, Log аналогичны методам *slog.Logger
  - Удобные "сахарные" методы: Info(), Errorf(), WithFields() и др.
  - Хелперы без аллокаций: Err(), String(), Int(), Bool()
  - Тип Fields для структурированного логирования ключ/значение с автоматической
    сортировкой и фильтрацией пустых значений
  - Два стиля API: глобальные функции и экземплярные методы с идентичным
    интерфейсом

# Требования

  - Go 1.27+ (используется пакет log/slog; модуль xlog/v3)

# Сгенерированные методы

Для каждого уровня логирования автоматически генерируются:
  - Метод экземпляра: Logger.Level(msg, args...)
  - Метод с контекстом: Logger.LevelContext(ctx, msg, args...)
  - Глобальная функция: logx.Level(msg, args...)
  - Глобальная с контекстом: logx.LevelContext(ctx, msg, args...)
  - Форматированные версии: Logger.Levelf(format, args...)
  - Форматированные с контекстом: Logger.LevelfContext(ctx, format, args...)
  - Глобальные форматированные: logx.Levelf(format, args...)
  - Глобальные форматированные с контекстом: logx.LevelfContext(ctx, format,
    args...)

Доступные уровни:
  - Flood, Trace, Debug, Info, Notice, Warn, Error, Crit, Alert, Emerg, Fatal,
    Panic

# Пример

    log := logx.Default().With("app", "server")
    log.InfoContext(ctx, "server started", "port", 8080)
    log.DebugfContext(ctx, "user %s logged in", username)

См. также сгенерированную документацию в файле "api_generated.go".

# Быстрый старт

    // Использование глобального логгера
    logx.Info("сервер запущен", "port", 8080)
    logx.Error("ошибка подключения", logx.Fields{"host": addr, "err": err})

    // Создание логгера с контекстом
    log := logx.Default().WithFields(logx.Fields{"module": "auth"})
    log.Trace("токен проверен", "user_id", uid)

    // Условные атрибуты (пропускаются пустые значения)
    logx.Info("запрос",
    	logx.String("trace_id", traceID),
    	logx.Err(err), // не добавится, если err == nil
    )

    // Кастомный хендлер
    h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
    log := logx.New(slog.New(h))

# Принципы проектирования

  - Минимальный оверхед: Logger - это struct{ *slog.Logger } (8 байт на amd64)
  - Без ломающих изменений: все методы *slog.Logger доступны через встраивание
  - Явный контекст: методы, требующие context, принимают его первым аргументом
  - Без магии: "сахарные" методы - тонкие обёртки, легко трассируются и
    тестируются

# Уровни логирования

    logx.LevelAll    = slog.Level(-20) // ALL    (-20) [включить все сообщения]
    logx.LevelFlood  = slog.Level(-12) // FLOOD  (-12) [избыточные отладочные сообщения]
    logx.LevelTrace  = slog.Level(-8)  // TRACE  (-8)  [подробная трассировка]
    logx.LevelDebug  = slog.LevelDebug // DEBUG  (-4)  [обычная отладка или опытная эксплуатация]
    logx.LevelInfo   = slog.LevelInfo  // INFO   (0)   [стандартный уровень логирования]
    logx.LevelNotice = slog.Level(2)   // NOTICE (2)   [особые сообщения]
    logx.LevelWarn   = slog.LevelWarn  // WARN   (4)   [предупреждения]
    logx.LevelError  = slog.LevelError // ERROR  (8)   [ошибки]
    logx.LevelCrit   = slog.Level(10)  // CRIT   (10)  [критическая ошибка]
    logx.LevelAlert  = slog.Level(12)  // ALERT  (12)  [ошибка - требуется немедленное действие]
    logx.LevelEmerg  = slog.Level(14)  // EMERG  (14)  [ошибка - система неработоспособна]
    logx.LevelFatal  = slog.Level(16)  // FATAL  (16)  [ошибка + os.Exit(1)]
    logx.LevelPanic  = slog.Level(18)  // PANIC  (18)  [ошибка + panic()]
    logx.LevelSilent = slog.Level(20)  // SILENT (20)  [отключить все сообщения]

Для продакшена настройте хендлер на фильтрацию уровней:

    logLevel := xlog.ParseLevelOr("trace", slog.LevelInfo)
    opts := &slog.HandlerOptions{Level: logLevel.Level()}
    h := slog.NewJSONHandler(os.Stdout, opts)
    log := logx.New(slog.New(h)).With("service", "name")
    log.Info("init logger", "logLevel", logLevel)

См. также: https://pkg.go.dev/log/slog

# Тестирование

Используйте logx.NewNop() для отключения логирования в тестах, или
перехватывайте вывод через slog.NewTextHandler() на bytes.Buffer.

# Исходные файлы пакета

    api.go           - Основной API: With*, Log, LogAttrs, Logf, ...
    api_generated.go - Сгенерированные "сахарные" методы и функции
    generate.go      - Кодогенератор для api_generated.go
    default.go       - Default()/SetDefault() - обёртка над slog.Default()/slog.SetDefault()
    doc.go           - Документация пакета (godoc)
    fields.go        - Тип Fields, преобразования, LogValue
    helpers.go       - Хелперы: Err, String, Int, Bool
    internal.go      - Внутренние обёртки: logs, logf, logAttrs
    levels.go        - Все доступные уровни логирования
    logger.go        - Тип Logger (встраивание *slog.Logger)
    new.go           - New() - создание с кастомным slog хендлером
    nop.go           - NewNop(), nopHandler - для тестов
    logx_test.go     - Тесты для компонента Logger

CONSTANTS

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

const ErrKey = "err"
    Ключ для ошибки в журнале при использовании обертки Err()


VARIABLES

var FatalFunc func(int) = os.Exit
    FatalFunc - глобальная функция используемая при вызовах FatalXXX. Значение
    по умолчанию - os.Exit, но можно переопределить.


FUNCTIONS

func Alert(msg string, args ...any)
    Alert логирует на уровне LevelAlert в глобальный логгер

    Использует глобальный логгер, установленный через slog.SetDefault() или
    SetDefault().

    Пример: logx.Alert("message", "key", value)

func AlertContext(ctx context.Context, msg string, args ...any)
    AlertContext логирует на уровне LevelAlert в глобальный логгер с
    передачей контекста. Использует глобальный логгер, установленный через
    slog.SetDefault() или SetDefault().

    Пример: logx.AlertContext(ctx, "message", "key", value)

func Alertf(format string, args ...any)
    Alertf логирует форматированное сообщение на уровне LevelAlert в глобальный
    логгер

    Пример: logx.Alertf("user %s logged in", username)

func AlertfContext(ctx context.Context, format string, args ...any)
    AlertfContext логирует форматированное сообщение на уровне LevelAlert в
    глобальный логгер с передачей контекста

    Пример: logx.AlertfContext(ctx, "user %s logged in", username)

func Bool(key string, value bool) slog.Attr
    Bool возвращает slog.Attr, если key != "" и value == true или возвращает
    slog.Attr{} (пустую структуру), который игнорируется большинством
    обработчиков slog при выводе. Данная обёртка позволяет исключить из журнала
    значения false.

func Crit(msg string, args ...any)
    Crit логирует на уровне LevelCrit в глобальный логгер

    Использует глобальный логгер, установленный через slog.SetDefault() или
    SetDefault().

    Пример: logx.Crit("message", "key", value)

func CritContext(ctx context.Context, msg string, args ...any)
    CritContext логирует на уровне LevelCrit в глобальный логгер с
    передачей контекста. Использует глобальный логгер, установленный через
    slog.SetDefault() или SetDefault().

    Пример: logx.CritContext(ctx, "message", "key", value)

func Critf(format string, args ...any)
    Critf логирует форматированное сообщение на уровне LevelCrit в глобальный
    логгер

    Пример: logx.Critf("user %s logged in", username)

func CritfContext(ctx context.Context, format string, args ...any)
    CritfContext логирует форматированное сообщение на уровне LevelCrit в
    глобальный логгер с передачей контекста

    Пример: logx.CritfContext(ctx, "user %s logged in", username)

func Debug(msg string, args ...any)
    Debug логирует на уровне LevelDebug в глобальный логгер

    Использует глобальный логгер, установленный через slog.SetDefault() или
    SetDefault().

    Пример: logx.Debug("message", "key", value)

func DebugContext(ctx context.Context, msg string, args ...any)
    DebugContext логирует на уровне LevelDebug в глобальный логгер с
    передачей контекста. Использует глобальный логгер, установленный через
    slog.SetDefault() или SetDefault().

    Пример: logx.DebugContext(ctx, "message", "key", value)

func Debugf(format string, args ...any)
    Debugf логирует форматированное сообщение на уровне LevelDebug в глобальный
    логгер

    Пример: logx.Debugf("user %s logged in", username)

func DebugfContext(ctx context.Context, format string, args ...any)
    DebugfContext логирует форматированное сообщение на уровне LevelDebug в
    глобальный логгер с передачей контекста

    Пример: logx.DebugfContext(ctx, "user %s logged in", username)

func Emerg(msg string, args ...any)
    Emerg логирует на уровне LevelEmerg в глобальный логгер

    Использует глобальный логгер, установленный через slog.SetDefault() или
    SetDefault().

    Пример: logx.Emerg("message", "key", value)

func EmergContext(ctx context.Context, msg string, args ...any)
    EmergContext логирует на уровне LevelEmerg в глобальный логгер с
    передачей контекста. Использует глобальный логгер, установленный через
    slog.SetDefault() или SetDefault().

    Пример: logx.EmergContext(ctx, "message", "key", value)

func Emergf(format string, args ...any)
    Emergf логирует форматированное сообщение на уровне LevelEmerg в глобальный
    логгер

    Пример: logx.Emergf("user %s logged in", username)

func EmergfContext(ctx context.Context, format string, args ...any)
    EmergfContext логирует форматированное сообщение на уровне LevelEmerg в
    глобальный логгер с передачей контекста

    Пример: logx.EmergfContext(ctx, "user %s logged in", username)

func Err(err error) slog.Attr
    Err возвращает slog.Attr с ключом "err" если err != nil или возвращает
    slog.Attr{} (пустую структуру), который игнорируется большинством
    обработчиков slog при выводе. Таким образом можно логировать сообщения и
    исключать не информативные записи типа "err=nil".

func Error(msg string, args ...any)
    Error логирует на уровне LevelError в глобальный логгер

    Использует глобальный логгер, установленный через slog.SetDefault() или
    SetDefault().

    Пример: logx.Error("message", "key", value)

func ErrorContext(ctx context.Context, msg string, args ...any)
    ErrorContext логирует на уровне LevelError в глобальный логгер с
    передачей контекста. Использует глобальный логгер, установленный через
    slog.SetDefault() или SetDefault().

    Пример: logx.ErrorContext(ctx, "message", "key", value)

func Errorf(format string, args ...any)
    Errorf логирует форматированное сообщение на уровне LevelError в глобальный
    логгер

    Пример: logx.Errorf("user %s logged in", username)

func ErrorfContext(ctx context.Context, format string, args ...any)
    ErrorfContext логирует форматированное сообщение на уровне LevelError в
    глобальный логгер с передачей контекста

    Пример: logx.ErrorfContext(ctx, "user %s logged in", username)

func Fatal(msg string, args ...any)
    Fatal логирует на уровне LevelFatal в глобальный логгер

    Использует глобальный логгер, установленный через slog.SetDefault() или
    SetDefault().

    Пример: logx.Fatal("message", "key", value)

func FatalContext(ctx context.Context, msg string, args ...any)
    FatalContext логирует на уровне LevelFatal в глобальный логгер с
    передачей контекста. Использует глобальный логгер, установленный через
    slog.SetDefault() или SetDefault().

    Пример: logx.FatalContext(ctx, "message", "key", value)

func Fatalf(format string, args ...any)
    Fatalf логирует форматированное сообщение на уровне LevelFatal в глобальный
    логгер

    Пример: logx.Fatalf("user %s logged in", username)

func FatalfContext(ctx context.Context, format string, args ...any)
    FatalfContext логирует форматированное сообщение на уровне LevelFatal в
    глобальный логгер с передачей контекста

    Пример: logx.FatalfContext(ctx, "user %s logged in", username)

func Flood(msg string, args ...any)
    Flood логирует на уровне LevelFlood в глобальный логгер

    Использует глобальный логгер, установленный через slog.SetDefault() или
    SetDefault().

    Пример: logx.Flood("message", "key", value)

func FloodContext(ctx context.Context, msg string, args ...any)
    FloodContext логирует на уровне LevelFlood в глобальный логгер с
    передачей контекста. Использует глобальный логгер, установленный через
    slog.SetDefault() или SetDefault().

    Пример: logx.FloodContext(ctx, "message", "key", value)

func Floodf(format string, args ...any)
    Floodf логирует форматированное сообщение на уровне LevelFlood в глобальный
    логгер

    Пример: logx.Floodf("user %s logged in", username)

func FloodfContext(ctx context.Context, format string, args ...any)
    FloodfContext логирует форматированное сообщение на уровне LevelFlood в
    глобальный логгер с передачей контекста

    Пример: logx.FloodfContext(ctx, "user %s logged in", username)

func Info(msg string, args ...any)
    Info логирует на уровне LevelInfo в глобальный логгер

    Использует глобальный логгер, установленный через slog.SetDefault() или
    SetDefault().

    Пример: logx.Info("message", "key", value)

func InfoContext(ctx context.Context, msg string, args ...any)
    InfoContext логирует на уровне LevelInfo в глобальный логгер с
    передачей контекста. Использует глобальный логгер, установленный через
    slog.SetDefault() или SetDefault().

    Пример: logx.InfoContext(ctx, "message", "key", value)

func Infof(format string, args ...any)
    Infof логирует форматированное сообщение на уровне LevelInfo в глобальный
    логгер

    Пример: logx.Infof("user %s logged in", username)

func InfofContext(ctx context.Context, format string, args ...any)
    InfofContext логирует форматированное сообщение на уровне LevelInfo в
    глобальный логгер с передачей контекста

    Пример: logx.InfofContext(ctx, "user %s logged in", username)

func Int(key string, value int) slog.Attr
    Int возвращает slog.Attr, если key != "" и value != 0 или возвращает
    slog.Attr{} (пустую структуру), который игнорируется большинством
    обработчиков slog при выводе. Данная обёртка позволяет исключить из журнала
    нулевые значения.

func Log(
	ctx context.Context,
	level slog.Level, msg string, args ...any) error
    Log записывает сообщение в структурированный журнал по умолчанию с заданным
    уровнем журналирования с заданным контекстом

func LogAttrs(
	ctx context.Context,
	level slog.Level, msg string, attrs ...slog.Attr) error
    LogAttrs записывает сообщение с атрибутами в структурированный журнал по
    умолчанию с заданным уровнем журналирования с заданным контекстом

func Logf(
	level slog.Level, format string, args ...any) error
    Logf записывает сообщение в традиционный журнал по умолчанию с заданным
    уровнем журналирования

func LogfContext(
	ctx context.Context,
	level slog.Level, format string, args ...any) error
    LogfContext записывает сообщение в традиционный журнал по умолчанию с
    заданным уровнем журналирования с передачей контекста

func Notice(msg string, args ...any)
    Notice логирует на уровне LevelNotice в глобальный логгер

    Использует глобальный логгер, установленный через slog.SetDefault() или
    SetDefault().

    Пример: logx.Notice("message", "key", value)

func NoticeContext(ctx context.Context, msg string, args ...any)
    NoticeContext логирует на уровне LevelNotice в глобальный логгер с
    передачей контекста. Использует глобальный логгер, установленный через
    slog.SetDefault() или SetDefault().

    Пример: logx.NoticeContext(ctx, "message", "key", value)

func Noticef(format string, args ...any)
    Noticef логирует форматированное сообщение на уровне LevelNotice в
    глобальный логгер

    Пример: logx.Noticef("user %s logged in", username)

func NoticefContext(ctx context.Context, format string, args ...any)
    NoticefContext логирует форматированное сообщение на уровне LevelNotice в
    глобальный логгер с передачей контекста

    Пример: logx.NoticefContext(ctx, "user %s logged in", username)

func Panic(msg string, args ...any)
    Panic логирует на уровне LevelPanic в глобальный логгер

    Использует глобальный логгер, установленный через slog.SetDefault() или
    SetDefault().

    Пример: logx.Panic("message", "key", value)

func PanicContext(ctx context.Context, msg string, args ...any)
    PanicContext логирует на уровне LevelPanic в глобальный логгер с
    передачей контекста. Использует глобальный логгер, установленный через
    slog.SetDefault() или SetDefault().

    Пример: logx.PanicContext(ctx, "message", "key", value)

func Panicf(format string, args ...any)
    Panicf логирует форматированное сообщение на уровне LevelPanic в глобальный
    логгер

    Пример: logx.Panicf("user %s logged in", username)

func PanicfContext(ctx context.Context, format string, args ...any)
    PanicfContext логирует форматированное сообщение на уровне LevelPanic в
    глобальный логгер с передачей контекста

    Пример: logx.PanicfContext(ctx, "user %s logged in", username)

func SetDefault(log *Logger)
    SetDefault() устанавливает глобальный slog и logx логгер, возвращаемые
    функциями slog.Default и Default. После данного вызова глобальные функции
    slog.Info, log.Print, Tracef и т.п. будут выводить журнал с использованием
    заданного логгера.

func String(key, value string) slog.Attr
    String возвращает slog.Attr, если key != "" и value != "" или возвращает
    slog.Attr{} (пустую структуру), который игнорируется большинством
    обработчиков slog при выводе. Данная обёртка позволяет исключить из журнала
    пустые строки.

func Trace(msg string, args ...any)
    Trace логирует на уровне LevelTrace в глобальный логгер

    Использует глобальный логгер, установленный через slog.SetDefault() или
    SetDefault().

    Пример: logx.Trace("message", "key", value)

func TraceContext(ctx context.Context, msg string, args ...any)
    TraceContext логирует на уровне LevelTrace в глобальный логгер с
    передачей контекста. Использует глобальный логгер, установленный через
    slog.SetDefault() или SetDefault().

    Пример: logx.TraceContext(ctx, "message", "key", value)

func Tracef(format string, args ...any)
    Tracef логирует форматированное сообщение на уровне LevelTrace в глобальный
    логгер

    Пример: logx.Tracef("user %s logged in", username)

func TracefContext(ctx context.Context, format string, args ...any)
    TracefContext логирует форматированное сообщение на уровне LevelTrace в
    глобальный логгер с передачей контекста

    Пример: logx.TracefContext(ctx, "user %s logged in", username)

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

func Warn(msg string, args ...any)
    Warn логирует на уровне LevelWarn в глобальный логгер

    Использует глобальный логгер, установленный через slog.SetDefault() или
    SetDefault().

    Пример: logx.Warn("message", "key", value)

func WarnContext(ctx context.Context, msg string, args ...any)
    WarnContext логирует на уровне LevelWarn в глобальный логгер с
    передачей контекста. Использует глобальный логгер, установленный через
    slog.SetDefault() или SetDefault().

    Пример: logx.WarnContext(ctx, "message", "key", value)

func Warnf(format string, args ...any)
    Warnf логирует форматированное сообщение на уровне LevelWarn в глобальный
    логгер

    Пример: logx.Warnf("user %s logged in", username)

func WarnfContext(ctx context.Context, format string, args ...any)
    WarnfContext логирует форматированное сообщение на уровне LevelWarn в
    глобальный логгер с передачей контекста

    Пример: logx.WarnfContext(ctx, "user %s logged in", username)

func WrapLog() func(
	ctx context.Context, log *slog.Logger,
	level slog.Level, msg string, args ...any) error
    WrapLog предоставляет эксклюзивную функцию для создания оберток slog
    подобных логгеров (структурированное логирование)

func WrapLogf() func(
	ctx context.Context, log *slog.Logger,
	level slog.Level, format string, args ...any) error
    WrapLogf предоставляет эксклюзивную функцию для создания оберток slog
    подобных логгеров (форматированный вывод)


TYPES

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

type Logger struct{ *slog.Logger }
    Logger - фронтенд над *slog.Logger с дополнительными уровнями логирования
    типа Flood, Trace, Notice, Crit и др.

    Данная надстройка реализует лишь "фронтенд" логгера, в качестве "бекэнд"
    используется хендлер заданного slog логгера.

    Обеспечивается минимальный оверхед: размер экземпляра = 8 байт (один
    указатель на amd64), методы *slog.Logger доступны напрямую через
    встраивание.

    Стандартные уровни (Debug, Info, Warn, Error) доступны напрямую через
    встраивание *slog.Logger. Дополнительные уровни (Flood, Trace, Notice, Crit,
    Alert, Emerg, Fatal, Panic) реализованы как методы Logger.

    Реализованы дополнительные "сахарные" методы, такие как:
      - Floodf, Tracef, Debugf, Infof, Noticef, Warnf, Errorf
      - Critf, Alertf, Emergf, Fatalf
      - WithFields, WithAttrs, With, WithGroup

func Default() *Logger
    Default возвращает обёртку над глобальным slog логгером, предоставляемым
    стандартным методом slog.Default()

func New(log *slog.Logger) *Logger
    New создаёт обёртку над существующим *slog.Logger. Если в качестве log
    передан nil, то создается Nop логгер.

func NewNop() *Logger
    NewNop возвращает логгер, который игнорирует все записи на любом уровне.
    Полезно для тестов или полного отключения логирования. Методы WithXXX для
    Nop логгера не имеют смысла.

func With(args ...any) *Logger
    With создает дочерний логгер с добавлением заданных атрибутов на основе
    логгера по умолчанию

func WithAttrs(attrs []slog.Attr) *Logger
    WithAttrs создает дочерний логгер с добавлением заданных атрибутов на основе
    логгера по умолчанию.

func WithFields(fields ...FieldsProvider) *Logger
    WithFields создает дочерний логгер с добавлением заданных атрибутов на
    основе глобального логгера

        fields - интерфейс для получения дополнительных атрибутов

func WithGroup(name string) *Logger
    WithGroup создает дочерний логгер с добавлением группы на основе логгера по
    умолчанию

func WithLogValuer(
	valuer slog.LogValuer, groups ...string) *Logger
    WithLogValuer создаёт дочерний логгер с атрибутами из LogValuer на основе
    логгера по умолчанию. Это дополнительный метод обогащения логгера для любых
    типов, реализующих slog.LogValuer.

func (log *Logger) Alert(msg string, args ...any)
    Alert логирует на уровне LevelAlert

    Пример: log.Alert("message", "key", value)

func (log *Logger) AlertContext(ctx context.Context, msg string, args ...any)
    AlertContext логирует на уровне LevelAlert с передачей контекста

    Пример: log.AlertContext(ctx, "message", "key", value)

func (log *Logger) Alertf(format string, args ...any)
    Alertf логирует форматированное сообщение на уровне Alert. Использует
    синтаксис форматирования как в fmt.Printf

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
    синтаксис форматирования как в fmt.Printf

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
    синтаксис форматирования как в fmt.Printf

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
    синтаксис форматирования как в fmt.Printf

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
    синтаксис форматирования как в fmt.Printf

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
    синтаксис форматирования как в fmt.Printf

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
    синтаксис форматирования как в fmt.Printf

    Пример: log.Floodf("user %s logged in", username)

func (log *Logger) FloodfContext(ctx context.Context, format string, args ...any)
    FloodfContext логирует форматированное сообщение на уровне LevelFlood с
    передачей контекста

    Пример: log.FloodfContext(ctx, "user %s logged in", username)

func (log *Logger) Info(msg string, args ...any)
    Info логирует на уровне LevelInfo

    Пример: log.Info("message", "key", value)

func (log *Logger) InfoContext(ctx context.Context, msg string, args ...any)
    InfoContext логирует на уровне LevelInfo с передачей контекста

    Пример: log.InfoContext(ctx, "message", "key", value)

func (log *Logger) Infof(format string, args ...any)
    Infof логирует форматированное сообщение на уровне Info. Использует
    синтаксис форматирования как в fmt.Printf

    Пример: log.Infof("user %s logged in", username)

func (log *Logger) InfofContext(ctx context.Context, format string, args ...any)
    InfofContext логирует форматированное сообщение на уровне LevelInfo с
    передачей контекста

    Пример: log.InfofContext(ctx, "user %s logged in", username)

func (log *Logger) Log(
	ctx context.Context,
	level slog.Level, msg string, args ...any) error
    Log записывает сообщение в структурированный журнал с заданным уровнем
    журналирования с заданным контекстом

func (log *Logger) LogAttrs(
	ctx context.Context,
	level slog.Level, msg string, attrs ...slog.Attr) error
    LogAttrs записывает сообщение с атрибутами в структурированный журнал с
    заданным уровнем журналирования с заданным контекстом

func (log *Logger) Logf(
	level slog.Level, format string, args ...any) error
    Logf записывает сообщение в традиционный журнал с заданным уровнем
    журналирования

func (log *Logger) LogfContext(
	ctx context.Context,
	level slog.Level, format string, args ...any) error
    LogfContext записывает сообщение в традиционный журнал с заданным уровнем
    журналирования с передачей контекста

func (log *Logger) Notice(msg string, args ...any)
    Notice логирует на уровне LevelNotice

    Пример: log.Notice("message", "key", value)

func (log *Logger) NoticeContext(ctx context.Context, msg string, args ...any)
    NoticeContext логирует на уровне LevelNotice с передачей контекста

    Пример: log.NoticeContext(ctx, "message", "key", value)

func (log *Logger) Noticef(format string, args ...any)
    Noticef логирует форматированное сообщение на уровне Notice. Использует
    синтаксис форматирования как в fmt.Printf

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
    синтаксис форматирования как в fmt.Printf

    Пример: log.Panicf("user %s logged in", username)

func (log *Logger) PanicfContext(ctx context.Context, format string, args ...any)
    PanicfContext логирует форматированное сообщение на уровне LevelPanic с
    передачей контекста

    Пример: log.PanicfContext(ctx, "user %s logged in", username)

func (log *Logger) Trace(msg string, args ...any)
    Trace логирует на уровне LevelTrace

    Пример: log.Trace("message", "key", value)

func (log *Logger) TraceContext(ctx context.Context, msg string, args ...any)
    TraceContext логирует на уровне LevelTrace с передачей контекста

    Пример: log.TraceContext(ctx, "message", "key", value)

func (log *Logger) Tracef(format string, args ...any)
    Tracef логирует форматированное сообщение на уровне Trace. Использует
    синтаксис форматирования как в fmt.Printf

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
    синтаксис форматирования как в fmt.Printf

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

