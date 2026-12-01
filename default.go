// File: "default.go"
//go:build go1.27

package xlog

import (
	"log"
	"log/slog" // go>=1.21
	"os"
	"sync"
)

// Глобальные переменные указывающие на логгеры по умолчанию
var (
	// Исходный (первородный) *log.Logger по умолчанию
	defaultLog *log.Logger = log.Default()
	// Исходный (первородный) *slog.Logger по умолчанию
	defaultSlog *slog.Logger = slog.Default()
	// Текущий (глобальный) логгер (*Logger)
	currentLog   *Logger = Default()
	currentLogMu sync.RWMutex
)

// Default() создает логгер по умолчанию на основе
// первородного slog логгера по умолчанию (без каких-либо опций,
// с выводом туда же, куда пишет slog по умолчанию - в stderr),
// но с возможностью управления уровнем логирования.
func Default() *Logger {
	var level slog.LevelVar
	handler := defaultSlog.Handler() // slog.defaultHandler

	// Создать дополнительный хендлер-обёртку для того, чтобы управлять
	// уровнем логирования стандартного логгера slog
	handler = newLvlHandler(handler, &level)

	// Создать slog логгер с заданным хендлером
	logger := slog.New(handler)

	return &Logger{
		Logger: logger,
		Level:  &level,
		Writer: pipeWriter{os.Stdout},
	}
}

// SetDefault устанавливает заданный логгер текущим.
// nil игнорируется: Current() обязан всегда возвращать рабочий логгер.
func SetDefault(log *Logger) {
	if log == nil {
		return
	}
	currentLogMu.Lock()
	currentLog = log
	currentLogMu.Unlock()
}

// SetDefaultLogs устанавливает данный логгер текущим,
// в том числе log/slog логгером по умолчанию
func SetDefaultLogs(log *Logger) {
	slog.SetDefault(log.Logger)
	SetDefault(log)
}

// Current возвращает текущий (глобальный) логгер
func Current() *Logger {
	currentLogMu.RLock()
	defer currentLogMu.RUnlock()
	return currentLog
}

// EOF: "default.go"
