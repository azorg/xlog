// File: "flags.go"

package xlog

import (
	"flag"
	"strings"
)

// Префикс для флагов по умолчанию
const DefaultFlagPrefix = "log-"

// Flags - структура управления журналированием на основе опций командной
// строки. Типовое использование:
//
//	flags := xlog.NewFlags() // создать набор опций (*xlog.Flags)
//	cfg := xlog.Config{}     // подготовить структуру конфигурации логгера
//	xlog.Env(&cfg)           // обогатить cfg переменными окружения
//	flag.Parse()             // обогатить flags из опций командной строки
//	flags.UpdateConfig(&cfg) // обогатить cfg опциями командной строки
//
//	log := xlog.New(cfg) // создать логгер (*xlog.Logger)
//	logger := log.Logger  // получить указатель на *slog.Logger
//
//	log.Notice("Привет, Логгер", "version", "1.0.0")
//	mylog := logger.With("app", "helloworld")
//	mylog.Info("application started")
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

// NewFlags создаёт набор опций командной строки с параметрами логгера.
// После создания опций Flags можно использовать стандартный вызов flag.Parse()
// для заполнения полей структуры. Булевы переменные обрабатываются так же
// как и переменные окружения.
//
// Данная функция вызывает функцию FlagSet с передачей глобального набора
// флагов flag.CommandLine в качестве первого аргумента.
//
//	prefix - опциональный префикс (по умолчанию "log-")
//
// Приложения могут включить в свой usage-вывод следующий текст:
//
//	-log-level <level>                   - log level (flood/trace/debug/info/notice/warm/error/crit)
//	-log-pipe <pipe>                     - log pipe (stdout/stderr/null)
//	-log-file <file>                     - log file path
//	-log-file-mode <perm>                - log file mode (0640, 0600, 0644)
//	-log-format <format>                 - log format (json|prod/text|logfmt/tint|tinted|human/default|std)
//	-log-goid <on/off>                   - force on/off goroutine id for each record (goroutine)
//	-log-id <on/off>                     - force on/off id (UUID) for each record (logId)
//	-log-sum <on/off>                    - force on/off check sum for each record
//	-log-sum-full <on/off>               - force on/off calculate full sum for earch record
//	-log-sum-chain <on/off>              - force on/off check sum chain
//	-log-sum-alone <on/off>              - force on/off add check sum as alone atribute (logSum)
//	-log-time <on/off>                   - force on/off timestamp
//	-log-time-utc <on/off>               - use UTC time (local by default)
//	-log-time-micro <on/off>             - force on/off microseconds in timestamp
//	-log-time-format <fmt>               - override tinted log time format (e.g. 15:04:05.999 or timeOnly)
//	-log-src <on/off>                    - force on/off log source file name and line number
//	-log-src-pkg <on/off>                - force on/off log source directory/file name and line number
//	-log-src-func <on/off>               - force on/off log function name
//	-log-src-ext <on/off>                - force enable/disable show ".go" extension of source file name
//	-log-source                          - force log source info (package/file/function)
//	-log-color <on/off>                  - force enable/disable tinted colors (ANSI/Escape)
//	-log-level-off <true/false>          - force disable/enable level output
//	-log-rate-limit <on/off>             - force enable/disable rate limiter
//	-log-rate-limit-max-num <int>        - maximal number of rate limit messages
//	-log-rate-limit-interval-ms <ms>     - rate limiter interval [ms]
//	-log-rate-limit-flush-period-ms <ms> - rate limiter flush period [ms]
//	-log-rotate <on/off>                 - force on/off log rotate
//	-log-rotate-max-size <mb>            - rotate max size (begabytes)
//	-log-rotate-max-age <days>           - rotate max age (days)
//	-log-rotate-max-backups <num>        - rotate max backup files
//	-log-rotate-time-utc <yes/no>        - use UTC in rotated names (local by default)
//	-log-rotate-compress <on/off>        - on/off compress (gzip)
func NewFlags(prefix ...string) *Flags {
	return FlagSet(flag.CommandLine, prefix...)
}

