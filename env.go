// File: "env.go"

package xlog

import (
	"os"
	"strings"
)

// Префикс для переменных окружения по умолчанию
const DefaultEnvPrefix = "LOG_"

// Getenv - обогащает структуру конфигурации логгера данными
// из переменных окружения.
func (cfg *Config) Getenv(prefix ...string) {
	Env(cfg, prefix...)
}

// lookupEnv возвращает значение переменной окружения, если она задана
// непустым значением. Пустая строка и строка из пробелов считаются
// "не задано" (контракт Env: незаданная переменная не модифицирует Config).
func lookupEnv(name string) (string, bool) {
	v, ok := os.LookupEnv(name)
	if !ok || strings.TrimSpace(v) == "" {
		return "", false
	}
	return v, true
}

// Env - обогащает структуру конфигурации логгера данными
// из переменных окружения.
//
//	cfg - обогащаемая структура конфигурации логгера
//	prefix - опциональный префикс (по умолчанию "LOG_")
//
// Анализируются следующие переменные окружения, соответствующие
// (возможно с инверсией) полям структуры Config:
//
//	LOG_LEVEL       (string/int: "debug", "trace", "error", "0", "-20"...)
//	LOG_PIPE        (string: "stdout", "stderr", "null")
//	LOG_FILE        (string: ~"logs/app.log")
//	LOG_FILE_MODE   (string: ~"0640")
//	LOG_FORMAT      (string: "json", "logfmt", "tinted", "default")
//	LOG_GOID        (bool)
//	LOG_ID          (bool)
//	LOG_SUM         (bool)
//	LOG_SUM_FULL    (bool)
//	LOG_SUM_CHAIN   (bool)
//	LOG_SUM_ALONE   (bool)
//	LOG_TIME        (bool)
//	LOG_TIME_UTC    (bool: UTC, по умолчанию локальное время)
//	LOG_TIME_MICRO  (bool)
//	LOG_TIME_FORMAT (string: "default", "lab", "15.04.05"...)
//	LOG_SRC         (bool)
//	LOG_SRC_PKG     (bool)
//	LOG_SRC_FUNC    (bool)
//	LOG_SRC_EXT     (bool)
//	LOG_COLOR       (bool)
//	LOG_LEVEL_OFF   (bool)
//	LOG_ROTATE      (bool)
//	LOG_ROTATE_MAX_SIZE    (int: мегабайт)
//	LOG_ROTATE_MAX_AGE     (int: суток)
//	LOG_ROTATE_MAX_BACKUPS (int: число файлов)
//	LOG_ROTATE_TIME_UTC    (bool: UTC в именах, по умолчанию локальное)
//	LOG_ROTATE_COMPRESS    (bool)
//
// Для получения bool значений используется функция StringToBool(),
// допускаются определенные "вольности", кроме традиционных true/false.
//
// Если соответствующая переменная окружения не найдена
// (или имеет значение в виде пустой строки), то соответствующее
// поле структуры Config не модифицируется.
//
// Типовое использование:
//
//	cfg := xlog.Config{} // подготовить структуру конфигурации логгера
//	xlog.Env(&cfg)       // обогатить структуру конфигурации переменными окружения
func Env(cfg *Config, prefix ...string) {
	p := DefaultEnvPrefix
	if len(prefix) > 0 {
		p = strings.Join(prefix, "_")
		p = strings.ReplaceAll(p, " ", "")
		p = strings.ReplaceAll(p, "-", "_")
		p = strings.ToUpper(p)
		if p != "" {
			p += "_"
		}
	}

	if v, ok := lookupEnv(p + "LEVEL"); ok {
		cfg.Level = v
	}
	if v, ok := lookupEnv(p + "PIPE"); ok {
		cfg.Pipe = v
	}
	if v, ok := lookupEnv(p + "FILE"); ok {
		cfg.File = v
	}
	if v, ok := lookupEnv(p + "FILE_MODE"); ok {
		cfg.FileMode = v
	}
	if v, ok := lookupEnv(p + "FORMAT"); ok {
		cfg.Format = v
	}
	if v, ok := lookupEnv(p + "GOID"); ok {
		cfg.GoId = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "ID"); ok {
		cfg.IdOn = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "SUM"); ok {
		cfg.SumOn = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "SUM_FULL"); ok {
		cfg.SumFull = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "SUM_CHAIN"); ok {
		cfg.SumChain = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "SUM_ALONE"); ok {
		cfg.SumAlone = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "TIME"); ok {
		cfg.TimeOff = !StringToBool(v)
	}
	if v, ok := lookupEnv(p + "TIME_UTC"); ok {
		cfg.TimeUTC = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "TIME_MICRO"); ok {
		cfg.TimeMicro = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "TIME_FORMAT"); ok {
		cfg.TimeFormat = v
	}
	if v, ok := lookupEnv(p + "SRC"); ok {
		cfg.Src = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "SRC_PKG"); ok {
		cfg.SrcPkg = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "SRC_FUNC"); ok {
		cfg.SrcFunc = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "SRC_EXT"); ok {
		cfg.SrcExt = StringToBool(v)
	}

	// Для совместимости с проектами и инсталляциями, где используется LOG_SOURCE
	if v, ok := lookupEnv(p + "SOURCE"); ok {
		cfg.Src = StringToBool(v)
		if cfg.Src {
			cfg.SrcPkg = true
			cfg.SrcFunc = true
			cfg.SrcExt = false
		}
	}
	if v, ok := lookupEnv(p + "COLOR"); ok {
		cfg.ColorOff = !StringToBool(v)
	}
	if v, ok := lookupEnv(p + "LEVEL_OFF"); ok {
		cfg.LevelOff = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "ROTATE"); ok {
		cfg.Rotate.Enable = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "ROTATE_MAX_SIZE"); ok {
		cfg.Rotate.MaxSize = StringToInt(v)
	}
	if v, ok := lookupEnv(p + "ROTATE_MAX_AGE"); ok {
		cfg.Rotate.MaxAge = StringToInt(v)
	}
	if v, ok := lookupEnv(p + "ROTATE_MAX_BACKUPS"); ok {
		cfg.Rotate.MaxBackups = StringToInt(v)
	}
	if v, ok := lookupEnv(p + "ROTATE_TIME_UTC"); ok {
		cfg.Rotate.TimeUTC = StringToBool(v)
	}
	if v, ok := lookupEnv(p + "ROTATE_COMPRESS"); ok {
		cfg.Rotate.Compress = StringToBool(v)
	}
}

// EOF: "env.go"
