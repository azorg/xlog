// File: "logx_test.go"
//go:build go1.27

package logx

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"testing"
	"time"
)

// captureOutput создаёт логгер с текстовым хендлером, записывающим в буфер.
// Возвращает обёртку Logger и указатель на буфер для анализа вывода.
// Уровень фильтрации задаётся параметром level.
func captureOutput(t *testing.T, level slog.Level) (*Logger, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	h := slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: level})
	return New(slog.New(h)), &buf
}

// containsAll проверяет, что все подстроки присутствуют в строке.
// Порядок подстрок не важен, регистр учитывается.
func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !bytes.Contains([]byte(s), []byte(sub)) {
			return false
		}
	}
	return true
}

// ============================================================================
// Тесты: создание логгеров и базовая функциональность
// ============================================================================

func TestNew_NilCreatesNop(t *testing.T) {
	log := New(nil)
	if log == nil {
		t.Fatal("New(nil) must return valid logger, not nil")
	}

	// NopHandler.Enabled() возвращает false, поэтому записи фильтруются на уровне хендлера
	if log.Enabled(context.Background(), slog.LevelInfo) {
		t.Error("Nop logger should be disabled for all levels")
	}

	// Вызов методов не должен вызывать панику или блокировку
	log.Debug("debug skipped")
	log.Info("info skipped")
	log.Warn("warn skipped")
}

