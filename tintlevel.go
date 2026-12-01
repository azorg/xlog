// File: "tintlevel.go"
//go:build go1.27

package xlog

import (
	"log/slog" // go>=1.21
)

// TintLevel описывает уровень логирования.
// Указатель на Level соответствует интерфейса slog.Leveler.
// Метод String() выводит строку уровня с Ansi подсветкой.
type TintLevel slog.Level

// Level возвращает slog.Level. Метод интерфейса slog.Leveler.
func (l *TintLevel) Level() slog.Level {
	return slog.Level(*l)
}

// Проверить, что *TintLevel реализует slog.Leveler
var _ slog.Leveler = (*TintLevel)(nil)

// String преобразует уровень логирования к строке/метке для
// представления в журнале с применением Escape/Ansi символов подсветки.
// Используется в TintHandler'е, если в структуре конфигурации Config
// заданы Format="tinted" и Color=true.
// Поддерживаются дополнительные уровни (FLOOD, EMERG, ALERT и др.).
func (level TintLevel) String() string {
	l := slog.Level(level)
	var ansi string
	switch {
	case l < LevelTrace:
		ansi = ansiFlood
	case l < LevelDebug:
		ansi = ansiTrace
	case l < LevelInfo:
		ansi = ansiDebug
	case l < LevelNotice:
		ansi = ansiInfo
	case l < LevelWarn:
		ansi = ansiNotice
	case l < LevelError:
		ansi = ansiWarn
	case l < LevelCrit:
		ansi = ansiError
	case l < LevelAlert:
		ansi = ansiCrit
	case l < LevelEmerg:
		ansi = ansiAlert
	case l < LevelFatal:
		ansi = ansiEmerg
	case l < LevelPanic:
		ansi = ansiFatal
	default: // l => LevelPanic
		ansi = ansiPanic
	}
	return ansi + Level(l).String() + ansiReset
}

// EOF: "tintlevel.go"