// FlagSet создаёт набор опций командной строки с параметрами логгера
// для заданного flag.FlagSet.
//
// Данная расширенная версия функции NewFlags может использоваться в
// мультифункциональных приложениях, где апплеты могут иметь
// индивидуальные опции командной строки для настройки собственного логгера.
func FlagSet(fs *flag.FlagSet, prefix ...string) *Flags {
	p := DefaultFlagPrefix
	if len(prefix) > 0 {
		p = strings.Join(prefix, "-")
		p = strings.ReplaceAll(p, " ", "")
		p = strings.ReplaceAll(p, "_", "-")
		p = strings.ToLower(p)
		if p != "" {
			p += "-"
		}
	}

	f := &Flags{}
	fs.StringVar(&f.Level, p+"level", "", "override log level (flood/trace/debug/info/notice/warm/error/crit)")
	fs.StringVar(&f.Pipe, p+"pipe", "", "log pipe (stdout/stderr/null)")
	fs.StringVar(&f.File, p+"file", "", "log file path")
	fs.StringVar(&f.FileMode, p+"file-mode", "", "log file mode (0640, 0600, 0644)")
	fs.StringVar(&f.Format, p+"format", "", "log format (json|prod/text|logfmt/tint|tinted|human/std|default)")
	fs.StringVar(&f.GoId, p+"goid", "", "force on/off goroutine id for each record (goroutine)")
	fs.StringVar(&f.Id, p+"id", "", "force on/off id (UUID) for each record (logId)")
	fs.StringVar(&f.Sum, p+"sum", "", "force on/off check sum for each record")
	fs.StringVar(&f.SumFull, p+"sum-full", "", "force on/off calculate full check sum for each record")
	fs.StringVar(&f.SumChain, p+"sum-chain", "", "force on/off check sum chain")
	fs.StringVar(&f.SumAlone, p+"sum-alone", "", "force on/off add check sum as alone atribute (logSum)")
	fs.StringVar(&f.Time, p+"time", "", "force on/off timestamp")
	fs.StringVar(&f.TimeUTC, p+"time-utc", "", "use UTC time (local by default)")
	fs.StringVar(&f.TimeMicro, p+"time-micro", "", "force on/off microseconds in timestamp")
	fs.StringVar(&f.TimeFormat, p+"time-format", "", "override tinted log time format (e.g. 15:04:05.999 or TimeOnly)")
	fs.StringVar(&f.Src, p+"src", "", "force on/off log source file name and line number")
	fs.StringVar(&f.SrcPkg, p+"src-pkg", "", "force on/off log source directory/file name and line number")
	fs.StringVar(&f.SrcFunc, p+"src-func", "", "force enable/disable functions name")
	fs.StringVar(&f.SrcExt, p+"src-ext", "", "force enable/disable show '.go' extension of source file name")
	fs.BoolVar(&f.Source, p+"source", false, "force log source info (package/file/function)")
	fs.StringVar(&f.Color, p+"color", "", "force enable/disable tinted colors")
	fs.StringVar(&f.LevelOff, p+"level-off", "", "force disable/enable level output")
	fs.StringVar(&f.RateLimit, p+"rate-limit", "", "force enable/disable rate limiter")
	fs.StringVar(&f.RateLimitMaxNum, p+"rate-limit-max-num", "", "maximal number of rate limit messages")
	fs.StringVar(&f.RateLimitIntervalMs, p+"rate-limit-interval-ms", "", "rate limiter interval [ms]")
	fs.StringVar(&f.RateLimitFlushPeriodMs, p+"rate-limit-flush-period-ms", "", "rate limiter flush period [ms]")
	fs.StringVar(&f.Rotate, p+"rotate", "", "force enable/disable log rotate")
	fs.StringVar(&f.RotateMaxSize, p+"rotate-max-size", "", "rotate max size (begabytes)")
	fs.StringVar(&f.RotateMaxAge, p+"rotate-max-age", "", "rotate max age (days)")
	fs.StringVar(&f.RotateMaxBackups, p+"rotate-max-backups", "", "rotate max backup files")
	fs.StringVar(&f.RotateTimeUTC, p+"rotate-time-utc", "", "use UTC in rotated names (local by default)")
	fs.StringVar(&f.RotateCompress, p+"rotate-compress", "", "compress (gzip)")

	return f
}