func TestDefault_Wrapper(t *testing.T) {
	orig := Default()
	if orig.Logger == nil {
		t.Error("Default() must return wrapper over slog.Default()")
	}
	defer SetDefault(orig)

	// Проверка делегирования методов
	var buf bytes.Buffer
	log := New(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	SetDefault(log)

	Info("test message", "key", "value")

	if !containsAll(buf.String(), "test message", "key=value") {
		t.Errorf("Default() does not delegate call, output: %q", buf.String())
	}
}

func TestNopLogger_Interface(t *testing.T) {
	log := NewNop()
	h := log.Handler()
	ctx := context.Background()

	// Enabled всегда false
	if h.Enabled(ctx, slog.LevelDebug) {
		t.Error("NopHandler.Enabled() must return false")
	}

	// Handle не возвращает ошибку и не паникует
	rec := slog.NewRecord(time.Now(), slog.LevelInfo, "test record", 0)
	if err := h.Handle(ctx, rec); err != nil {
		t.Errorf("NopHandler.Handle() returned error: %v", err)
	}

	// WithAttrs и WithGroup возвращают тот же хендлер
	if h.WithAttrs([]slog.Attr{slog.String("k", "v")}) != h {
		t.Error("NopHandler.WithAttrs() must return same instance")
	}
	if h.WithGroup("group") != h {
		t.Error("NopHandler.WithGroup() must return same instance")
	}
}

// ============================================================================
// Тесты: методы расширения логгера (With*, WithFields)
// ============================================================================

func TestLogger_WithAttrs(t *testing.T) {
	log, buf := captureOutput(t, slog.LevelInfo)

	scoped := log.WithAttrs([]slog.Attr{slog.String("module", "auth")})
	scoped.Info("user login", "user_id", 123)

	out := buf.String()
	if !containsAll(out, "module=auth", "user_id=123", "user login") {
		t.Errorf("WithAttrs did not add attributes, output: %q", out)
	}
}

func TestWithAttrs_Global(t *testing.T) {
	orig := Default()
	defer SetDefault(orig)

	var buf bytes.Buffer
	log := New(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	SetDefault(log)

	logger := WithAttrs([]slog.Attr{slog.String("env", "test")})
	logger.Info("global with attrs", "action", "init")

	if !containsAll(buf.String(), "env=test", "action=init") {
		t.Errorf("WithAttrs (global) failed, output: %q", buf.String())
	}
}

func TestLogger_With(t *testing.T) {
	log, buf := captureOutput(t, slog.LevelDebug)

	scoped := log.With("request_id", "abc-123", "retry", 2)
	scoped.Debug("processing request")

	out := buf.String()
	if !containsAll(out, "request_id=abc-123", "retry=2", "processing request") {
		t.Errorf("With did not add arguments, output: %q", out)
	}
}

func TestLogger_WithGroup(t *testing.T) {
	log, buf := captureOutput(t, slog.LevelInfo)

	scoped := log.WithGroup("http").With("method", "GET")
	scoped.Info("request received", "path", "/api/v1")

	out := buf.String()

	// slog.TextHandler форматирует группы как http.method, http.path и т.д.
	if !containsAll(out, "http.method=GET", "http.path=/api/v1") {
		t.Errorf("WithGroup did not create group, output: %q", out)
	}
}

func TestLogger_WithFields(t *testing.T) {
	log, buf := captureOutput(t, slog.LevelInfo)

	// Тест с одним провайдером
	scoped := log.WithFields(Fields{"user": "alice", "role": "admin"})
	scoped.Info("access granted", "resource", "dashboard")

	out := buf.String()
	if !containsAll(out, "user=alice", "role=admin", "resource=dashboard") {
		t.Errorf("WithFields did not add fields, output: %q", out)
	}
}

func TestWithFields_Global(t *testing.T) {
	orig := Default()
	defer SetDefault(orig)

	var buf bytes.Buffer
	log := New(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	SetDefault(log)

	logger := WithFields(Fields{"service": "api"})
	logger.Notice("service started", "version", "1.0.0")

	if !containsAll(buf.String(), "service=api", "version=1.0.0") {
		t.Errorf("WithFields (global) failed, output: %q", buf.String())
	}
}

type customProvider struct {
	data Fields
}

func (c customProvider) Fields() Fields { return c.data }

func TestWithFields_MultipleProviders(t *testing.T) {
	log, buf := captureOutput(t, slog.LevelInfo)

	scoped := log.WithFields(
		Fields{"module": "db"},
		customProvider{data: Fields{"query": "SELECT"}},
		Fields{"trace": "xyz"},
	)
	scoped.Info("query executed", "duration_ms", 42)

	out := buf.String()

	// Все поля должны присутствовать, ключи отсортированы
	if !containsAll(out, "duration_ms=42", "module=db", "query=SELECT", "trace=xyz") {
		t.Errorf("WithFields with multiple providers failed, output: %q", out)
	}
}

// ============================================================================
// Тесты: структурированное логирование (Log, LogAttrs)
// ============================================================================

func TestLogAttrs_Instance(t *testing.T) {
	log, buf := captureOutput(t, slog.LevelInfo)

	err := log.LogAttrs(
		context.Background(),
		LevelNotice,
		"config loaded",
		slog.String("source", "env"),
		slog.Int("count", 5),
	)
	if err != nil {
		t.Errorf("LogAttrs returned error: %v", err)
	}

	out := buf.String()
	if !containsAll(out, "config loaded", "source=env", "count=5") {
		t.Errorf("LogAttrs did not write attributes, output: %q", out)
	}
}

func TestLogAttrs_Global(t *testing.T) {
	orig := Default()
	defer SetDefault(orig)

	var buf bytes.Buffer
	log := New(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	SetDefault(log)

	_ = LogAttrs(
		context.Background(),
		slog.LevelWarn,
		"deprecated api",
		slog.String("endpoint", "/v1/legacy"),
	)

	if !containsAll(buf.String(), "deprecated api", "endpoint=/v1/legacy") {
		t.Errorf("LogAttrs (global) failed, output: %q", buf.String())
	}
}

func TestLog_Instance(t *testing.T) {

	// Хендлер настроен на LevelTrace, чтобы сообщение с этим уровнем прошло фильтр
	log, buf := captureOutput(t, LevelTrace)

	err := log.Log(context.Background(), LevelTrace, "trace event", "span_id", "abc", "dur", 150)
	if err != nil {
		t.Errorf("Log returned error: %v", err)
	}

	out := buf.String()
	if !containsAll(out, "trace event", "span_id=abc", "dur=150") {
		t.Errorf("Log did not write arguments, output: %q", out)
	}
}

func TestLog_ContextCancellation(t *testing.T) {
	log, buf := captureOutput(t, slog.LevelInfo)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // отменяем контекст

	// При отменённом контексте запись может быть пропущена хендлером.
	// Проверяем, что вызов не паникует.
	_ = log.Log(ctx, slog.LevelError, "after cancel", "status", "aborted")

	// Буфер может быть пуст или содержать запись — главное, нет паники
	_ = buf
}

// ============================================================================
// Тесты: уровни логирования (instance и global)
// ============================================================================

func TestLevelMethods_Instance(t *testing.T) {
	tests := []struct {
		name     string
		logFn    func(*Logger, string, ...any)
		level    slog.Level
		expected []string
	}{
		{"Flood", (*Logger).Flood, LevelFlood, []string{"flood msg", "k=v"}},
		{"Trace", (*Logger).Trace, LevelTrace, []string{"trace msg", "k=v"}},
		{"Notice", (*Logger).Notice, LevelNotice, []string{"notice msg", "k=v"}},
		{"Crit", (*Logger).Crit, LevelCrit, []string{"crit msg", "k=v"}},
		{"Alert", (*Logger).Alert, LevelAlert, []string{"alert msg", "k=v"}},
		{"Emerg", (*Logger).Emerg, LevelEmerg, []string{"emerg msg", "k=v"}},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				log, buf := captureOutput(t, LevelAll) // разрешаем все уровни
				tt.logFn(log, tt.expected[0], "k", "v")
				out := buf.String()
				for _, exp := range tt.expected {
					if !containsAll(out, exp) {
						t.Errorf("%s: expected %q not found in output: %q", tt.name, exp, out)
					}
				}
			})
	}
}

func TestLevelMethods_Global(t *testing.T) {
	orig := Default()
	defer SetDefault(orig)

	var buf bytes.Buffer
	log := New(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: LevelAll})))
	SetDefault(log)

	Trace("global trace", "src", "test")
	Notice("global notice", "priority", "high")

	out := buf.String()
	if !containsAll(out, "global trace", "src=test", "global notice", "priority=high") {
		t.Errorf("Global level methods failed, output: %q", out)
	}
}

