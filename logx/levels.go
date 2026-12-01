// File: "levels.go"

package logx

import "log/slog"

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

// EOF: "levels.go"
