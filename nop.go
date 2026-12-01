// File: "nop.go"

package xlog

import (
	"context"
	"log/slog"
)

// NewNop возвращает логгер, который игнорирует все записи
// на любом уровне.
// Полезно для тестов или полного отключения логирования.
// Методы WithXXX для Nop логгера не имеют смысла.
func NewNop() *Logger {
	return &Logger{
		Logger: slog.New(nopHandler{}),
		Level:  &slog.LevelVar{},
		Writer: nullWriter{},
	}
}

// nopHandler - slog хендлер, который отбрасывает все записи без аллокаций,
// соответствует интерфейсу slog.Handler.
type nopHandler struct{}

func (_ nopHandler) Enabled(context.Context, slog.Level) bool  { return false }
func (_ nopHandler) Handle(context.Context, slog.Record) error { return nil }
func (h nopHandler) WithAttrs([]slog.Attr) slog.Handler        { return h }
func (h nopHandler) WithGroup(string) slog.Handler             { return h }

// EOF: "nop.go"