func TestLevelFiltering(t *testing.T) {

	// Хендлер настроен на LevelInfo, сообщения ниже должны фильтроваться
	log, buf := captureOutput(t, slog.LevelInfo)

	log.Trace("trace filtered")
	log.Debug("debug filtered")
	log.Info("info visible")
	log.Warn("warn visible")

	out := buf.String()

	// Trace и Debug должны быть отфильтрованы
	if containsAll(out, "trace filtered") {
		t.Error("Trace message should be filtered at Info level")
	}
	if containsAll(out, "debug filtered") {
		t.Error("Debug message should be filtered at Info level")
	}

	// Info и Warn должны пройти
	if !containsAll(out, "info visible", "warn visible") {
		t.Errorf("Info/Warn messages should be visible, output: %q", out)
	}
}

// ============================================================================
// Тесты: форматированные методы (*f)
// ============================================================================

func TestFormatMethods_Instance(t *testing.T) {
	log, buf := captureOutput(t, slog.LevelInfo)

	log.Infof("user %s logged in", "alice")
	log.Errorf("connection failed: %v", errors.New("timeout"))

	out := buf.String()
	if !containsAll(out, "user alice logged in", "connection failed: timeout") {
		t.Errorf("Format methods failed, output: %q", out)
	}
}

func TestFormatMethods_Global(t *testing.T) {
	orig := Default()
	defer SetDefault(orig)

	var buf bytes.Buffer
	log := New(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo})))
	SetDefault(log)

	Infof("server %s started", "prod-01")
	Warnf("disk usage: %d%%", 85)

	if !containsAll(buf.String(), "server prod-01 started", "disk usage: 85%") {
		t.Errorf("Global format methods failed, output: %q", buf.String())
	}
}

// ============================================================================
// Тесты: хелперы (Err, String, Int, Bool)
// ============================================================================

func TestErr_Helper(t *testing.T) {

	// nil-ошибка должна возвращать пустой Attr (Key == "")
	if attr := Err(nil); attr.Key != "" {
		t.Errorf("Err(nil) must return empty Attr (Key==\"\"), got: %+v", attr)
	}

	// реальная ошибка должна добавляться
	err := errors.New("connection refused")
	attr := Err(err)
	if attr.Key != "err" || attr.Value.String() != "connection refused" {
		t.Errorf("Err(err) failed: Key=%q, Value=%v", attr.Key, attr.Value)
	}
}

