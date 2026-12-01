// File: "api.go"

package logx

import (
	"context"
	"log/slog"
)

// WithAttrs создает дочерний логгер с добавлением заданных атрибутов.
// Атрибуты добавляются через slog.Handler.WithAttrs.
func (log *Logger) WithAttrs(attrs []slog.Attr) *Logger {
	return &Logger{slog.New(log.Handler().WithAttrs(attrs))}
}

// WithAttrs создает дочерний логгер с добавлением заданных атрибутов
// на основе логгера по умолчанию.
func WithAttrs(attrs []slog.Attr) *Logger {
	return Default().WithAttrs(attrs)
}

// With создает дочерний логгер с добавлением заданных атрибутов.
// Метод аналогичен методу With для *slog.Logger.
func (log *Logger) With(args ...any) *Logger {
	return &Logger{log.Logger.With(args...)}
}

// With создает дочерний логгер с добавлением заданных атрибутов
// на основе логгера по умолчанию
func With(args ...any) *Logger {
	return Default().With(args...)
}

// WithGroup создает дочерний логгер с добавлением группы.
// Метод аналогичен методу WithGroup для *slog.Logger.
func (log *Logger) WithGroup(name string) *Logger {
	return &Logger{log.Logger.WithGroup(name)}
}

// WithGroup создает дочерний логгер с добавлением группы
// на основе логгера по умолчанию
func WithGroup(name string) *Logger {
	return Default().WithGroup(name)
}

// WithLogValuer создаёт дочерний логгер с атрибутами из LogValuer.
// Это дополнительный метод обогащения логгера для любых типов,
// реализующих slog.LogValuer.
// Если valuer == nil, возвращается исходный логгер без изменений.
// Пустые группы игнорируются
func (log *Logger) WithLogValuer(
	valuer slog.LogValuer, groups ...string) *Logger {
	if valuer == nil {
		return log
	}
	for _, grp := range groups {
		if grp != "" { // игнорируем пустые группы
			log = log.WithGroup(grp)
		}
	}
	attrs := valuer.LogValue().Group()
	if len(attrs) == 0 {
		return log
	}
	return log.WithAttrs(attrs)
}

// WithLogValuer создаёт дочерний логгер с атрибутами из LogValuer
// на основе логгера по умолчанию.
// Это дополнительный метод обогащения логгера для любых типов,
// реализующих slog.LogValuer.
func WithLogValuer(
	valuer slog.LogValuer, groups ...string) *Logger {
	return Default().WithLogValuer(valuer, groups...)
}

// LogAttrs записывает сообщение с атрибутами в структурированный журнал
// с заданным уровнем журналирования с заданным контекстом
func (log *Logger) LogAttrs(
	ctx context.Context,
	level slog.Level, msg string, attrs ...slog.Attr) error {
	return logAttrs(ctx, log.Logger, level, msg, attrs...)
}

// LogAttrs записывает сообщение с атрибутами в структурированный журнал
// по умолчанию с заданным уровнем журналирования с заданным контекстом
func LogAttrs(
	ctx context.Context,
	level slog.Level, msg string, attrs ...slog.Attr) error {
	return logAttrs(ctx, slog.Default(), level, msg, attrs...)
}

// Log записывает сообщение в структурированный журнал с заданным
// уровнем журналирования с заданным контекстом
func (log *Logger) Log(
	ctx context.Context,
	level slog.Level, msg string, args ...any) error {
	return logs(ctx, log.Logger, level, msg, args...)
}

// Log записывает сообщение в структурированный журнал по умолчанию
// с заданным уровнем журналирования с заданным контекстом
func Log(
	ctx context.Context,
	level slog.Level, msg string, args ...any) error {
	return logs(ctx, slog.Default(), level, msg, args...)
}

// LogfContext записывает сообщение в традиционный журнал с заданным
// уровнем журналирования с передачей контекста
func (log *Logger) LogfContext(
	ctx context.Context,
	level slog.Level, format string, args ...any) error {
	return logf(ctx, log.Logger, level, format, args...)
}

// Logf записывает сообщение в традиционный журнал с заданным
// уровнем журналирования
func (log *Logger) Logf(
	level slog.Level, format string, args ...any) error {
	return logf(context.Background(), log.Logger, level, format, args...)
}

// LogfContext записывает сообщение в традиционный журнал по умолчанию с заданным
// уровнем журналирования с передачей контекста
func LogfContext(
	ctx context.Context,
	level slog.Level, format string, args ...any) error {
	return logf(context.Background(), slog.Default(), level, format, args...)
}

// Logf записывает сообщение в традиционный журнал по умолчанию с заданным
// уровнем журналирования
func Logf(
	level slog.Level, format string, args ...any) error {
	return logf(context.Background(), slog.Default(), level, format, args...)
}

// EOF: "api.go"
