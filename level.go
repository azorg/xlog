// File: "level.go"

package xlog

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
)

// Уровни логирования
//
//	DEBUG, INFO, WARN, ERROR - распространенные (стандартные) уровни (slog)
//	TRACE - распространенный уровень для трассировки программ
//	FLOOD - нестандартный уровень вывода избыточных данных в журнал
//	NOTICE, CRIT, ALERT, EMERG - уровни принятые в syslog
//	FATAL - уровень прерывания выполнения (по аналогии с log.Fatal())
//	PANIC - уровень паники
//	ALL - самый минимальный фиктивный уровень логирования из возможных
//	SILENT - фиктивный уровень для отключения журналирования вовсе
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

// Уровень логирования по умолчанию (INFO)
const DefaultLevel = LevelInfo

// Метки уровней логирования.
// Используются для вывода уровня в журнал.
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

// parseLevel - это таблица преобразования идентификаторов уровней:
// Метка -> Уровень. Используется в ParseLevel().
var parseLevel = map[string]slog.Level{
	strings.ToUpper(TagAll):    LevelAll,
	strings.ToUpper(TagFlood):  LevelFlood,
	strings.ToUpper(TagTrace):  LevelTrace,
	strings.ToUpper(TagDebug):  LevelDebug,
	strings.ToUpper(TagInfo):   LevelInfo,
	strings.ToUpper(TagNotice): LevelNotice,
	strings.ToUpper(TagWarn):   LevelWarn,
	strings.ToUpper(TagError):  LevelError,
	strings.ToUpper(TagCrit):   LevelCrit,
	strings.ToUpper(TagAlert):  LevelAlert,
	strings.ToUpper(TagEmerg):  LevelEmerg,
	strings.ToUpper(TagFatal):  LevelFatal,
	strings.ToUpper(TagPanic):  LevelPanic,
	strings.ToUpper(TagSilent): LevelSilent,
}

// Level описывает уровень логирования.
// Указатель на Level соответствует интерфейсу slog.Leveler.
// Метод String предоставляет уровень в форме метки журнала.
type Level slog.Level

// Проверить, что *Level реализует slog.Leveler
var _ slog.Leveler = (*Level)(nil)

// Level возвращает slog.Level. Метод интерфейса slog.Leveler.
func (l *Level) Level() slog.Level {
	return slog.Level(*l)
}

// String преобразует уровень логирования к строке/метке для
// представления в журнале ("INFO", "ERROR" и др.) в стиле slog
// подобно одноименному методам String() типов slog.Level/slog.LevelVar.
// Поддерживаются дополнительные уровни (TRACE, NOTICE, CRIT и др.).
// Для неизвестных уровней может быть вывод вида DEBUG-2 или INFO+1.
// Поведение копирует метод String для типа slog.Level, но добавляет
// новые уровни.
func (level Level) String() string {
	l := slog.Level(level)

	str := func(tag string, delta slog.Level) string {
		switch {
		case delta == 0:
			return tag // TAG
		case delta > 0:
			return fmt.Sprintf("%s%+d", tag, delta) // TAG+n
		default: // delta < 0
			return fmt.Sprintf("%s%d", tag, delta) // TAG-n
		}
	}

	switch {
	case l <= LevelAll: // l <= LevelAll
		return str(TagAll, l-LevelAll) // ALL[-n]

	case l <= LevelFlood: // LevelAll < l <= LevelFlood
		return str(TagFlood, l-LevelFlood) // FLOOD[-n]

	case l <= LevelTrace: // LevelFlood < l <= LevelTrace
		return str(TagTrace, l-LevelTrace) // TRACE[-n]

	case l < LevelInfo: // LevelTrace < l < LevelInfo
		return str(TagDebug, l-LevelDebug) // DEBUG, DEBUG-n или DEBUG+n

	case l < LevelNotice: // LevelInfo <= l < LevelNotice
		return str(TagInfo, l-LevelInfo) // INFO[+n]

	case l < LevelWarn: // LevelNotice <= l < LevelWarn
		return str(TagNotice, l-LevelNotice) // NOTICE[+n]

	case l < LevelError: // LevelWarn <= n < LevelError
		return str(TagWarn, l-LevelWarn) // WARN[+n]

	case l < LevelCrit: // LevelError <= l < LevelCrit
		return str(TagError, l-LevelError) // ERROR+n

	case l < LevelAlert: // LevelCrit <= l < LevelAlert
		return str(TagCrit, l-LevelCrit) // CRIT[+n]

	case l < LevelEmerg: // LevelAlert <= l < LevelEmerg
		return str(TagAlert, l-LevelAlert) // ALERT[+n]

	case l < LevelFatal: // LevelEmerg <= l < LevelFatal
		return str(TagEmerg, l-LevelEmerg) // EMERG[+n]

	case l < LevelPanic: // LevelFatal <= l < LevelPanic
		return str(TagFatal, l-LevelFatal) // FATAL[+n]

	case l < LevelSilent: // LevelPanic <= l < LevelSilent
		return str(TagPanic, l-LevelPanic) // PANIC[+n]

	default: // LevelSilent <= l
		return str(TagSilent, l-LevelSilent) // SILENT[+n]
	}
}

// ParseLevel парсит уровень из строки.
// Возвращает ошибку, если строка не распознана.
//
// Допустимые форматы:
//   - метка: "info", "DEBUG", "trace" (регистр не важен)
//   - метка + смещение: "Info+2", "warn-1"
//   - целое число: "0", "-4", "10"
func ParseLevel(str string) (slog.Level, error) {

	// Исключить пробелы в начале и в конце, привести к верхнему регистру
	str = strings.ToUpper(strings.TrimSpace(str))

	if level, ok := parseLevel[str]; ok {

		// Строка содержит только метку (INFO, DEBUG, ...)
		return level, nil
	}

	if tag, add, ok := strings.Cut(str, "+"); ok {
		tag = strings.TrimSpace(tag)
		if level, ok := parseLevel[tag]; ok {
			add = strings.TrimSpace(add)
			if diff, err := strconv.Atoi(add); err == nil {

				// Строка содержит метку и "+" (WARN+2, INFO+1, ...)
				return level + slog.Level(diff), nil
			}
		}
	}

	if tag, sub, ok := strings.Cut(str, "-"); ok {
		tag = strings.TrimSpace(tag)
		if level, ok := parseLevel[tag]; ok {
			sub = strings.TrimSpace(sub)
			if diff, err := strconv.Atoi(sub); err == nil {

				// Строка содержит метку и "-" (DEBUG-4, TRACE-1, ...)
				return level - slog.Level(diff), nil
			}
		}
	}

	if level, err := strconv.Atoi(str); err == nil {
		return slog.Level(level), nil // строка содержит число
	}

	// Не распознано - возвращаем ошибку
	return DefaultLevel, fmt.Errorf("unknown log level: %q", str)
}

// ParseLevelOr парсит уровень, возвращая fallback при ошибке.
// Удобно для конфигураций, где допустим нестрогий парсинг.
func ParseLevelOr(str string, fallback slog.Level) slog.Level {
	level, err := ParseLevel(str)
	if err != nil {
		return fallback
	}
	return level
}

// EOF: "level.go"