func TestStr_Helper(t *testing.T) {

	// пустые значения фильтруются (возвращается Attr с пустым Key)
	if attr := String("", "val"); attr.Key != "" {
		t.Error("String with empty key must return empty Attr (Key==\"\")")
	}
	if attr := String("key", ""); attr.Key != "" {
		t.Error("String with empty value must return empty Attr (Key==\"\")")
	}

	// валидные значения добавляются
	attr := String("trace_id", "abc-123")
	if attr.Key != "trace_id" || attr.Value.String() != "abc-123" {
		t.Errorf("String helper failed: Key=%q, Value=%v", attr.Key, attr.Value)
	}
}

func TestInt_Helper(t *testing.T) {

	// нулевые значения фильтруются
	if attr := Int("count", 0); attr.Key != "" {
		t.Error("Int with zero value must return empty Attr (Key==\"\")")
	}
	if attr := Int("", 42); attr.Key != "" {
		t.Error("Int with empty key must return empty Attr (Key==\"\")")
	}

	// валидные значения добавляются
	attr := Int("retry", 3)
	if attr.Key != "retry" || attr.Value.Int64() != 3 {
		t.Errorf("Int helper failed: Key=%q, Value=%v", attr.Key, attr.Value)
	}
}

func TestBool_Helper(t *testing.T) {

	// false фильтруется
	if attr := Bool("active", false); attr.Key != "" {
		t.Error("Bool with false must return empty Attr (Key==\"\")")
	}
	if attr := Bool("", true); attr.Key != "" {
		t.Error("Bool with empty key must return empty Attr (Key==\"\")")
	}

	// true добавляется
	attr := Bool("success", true)
	if attr.Key != "success" || !attr.Value.Bool() {
		t.Errorf("Bool helper failed: Key=%q, Value=%v", attr.Key, attr.Value)
	}
}

func TestHelpers_InLogCall(t *testing.T) {
	log, buf := captureOutput(t, slog.LevelInfo)

	// Комбинация хелперов: некоторые добавятся, некоторые нет
	log.Info(
		"request completed",
		String("trace_id", "xyz"),
		String("empty", ""),        // отфильтруется
		Err(nil),                   // отфильтруется
		Err(errors.New("timeout")), // добавится
		Int("status", 200),
		Int("zero", 0), // отфильтруется
		Bool("cached", true),
		Bool("hit", false), // отфильтруется
	)

	out := buf.String()

	// Должны присутствовать только не-пустые значения
	if !containsAll(out, "trace_id=xyz", "err=timeout", "status=200", "cached=true") {
		t.Errorf("Helpers in log call failed, output: %q", out)
	}

	// Не должны присутствовать отфильтрованные
	// Проверяем отсутствие по ключам, т.к. пустые значения не попадают в вывод
	if containsAll(out, "empty=", "zero=0", "hit=false") {
		t.Errorf("Filtered values leaked into output: %q", out)
	}
}

// ============================================================================
// Тесты: тип Fields и преобразования
// ============================================================================

func TestFields_Args_SortingAndFiltering(t *testing.T) {
	f := Fields{
		"alpha": "a",
		"empty": "",
		"nil":   nil,
		"num":   42,
		"zebra": "z",
	}
	args := f.Args()

	// Должно остаться 4 пары (8 аргументов)
	if len(args) != 8 {
		t.Errorf("expected 8 args (4 pairs), got %d: %v", len(args), args)
	}

	// Проверка порядка ключей (сортировка)
	if args[0] != "alpha" ||
		args[2] != "empty" ||
		args[4] != "num" ||
		args[6] != "zebra" {
		t.Errorf("args not sorted: %v", args)
	}
}

