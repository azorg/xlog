// File: "internal.go"

package xlog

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

// EOF: "internal.go"
