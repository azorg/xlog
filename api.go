// File: "api.go"

package xlog

import (
	"context"
	"log/slog"
)

// WithAttrs создает дочерний логгер с добавлением заданных атрибутов.
// Атрибуты добавляются через slog.Handler.WithAttrs.
func (log *Logger) WithAttrs(attrs []slog.Attr) *Logger {
	return &Logger{
		Logger: slog.New(log.Logger.Handler().WithAttrs(attrs)),
		Level:  log.Level,
		Writer: log.Writer,
	}
}

// WithAttrs создает дочерний логгер с добавлением заданных атрибутов
// на основе глобального логгера
func WithAttrs(attrs []slog.Attr) *Logger {
	return Current().WithAttrs(attrs)
}

// With создает дочерний логгер с добавлением заданных атрибутов.
// Метод аналогичен методу With для *slog.Logger.
func (log *Logger) With(args ...any) *Logger {
	return &Logger{
		Logger: log.Logger.With(args...),
		Level:  log.Level,
		Writer: log.Writer,
	}
}

// With создает дочерний логгер с добавлением заданных атрибутов
// на основе глобального логгера
func With(args ...any) *Logger {
	return Current().With(args...)
}

// WithGroup создает дочерний логгер с добавлением группы.
// Метод аналогичен методу WithGroup для *slog.Logger.
func (log *Logger) WithGroup(name string) *Logger {
	return &Logger{
		Logger: log.Logger.WithGroup(name),
		Level:  log.Level,
		Writer: log.Writer,
	}
}

// WithGroup создает дочерний логгер с добавлением группы
// на основе глобального логгера
func WithGroup(name string) *Logger {
	return Current().WithGroup(name)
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
	return Current().WithLogValuer(valuer, groups...)
}

// WithMiddleware создает дочерний логгер с добавлением Middleware
func (log *Logger) WithMiddleware(mws ...Middleware) *Logger {
	if len(mws) == 0 {
		return log
	}
	handler := NewMiddlewareHandler(log.Handler(), mws...)
	return &Logger{
		Logger: slog.New(handler),
		Level:  log.Level,
		Writer: log.Writer,
	}
}

// WithMiddleware создает дочерний логгер с добавлением Middleware
// на основе глобального логгера
func WithMiddleware(mws ...Middleware) *Logger {
	return Current().WithMiddleware(mws...)
}

// LogAttrs записывает сообщение с атрибутами в структурированный журнал
// с заданным уровнем и заданным контекстом
func (log *Logger) LogAttrs(
	ctx context.Context,
	level slog.Level, msg string, attrs ...slog.Attr) error {
	return logAttrs(ctx, log.Logger, level, msg, attrs...)
}

// LogAttrs записывает сообщение с атрибутами в структурированный журнал
// по умолчанию с заданным уровнем и заданным контекстом
func LogAttrs(
	ctx context.Context,
	level slog.Level, msg string, attrs ...slog.Attr) error {
	return logAttrs(ctx, Current().Logger, level, msg, attrs...)
}

// Log записывает сообщение в структурированный журнал с заданным
// уровнем и заданным контекстом
func (log *Logger) Log(
	ctx context.Context,
	level slog.Level, msg string, args ...any) error {
	return logs(ctx, log.Logger, level, msg, args...)
}

// Log записывает сообщение в структурированный журнал по умолчанию
// с заданным уровнем и заданным контекстом
func Log(
	ctx context.Context,
	level slog.Level, msg string, args ...any) error {
	return logs(ctx, Current().Logger, level, msg, args...)
}

// Logf записывает сообщение в журнал с заданным
// уровнем журналирования с традиционным форматированием
// в стиле fmt.Printf
func (log *Logger) Logf(
	level slog.Level, format string, args ...any) error {
	return logf(context.Background(), log.Logger, level, format, args...)
}

// LogfContext записывает сообщение в журнал с заданным
// уровнем журналирования с традиционным форматированием
// в стиле fmt.Printf с передачей контекста
func (log *Logger) LogfContext(
	ctx context.Context,
	level slog.Level, format string, args ...any) error {
	return logf(ctx, log.Logger, level, format, args...)
}

// Logf записывает сообщение в журнал по умолчанию с заданным
// уровнем журналирования с традиционным форматированием
// в стиле fmt.Printf
func Logf(
	level slog.Level, format string, args ...any) error {
	return logf(context.Background(), Current().Logger, level, format, args...)
}

// LogfContext записывает сообщение в журнал по умолчанию с заданным
// уровнем журналирования с традиционным форматированием
// в стиле fmt.Printf с передачей контекста
func LogfContext(
	ctx context.Context,
	level slog.Level, format string, args ...any) error {
	return logf(ctx, Current().Logger, level, format, args...)
}

// EOF: "api.go"
