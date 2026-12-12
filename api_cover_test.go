// File: "api_cover_test.go"
//go:build go1.27

package xlog

import (
	"context"
	"log/slog"
	"reflect"
	"strings"
	"testing"
)

type coverValuer struct{}

func (coverValuer) LogValue() slog.Value {
	return slog.GroupValue(slog.String("k", "v"))
}

// TestLoggerLevels проверяет все методы уровней.
// spec: A9, L1
func TestLoggerLevels(t *testing.T) {
	log := Default()
	log.SetLevel(LevelFlood)
	ctx := context.Background()
	oldFatal := FatalFunc
	FatalFunc = func(int) {}
	defer func() { FatalFunc = oldFatal }()
	for _, level := range []string{"Flood", "Trace", "Debug", "Info",
		"Notice", "Warn", "Error", "Crit", "Alert", "Emerg", "Fatal", "Panic"} {
		for _, suffix := range []string{"", "Context", "f", "fContext"} {
			name := level + suffix
			m := reflect.ValueOf(log).MethodByName(name)
			if !m.IsValid() {
				t.Fatalf("method %s not found", name)
			}
			if level == "Panic" {
				func() {
					defer func() { _ = recover() }()
					callLoggerMethod(t, m, ctx, name)
				}()
				continue
			}
			callLoggerMethod(t, m, ctx, name)
		}
	}
}

func callLoggerMethod(t *testing.T, m reflect.Value, ctx context.Context, name string) {
	t.Helper()
	formatted := strings.HasSuffix(name, "f") || strings.Contains(name, "fContext")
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

// TestGlobalLevels проверяет глобальные функции уровней.
// spec: A9
func TestGlobalLevels(t *testing.T) {
	saved := Current()
	defer SetDefault(saved)
	SetDefault(Default())
	ctx := context.Background()
	oldFatal := FatalFunc
	FatalFunc = func(int) {}
	defer func() { FatalFunc = oldFatal }()
	funcs := []struct {
		name string
		fn   any
	}{
		{"Flood", Flood},
		{"FloodContext", FloodContext},
		{"Floodf", Floodf},
		{"FloodfContext", FloodfContext},
		{"Trace", Trace},
		{"TraceContext", TraceContext},
		{"Tracef", Tracef},
		{"TracefContext", TracefContext},
		{"Debug", Debug},
		{"DebugContext", DebugContext},
		{"Debugf", Debugf},
		{"DebugfContext", DebugfContext},
		{"Info", Info},
		{"InfoContext", InfoContext},
		{"Infof", Infof},
		{"InfofContext", InfofContext},
		{"Notice", Notice},
		{"NoticeContext", NoticeContext},
		{"Noticef", Noticef},
		{"NoticefContext", NoticefContext},
		{"Warn", Warn},
		{"WarnContext", WarnContext},
		{"Warnf", Warnf},
		{"WarnfContext", WarnfContext},
		{"Error", Error},
		{"ErrorContext", ErrorContext},
		{"Errorf", Errorf},
		{"ErrorfContext", ErrorfContext},
		{"Crit", Crit},
		{"CritContext", CritContext},
		{"Critf", Critf},
		{"CritfContext", CritfContext},
		{"Alert", Alert},
		{"AlertContext", AlertContext},
		{"Alertf", Alertf},
		{"AlertfContext", AlertfContext},
		{"Emerg", Emerg},
		{"EmergContext", EmergContext},
		{"Emergf", Emergf},
		{"EmergfContext", EmergfContext},
		{"Fatal", Fatal},
		{"FatalContext", FatalContext},
		{"Fatalf", Fatalf},
		{"FatalfContext", FatalfContext},
		{"Panic", Panic},
		{"PanicContext", PanicContext},
		{"Panicf", Panicf},
		{"PanicfContext", PanicfContext},
	}
	for _, f := range funcs {
		v := reflect.ValueOf(f.fn)
		if strings.HasPrefix(f.name, "Panic") {
			func() {
				defer func() { _ = recover() }()
				callGlobal(t, v, ctx, f.name)
			}()
			continue
		}
		callGlobal(t, v, ctx, f.name)
	}
}

func callGlobal(t *testing.T, v reflect.Value, ctx context.Context, name string) {
	t.Helper()
	formatted := strings.HasSuffix(name, "f") || strings.Contains(name, "fContext")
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
	v.Call(args)
}

// TestAPIMisc проверяет With/Log/Logf/LogAttrs/WithLogValuer/WithMiddleware.
// spec: A5, A6, A7
func TestAPIMisc(t *testing.T) {
	log := Default()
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
	if got := log.WithLogValuer(coverValuer{}, "g", ""); got == nil {
		t.Fatal("WithLogValuer() = nil")
	}
	if got := WithLogValuer(coverValuer{}); got == nil {
		t.Fatal("global WithLogValuer() = nil")
	}
	if got := log.WithMiddleware(); got != log {
		t.Fatal("WithMiddleware() != log")
	}
	if got := log.WithMiddleware(NewMiddleware(func(ctx context.Context, r slog.Record, next HandleFunc) error { return next(ctx, r) })); got == nil {
		t.Fatal("WithMiddleware(mw) = nil")
	}
	if got := WithMiddleware(NewMiddleware(func(ctx context.Context, r slog.Record, next HandleFunc) error { return next(ctx, r) })); got == nil {
		t.Fatal("global WithMiddleware(mw) = nil")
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