// UpdateConfig обогащает структуру конфигурации логгера опциями
// командной строки. Если соответствующие опции командной строки не
// заданы, то поля структуры конфигурации cfg не модифицируются.
func (f *Flags) UpdateConfig(cfg *Config) {
	if f.Level != "" {
		cfg.Level = f.Level
	}
	if f.Pipe != "" {
		cfg.Pipe = f.Pipe
	}
	if f.File != "" {
		cfg.File = f.File
	}
	if f.FileMode != "" {
		cfg.FileMode = f.FileMode
	}
	if f.Format != "" {
		cfg.Format = f.Format
	}
	if f.GoId != "" {
		cfg.GoId = StringToBool(f.GoId)
	}
	if f.Id != "" {
		cfg.IdOn = StringToBool(f.Id)
	}
	if f.Sum != "" {
		cfg.SumOn = StringToBool(f.Sum)
	}
	if f.SumFull != "" {
		cfg.SumFull = StringToBool(f.SumFull)
	}
	if f.SumChain != "" {
		cfg.SumChain = StringToBool(f.SumChain)
	}
	if f.SumAlone != "" {
		cfg.SumAlone = StringToBool(f.SumAlone)
	}
	if f.Src != "" {
		cfg.Src = StringToBool(f.Src)
	}
	if f.SrcPkg != "" {
		cfg.SrcPkg = StringToBool(f.SrcPkg)
		cfg.Src = cfg.Src || cfg.SrcPkg
	}
	if f.SrcFunc != "" {
		cfg.SrcFunc = StringToBool(f.SrcFunc)
		cfg.Src = cfg.Src || cfg.SrcFunc
	}
	if f.SrcExt != "" {
		cfg.SrcExt = StringToBool(f.SrcExt)
	}
	if f.Source {
		cfg.Src = true
		cfg.SrcPkg = true
		cfg.SrcFunc = true
		cfg.SrcExt = false
	}
	if f.Time != "" {
		cfg.TimeOff = !StringToBool(f.Time)
		if cfg.TimeOff {
			cfg.TimeFormat = timeOff
		}
	}
	if f.TimeUTC != "" {
		cfg.TimeUTC = StringToBool(f.TimeUTC)
	}
	if f.TimeMicro != "" {
		cfg.TimeMicro = StringToBool(f.TimeMicro)
	}
	if f.TimeFormat != "" {
		cfg.TimeOff = false
		cfg.TimeFormat = f.TimeFormat
	}
	if f.Color != "" {
		cfg.ColorOff = !StringToBool(f.Color)
	}
	if f.LevelOff != "" {
		cfg.LevelOff = StringToBool(f.LevelOff)
	}
	if f.RateLimit != "" {
		cfg.RateLimit.Disable = !StringToBool(f.RateLimit)
	}
	if f.RateLimitMaxNum != "" {
		cfg.RateLimit.MaxNum = StringToInt(f.RateLimitMaxNum)
	}
	if f.RateLimitIntervalMs != "" {
		cfg.RateLimit.IntervalMs = StringToInt(f.RateLimitIntervalMs)
	}
	if f.RateLimitFlushPeriodMs != "" {
		cfg.RateLimit.FlushPeriodMs = StringToInt(f.RateLimitFlushPeriodMs)
	}
	if f.Rotate != "" {
		cfg.Rotate.Enable = StringToBool(f.Rotate)
	}
	if f.RotateMaxSize != "" {
		cfg.Rotate.MaxSize = StringToInt(f.RotateMaxSize)
	}
	if f.RotateMaxAge != "" {
		cfg.Rotate.MaxAge = StringToInt(f.RotateMaxAge)
	}
	if f.RotateMaxBackups != "" {
		cfg.Rotate.MaxBackups = StringToInt(f.RotateMaxBackups)
	}
	if f.RotateTimeUTC != "" {
		cfg.Rotate.TimeUTC = StringToBool(f.RotateTimeUTC)
	}
	if f.RotateCompress != "" {
		cfg.Rotate.Compress = StringToBool(f.RotateCompress)
	}
}

// EOF: "flags.go"
