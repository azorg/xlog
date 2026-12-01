// File: "internal.go"

package logx

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"time"
)

// Глубина вызова для функций logAttrs, logs и logf
const callDepth = 3

// logAttrs функция обёртка для реализации метода LogAttr для LogAttrs
//
//go:noinline
func logAttrs(
	ctx context.Context, log *slog.Logger,
	level slog.Level, msg string, attrs ...slog.Attr) error {

	if !log.Enabled(ctx, level) {
		return nil
	}

	var pcs [1]uintptr
	runtime.Callers(callDepth, pcs[:]) // skip wrappers

	r := slog.NewRecord(time.Now(), level, msg, pcs[0])
	r.AddAttrs(attrs...)

	return log.Handler().Handle(ctx, r)
}

// logs - функция обёртка для реализации дополнительных уровней логирования
// с использованием структурированного логирования (Log, Trace, Notice, ...).
// Данная функция ДОЛЖНА вызываться из функций обёрток.
//
//go:noinline
func logs(
	ctx context.Context, log *slog.Logger,
	level slog.Level, msg string, args ...any) error {

	if !log.Enabled(ctx, level) {
		return nil
	}

	var pcs [1]uintptr
	runtime.Callers(callDepth, pcs[:]) // skip wrappers

	r := slog.NewRecord(time.Now(), level, msg, pcs[0])
	r.Add(args...)

	return log.Handler().Handle(ctx, r)
}

// WrapLog предоставляет эксклюзивную функцию для создания
// оберток slog подобных логгеров (структурированное логирование)
func WrapLog() func(
	ctx context.Context, log *slog.Logger,
	level slog.Level, msg string, args ...any) error {
	return logs
}

// logf - функция обёртка для реализации дополнительных уровней логирования
// с использованием традиционного логирования (Logf, Infof, Debugf,
// Noticef, Errorf, ...).
//
//go:noinline
func logf(
	ctx context.Context, log *slog.Logger,
	level slog.Level, format string, args ...any) error {

	if !log.Enabled(ctx, level) {
		return nil
	}

	var pcs [1]uintptr
	runtime.Callers(callDepth, pcs[:]) // skip wrappers

	r := slog.NewRecord(time.Now(), level, fmt.Sprintf(format, args...), pcs[0])

	return log.Handler().Handle(ctx, r)
}

// WrapLogf предоставляет эксклюзивную функцию для создания
// оберток slog подобных логгеров (форматированный вывод)
func WrapLogf() func(
	ctx context.Context, log *slog.Logger,
	level slog.Level, format string, args ...any) error {
	return logf
}

// EOF: "internal.go"