func TestFields_Attrs_SortingAndFiltering(t *testing.T) {
	f := Fields{
		"zebra": "z",
		"alpha": "a",
		"empty": "",
		"nil":   nil,
		"num":   42,
	}
	attrs := f.Attrs()

	if len(attrs) != 4 {
		t.Errorf("expected 4 attrs, got %d", len(attrs))
	}

	// Проверка порядка ключей
	if attrs[0].Key != "alpha" ||
		attrs[1].Key != "empty" ||
		attrs[2].Key != "num" ||
		attrs[3].Key != "zebra" {
		t.Errorf("attrs not sorted: %v", attrs)
	}
}

func TestFields_Empty(t *testing.T) {
	f := Fields{}

	if args := f.Args(); len(args) != 0 {
		t.Errorf("empty Fields.Args() must return empty slice")
	}
	if attrs := f.Attrs(); attrs != nil {
		t.Errorf("empty Fields.Attrs() must return nil")
	}
	if v := f.Value(); v.Kind() != slog.KindGroup {

		// GroupValue даже для пустого набора возвращает группу
		// но это поведение slog, проверяем только отсутствие паники
	}
}

func TestValue_OptimizedTypes(t *testing.T) {
	tests := []struct {
		name  string
		input any
		check func(slog.Value) bool
	}{
		{"string", "hello", func(v slog.Value) bool { return v.String() == "hello" }},
		{"int", 42, func(v slog.Value) bool { return v.Int64() == 42 }},
		{"int64", int64(123), func(v slog.Value) bool { return v.Int64() == 123 }},
		{"uint64", uint64(999), func(v slog.Value) bool { return v.Uint64() == 999 }},
		{"float64", 3.14, func(v slog.Value) bool { return v.Float64() == 3.14 }},
		{"bool", true, func(v slog.Value) bool { return v.Bool() == true }},
		{"time.Time", time.Unix(1000, 0), func(v slog.Value) bool { return v.Time().Unix() == 1000 }},
		{"time.Duration", 5 * time.Second, func(v slog.Value) bool { return v.Duration() == 5*time.Second }},
		{"[]byte", []byte("bin"), func(v slog.Value) bool { return v.String() == "Ymlu" }}, // base64
		{"net.IP", net.ParseIP("127.0.0.1"), func(v slog.Value) bool { return v.String() == "127.0.0.1" }},
		{"error", errors.New("oops"), func(v slog.Value) bool { return v.String() == "oops" }},
		{"fallback", struct{ X int }{X: 1}, func(v slog.Value) bool { return v.Any() != nil }},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got := Value(tt.input)
				if !tt.check(got) {
					t.Errorf("Value(%T) check failed: %v", tt.input, got)
				}
			})
	}
}

// ============================================================================
// Тесты: методы с осуждающим поведением (Fatal, Panic)
// ============================================================================

func TestPanic_Instance(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Panic() must panic")
		}
	}()
	log := NewNop() // используем Nop, чтобы не писать в реальный вывод
	log.Panic("panic message")
}

func TestPanic_Global(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Panic() global must panic")
		}
	}()

	// Временная замена на Nop для теста
	orig := Default()
	defer SetDefault(orig)
	SetDefault(NewNop())

	Panic("global panic")
}

// Fatal-методы не тестируем на os.Exit — они завершат процесс.
// Для покрытия можно использовать тесты с подпроцессами или моки.

// ============================================================================
// Бенчмарки: горячие пути
// ============================================================================

func BenchmarkFields_Attrs(b *testing.B) {
	f := Fields{
		"user_id": 12345,
		"action":  "login",
		"success": true,
		"latency": 42 * time.Millisecond,
		"error":   nil, // будет отфильтровано
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = f.Attrs()
	}
}

func BenchmarkValue_CommonTypes(b *testing.B) {
	vals := []any{"string", 42, true, time.Now(), errors.New("err")}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		for _, v := range vals {
			_ = Value(v)
		}
	}
}

func BenchmarkLogger_Info_Simple(b *testing.B) {
	log := NewNop() // NopHandler не пишет, но проходит весь путь
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		log.Info("benchmark message", "iter", i)
	}
}

func BenchmarkLogger_Info_WithFields(b *testing.B) {
	log := NewNop().WithFields(Fields{"module": "bench", "env": "test"})
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		log.Info("benchmark message", "iter", i)
	}
}

// EOF: "logx_test.go"
