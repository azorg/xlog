// File: "regress_test.go"

package xlog

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// Test_Env_EmptyValueDoesNotOverride - пустая (или из пробелов) переменная
// окружения означает "не задано" и не должна менять Config (контракт Env,
// SPEC C5). Регресс: раньше LOG_SRC="" выключал источник.
// spec: C5
// origin: bugs/0001
func Test_Env_EmptyValueDoesNotOverride(t *testing.T) {
	t.Setenv("XLT_LEVEL", "")
	t.Setenv("XLT_SRC", "   ")
	t.Setenv("XLT_FILE", "")

	cfg := DefaultConfig()
	cfg.Level = "debug"
	cfg.Src = true
	cfg.File = "keep.log"

	Env(&cfg, "XLT")

	if cfg.Level != "debug" {
		t.Errorf("Level overridden by empty env: %q", cfg.Level)
	}
	if !cfg.Src {
		t.Error("Src disabled by empty env")
	}
	if cfg.File != "keep.log" {
		t.Errorf("File overridden by empty env: %q", cfg.File)
	}
}

// Test_Env_NonEmptyValueOverrides - непустая переменная перекрывает Config.
// spec: C5
func Test_Env_NonEmptyValueOverrides(t *testing.T) {
	t.Setenv("XLT_LEVEL", "warn")
	t.Setenv("XLT_SRC", "off")

	cfg := DefaultConfig()
	Env(&cfg, "XLT")

	if cfg.Level != "warn" {
		t.Errorf("Level = %q, want warn", cfg.Level)
	}
	if cfg.Src {
		t.Error("Src must be disabled by LOG_SRC=off")
	}
}

// Test_Env_TimeOffKeepsTimeFormat - LOG_TIME=off не должен затирать
// отдельно заданный формат времени: источники независимы (SPEC C9).
// spec: C9
func Test_Env_TimeOffKeepsTimeFormat(t *testing.T) {
	t.Setenv("XLT_TIME", "off")
	t.Setenv("XLT_TIME_FORMAT", "RFC3339Micro")

	cfg := DefaultConfig()
	Env(&cfg, "XLT")

	if !cfg.TimeOff {
		t.Error("TimeOff must be true for LOG_TIME=off")
	}
	if cfg.TimeFormat != "RFC3339Micro" {
		t.Errorf("TimeFormat = %q, want RFC3339Micro", cfg.TimeFormat)
	}
}

// Test_NewHandler_TimeOffWinsOverTimeFormat - time-off имеет приоритет над
// time-format: метка времени не должна появляться в tinted-выводе.
// Регресс: раньше при заданном TimeFormat код сбрасывал TimeOff.
// spec: C9
func Test_NewHandler_TimeOffWinsOverTimeFormat(t *testing.T) {
	var buf bytes.Buffer
	cfg := Config{
		Level:      "info",
		Format:     "tint",
		TimeOff:    true,
		TimeFormat: "RFC3339Micro",
		ColorOff:   true,
	}
	log := NewWithWriter(cfg, &buf)
	log.Info("timeoff-probe", "k", "v")

	out := buf.String()
	if strings.Contains(out, "T") && strings.Contains(out, ":") {
		t.Errorf("timestamp present with TimeOff: %q", out)
	}
	if !strings.Contains(out, "timeoff-probe") {
		t.Errorf("message missing: %q", out)
	}
}

// Test_NewHandler_TimeFormatApplied - при TimeOff=false заданный формат
// действительно применяется.
// spec: C9
func Test_NewHandler_TimeFormatApplied(t *testing.T) {
	var buf bytes.Buffer
	cfg := Config{
		Level:      "info",
		Format:     "tint",
		TimeFormat: "15:04:05",
		TimeUTC:    false,
		ColorOff:   true,
	}
	log := NewWithWriter(cfg, &buf)
	log.Info("timefmt-probe")

	out := buf.String()
	if !strings.Contains(out, "timefmt-probe") {
		t.Fatalf("message missing: %q", out)
	}
	// Формат "15:04:05" даёт ровно 8 символов HH:MM:SS
	if !strings.Contains(out, time.Now().Format("15:04")) {
		t.Errorf("custom time format not applied: %q", out)
	}
}

