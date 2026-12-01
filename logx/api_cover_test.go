// File: "api_cover_test.go"
//go:build go1.27

package logx

import (
	"context"
	"log/slog"
	"reflect"
	"strings"
	"testing"
)

type testValuer struct{}

func (testValuer) LogValue() slog.Value {
	return slog.GroupValue(slog.String("k", "v"))
}

// TestGeneratedLevels вызывает все методы уровней через reflect,
// чтобы покрыть сгенерированные обёртки.
func TestGeneratedLevels(t *testing.T) {
	log, _ := captureOutput(t, LevelFlood)
	ctx := context.Background()
	oldFatal := FatalFunc
	FatalFunc = func(int) {}
	defer func() { FatalFunc = oldFatal }()

	levels := []string{"Flood", "Trace", "Debug", "Info", "Notice",
		"Warn", "Error", "Crit", "Alert", "Emerg", "Fatal", "Panic"}
	for _, level := range levels {
		for _, suffix := range []string{"", "Context", "f", "fContext"} {
			name := level + suffix
			m := reflect.ValueOf(log).MethodByName(name)
			if !m.IsValid() {
				t.Fatalf("method %s not found", name)
			}
			if level == "Panic" {
				func() {
					defer func() { _ = recover() }()
					callMethod(t, m, ctx, name)
				}()
				continue
			}
			callMethod(t, m, ctx, name)
		}
	}
}

// callMethod подбирает аргументы по имени метода.
func callMethod(t *testing.T, m reflect.Value, ctx context.Context, name string) {
	t.Helper()
	formatted := strings.Contains(name, "f") &&
		(strings.HasSuffix(name, "f") || strings.Contains(name, "fContext"))
	withCtx := strings.Contains(name, "Context")
	var args []reflect.Value
	if withCtx {
		args = append(args, reflect.ValueOf(ctx))
	}
	if formatted {
		args = append(args, reflect.ValueOf("value %d"), reflect.ValueOf(1))
	} else {
		args = append(args, reflect.ValueOf("message"),
			reflect.ValueOf("key"), reflect.ValueOf("value"))
	}
	m.Call(args)
}

// TestAPIMisc проверяет With/Log/Logf/LogAttrs/WithLogValuer.
func TestAPIMisc(t *testing.T) {
	log, _ := captureOutput(t, LevelFlood)
	ctx := context.Background()
	if got := log.With("k", "v"); got == nil {
		t.Fatal("With() = nil")
	}
	if got := With("k", "v"); got == nil {
		t.Fatal("global With() = nil")
	}
	if got := log.WithGroup("g"); got == nil {
		t.Fatal("WithGroup() = nil")
	}
	if got := WithGroup("g"); got == nil {
		t.Fatal("global WithGroup() = nil")
	}
	if got := log.WithLogValuer(nil); got != log {
		t.Fatal("WithLogValuer(nil) != log")
	}
	if got := log.WithLogValuer(testValuer{}, "g", ""); got == nil {
		t.Fatal("WithLogValuer() = nil")
	}
	if got := WithLogValuer(testValuer{}); got == nil {
		t.Fatal("global WithLogValuer() = nil")
	}
	if err := log.Log(ctx, slog.LevelInfo, "msg", "k", "v"); err != nil {
		t.Fatalf("Log() error: %v", err)
	}
	if err := Log(ctx, slog.LevelInfo, "msg"); err != nil {
		t.Fatalf("global Log() error: %v", err)
	}
	if err := log.Logf(slog.LevelInfo, "msg %d", 1); err != nil {
		t.Fatalf("Logf() error: %v", err)
	}
	if err := log.LogfContext(ctx, slog.LevelInfo, "msg %d", 1); err != nil {
		t.Fatalf("LogfContext() error: %v", err)
	}
	if err := Logf(slog.LevelInfo, "msg %d", 1); err != nil {
		t.Fatalf("global Logf() error: %v", err)
	}
	if err := LogfContext(ctx, slog.LevelInfo, "msg %d", 1); err != nil {
		t.Fatalf("global LogfContext() error: %v", err)
	}
	attrs := []slog.Attr{slog.String("k", "v")}
	if err := log.LogAttrs(ctx, slog.LevelInfo, "msg", attrs...); err != nil {
		t.Fatalf("LogAttrs() error: %v", err)
	}
	if err := LogAttrs(ctx, slog.LevelInfo, "msg", attrs...); err != nil {
		t.Fatalf("global LogAttrs() error: %v", err)
	}
	if got := log.WithAttrs(attrs); got == nil {
		t.Fatal("WithAttrs() = nil")
	}
	if got := WithAttrs(attrs); got == nil {
		t.Fatal("global WithAttrs() = nil")
	}
}

// EOF: "api_cover_test.go"
