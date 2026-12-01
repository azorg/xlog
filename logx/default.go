// File: "default.go"

package logx

import "log/slog"

// Default возвращает обёртку над глобальным slog логгером,
// предоставляемым стандартным методом slog.Default()
func Default() *Logger {
	return &Logger{slog.Default()}
}

// SetDefault() устанавливает глобальный slog и logx логгер,
// возвращаемые функциями slog.Default и Default.
// После данного вызова глобальные функции slog.Info, log.Print, Tracef
// и т.п. будут выводить журнал с использованием заданного логгера.
func SetDefault(log *Logger) {
	slog.SetDefault(log.Logger)
}

// EOF: "default.go"