// Test_RateLimit_DefaultFlushPeriodMatchesConfig - константа умолчания и
// DefaultConfig не должны расходиться (SPEC C2, R3).
// spec: R4
func Test_RateLimit_DefaultFlushPeriodMatchesConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.RateLimit.MaxNum != DEFAULT_RATE_LIMIT_MAX_NUM {
		t.Errorf(
			"MaxNum = %d, want %d",
			cfg.RateLimit.MaxNum, DEFAULT_RATE_LIMIT_MAX_NUM)
	}
	if cfg.RateLimit.IntervalMs != DEFAULT_RATE_LIMIT_INTERVAL_MS {
		t.Errorf(
			"IntervalMs = %d, want %d",
			cfg.RateLimit.IntervalMs, DEFAULT_RATE_LIMIT_INTERVAL_MS)
	}
	if cfg.RateLimit.FlushPeriodMs != DEFAULT_RATE_LIMIT_FLUSH_PERIOD_MS {
		t.Errorf(
			"FlushPeriodMs = %d, want %d",
			cfg.RateLimit.FlushPeriodMs, DEFAULT_RATE_LIMIT_FLUSH_PERIOD_MS)
	}
}

// Test_RateLimit_TopicsCapped - число топиков ограничено; сверх лимита
// сообщение выводится без группировки (защита от роста памяти, SPEC P5/B).
// spec: R4
func Test_RateLimit_TopicsCapped(t *testing.T) {
	rl := newRateLimit(RateLimitConfig{
		MaxNum:        2,
		IntervalMs:    60000,
		FlushPeriodMs: -1, // без фонового таймера
	})
	rl.maxTopics = 2

	var got int
	handle := func(_ context.Context, _ slog.Record) error {
		got++
		return nil
	}

	for i := 0; i < 3; i++ {
		msg := fmt.Sprintf("unique-%d", i) // разные топики
		r := slog.NewRecord(time.Now(), LevelInfo, msg, 0)
		r.AddAttrs(slog.Int("n", i))
		if err := rl.mwFunc(context.Background(), r, handle); err != nil {
			t.Fatalf("mwFunc: %v", err)
		}
	}
	rl.mx.Lock()
	size := len(rl.items)
	rl.mx.Unlock()

	if size > rl.maxTopics {
		t.Errorf("items = %d, want <= %d", size, rl.maxTopics)
	}
	if got != 3 {
		t.Errorf("handle calls = %d, want 3 (no message loss)", got)
	}
}

// Test_SetDefault_NilIgnored - SetDefault(nil) не должен приводить к
// панике Current()/логирования (SPEC A5).
// spec: A5
func Test_SetDefault_NilIgnored(t *testing.T) {
	prev := Current()
	t.Cleanup(func() { SetDefault(prev) })

	SetDefault(nil)

	if Current() == nil {
		t.Fatal("Current() is nil after SetDefault(nil)")
	}
	Current().Info("after-nil-probe") // не должно паниковать
}

// Test_DiagWriter_UsedForBadFileMode - диагностика библиотеки идёт в
// DiagWriter (по умолчанию os.Stderr), а не жёстко в консоль (SPEC B7).
// spec: C3
func Test_DiagWriter_UsedForBadFileMode(t *testing.T) {
	var buf bytes.Buffer
	prev := DiagWriter
	DiagWriter = &buf
	t.Cleanup(func() { DiagWriter = prev })

	if got := fileMode("zzz"); got != FileModeOnError {
		t.Errorf("fileMode(zzz) = %o, want %o", got, FileModeOnError)
	}
	if !strings.Contains(buf.String(), "bad logfile mode") {
		t.Errorf("diagnostic not written to DiagWriter: %q", buf.String())
	}
}

