// File: "api_globals_test.go"
//go:build go1.27

package logx

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

// TestGlobalLevels проверяет глобальные функции уровней.
func TestGlobalLevels(t *testing.T) {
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
		if f.name == "Panic" || strings.HasPrefix(f.name, "Panic") {
			func() {
				defer func() { _ = recover() }()
				callFunc(t, v, ctx, f.name)
			}()
			continue
		}
		callFunc(t, v, ctx, f.name)
	}
}

// callFunc вызывает функцию уровня с аргументами по имени.
func callFunc(t *testing.T, v reflect.Value, ctx context.Context, name string) {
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

// EOF: "api_globals_test.go"