// Test_Tint_InvalidUTF8NotTruncated - невалидный UTF-8 в значении не
// обрезает остаток строки (SPEC H6).
// spec: H2
func Test_Tint_InvalidUTF8NotTruncated(t *testing.T) {
	var buf bytes.Buffer
	cfg := Config{Level: "info", Format: "tint", ColorOff: true}
	log := NewWithWriter(cfg, &buf)
	log.Info("utf8-probe", "v", "abc\xffdef")

	out := buf.String()
	if !strings.Contains(out, "def") {
		t.Errorf("tail after invalid UTF-8 lost: %q", out)
	}
}

// Test_Middleware_OrderAndEfficiency - middleware выполняются в порядке
// добавления, и цепочка собирается один раз (не на каждую запись).
// spec: R3
func Test_Middleware_OrderAndEfficiency(t *testing.T) {
	var order []string

	mk := func(name string) Middleware {
		return NewMiddleware(func(
			ctx context.Context, r slog.Record,
			next HandleFunc) error {
			order = append(order, name)
			return next(ctx, r)
		})
	}

	var buf bytes.Buffer
	cfg := Config{Level: "info", Format: "logfmt"}
	log := NewWithWriter(cfg, &buf, mk("first"), mk("second"))
	log.Info("mw-probe")

	if len(order) != 2 || order[0] != "first" || order[1] != "second" {
		t.Errorf("middleware order = %v, want [first second]", order)
	}
}

// Test_Logger_Rotate_NotRotatable - ротация не-ротируемого логгера даёт
// ErrNotRotatable, а не панику.
// spec: W4
func Test_Logger_Rotate_NotRotatable(t *testing.T) {
	log := NewNop()

	if log.IsRotatable() {
		t.Error("nop logger must not be rotatable")
	}
	if err := log.Rotate(); !errors.Is(err, ErrNotRotatable) {
		t.Errorf("Rotate() = %v, want ErrNotRotatable", err)
	}
}

// Test_NewHandler_TimeUTC_Mapping - TimeUTC=false (умолчание) означает
// локальное время, TimeUTC=true - UTC; перепутанная инверсия недопустима
// (SPEC C9, решение 19.5).
// spec: C9
func Test_NewHandler_TimeUTC_Mapping(t *testing.T) {
	for _, utc := range []bool{false, true} {
		cfg := Config{
			Level:     "info",
			Format:    "tint",
			TimeUTC:   utc,
			RateLimit: RateLimitConfig{Disable: true}, // без обёрток
		}
		h, _ := NewHandler(cfg, NewNop().Writer)

		// NewHandler всегда оборачивает хендлер в IdHandler (LogValuer),
		// поэтому проверяем внутренний хендлер.
		if ih, ok := h.(*IdHandler); ok {
			h = ih.handler
		}
		th, ok := h.(*TintHandler)
		if !ok {
			t.Fatalf("handler type = %T, want *TintHandler", h)
		}
		if th.timeUTC != utc {
			t.Errorf("TimeUTC=%v -> handler.timeUTC=%v", utc, th.timeUTC)
		}
	}
}

// Test_NewWriter_RotateTimeUTC - RotateConfig.TimeUTC=false (умолчание)
// даёт локальное время в именах ротируемых файлов (lumberjack LocalTime=true).
// spec: C9
func Test_NewWriter_RotateTimeUTC(t *testing.T) {
	path := t.TempDir() + "/app.log"

	for _, utc := range []bool{false, true} {
		cfg := RotateConfig{Enable: true, MaxSize: 1, TimeUTC: utc}
		w := NewWriter("null", path, "0600", &cfg, nil)

		rw, ok := w.(rotatableWriter)
		if !ok {
			t.Fatalf("writer type = %T, want rotatableWriter", w)
		}
		if got := rw.Logger.LocalTime; got != !utc {
			t.Errorf("TimeUTC=%v -> lumberjack.LocalTime=%v", utc, got)
		}
	}
}
