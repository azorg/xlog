// File: "api_extra_test.go"

package xlog

import (
	"bytes"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"
)

// Test_DefaultConfig_Values - значения по умолчанию соответствуют SPEC C2.
// spec: C2
func Test_DefaultConfig_Values(t *testing.T) {
	cfg := DefaultConfig()

	cases := []struct {
		name string
		got  any
		want any
	}{
		{"Level", cfg.Level, "info"},
		{"Pipe", cfg.Pipe, "stderr"},
		{"File", cfg.File, ""},
		{"FileMode", cfg.FileMode, "0640"},
		{"Format", cfg.Format, "tint"},
		{"TimeUTC", cfg.TimeUTC, false},
		{"Rotate.TimeUTC", cfg.Rotate.TimeUTC, false},
		{"Src", cfg.Src, true},
		{"SrcPkg", cfg.SrcPkg, true},
		{"ColorOff", cfg.ColorOff, false},
		{"Rotate.Enable", cfg.Rotate.Enable, true},
		{"Rotate.MaxSize", cfg.Rotate.MaxSize, 10},
		{"Rotate.MaxAge", cfg.Rotate.MaxAge, 10},
		{"Rotate.MaxBackups", cfg.Rotate.MaxBackups, 100},
		{"Rotate.Compress", cfg.Rotate.Compress, true},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}

// Test_OriginalConfig - конфигурация "как у slog по умолчанию".
// spec: C3
func Test_OriginalConfig(t *testing.T) {
	cfg := OriginalConfig()

	if cfg.Format != "logfmt" {
		t.Errorf("Format = %q, want logfmt", cfg.Format)
	}
	if !cfg.Src || !cfg.SrcPkg || !cfg.SrcFunc {
		t.Error("source flags must be enabled in OriginalConfig")
	}
	if cfg.IdOn || cfg.SumOn {
		t.Error("id/sum must be disabled in OriginalConfig")
	}
}

// Test_SetupOriginalConfig - SetupOriginalConfig применяет конфигурацию к
// глобальному логгеру и возвращает её.
// spec: A4
func Test_SetupOriginalConfig(t *testing.T) {
	prev := Current()
	prevSlog := slog.Default()
	t.Cleanup(func() {
		SetDefault(prev)
		slog.SetDefault(prevSlog)
	})

	cfg := SetupOriginalConfig()

	if cfg.Format != "logfmt" {
		t.Errorf("Format = %q, want logfmt", cfg.Format)
	}
	if Current() == nil {
		t.Fatal("Current() is nil after SetupOriginalConfig")
	}
}

// Test_NewLog_WritesToFile - мост к стандартному log пишет через
// настроенный writer.
// spec: A3
func Test_NewLog_WritesToFile(t *testing.T) {
	path := t.TempDir() + "/std.log"
	cfg := Config{Level: "info", Pipe: "null", File: path, Format: "logfmt"}

	logger := NewLog(cfg)
	logger.Print("stdlog-probe")

	data := readFile(t, path)
	if !strings.Contains(data, "stdlog-probe") {
		t.Errorf("std log message not written: %q", data)
	}
}

// Test_NewStdHandler - стандартный хендлер создаётся и управляет уровнем.
// spec: H1
func Test_NewStdHandler(t *testing.T) {
	cfg := Config{Level: "crit", Format: "default"}
	h, level := NewStdHandler(cfg)

	if h == nil || level == nil {
		t.Fatal("NewStdHandler returned nil")
	}
	if level.Level() != LevelCrit {
		t.Errorf("level = %v, want %v", level.Level(), LevelCrit)
	}
}

// Test_FromSlog_Slog - конверсия slog -> xlog -> slog без потери вывода.
// spec: A8
func Test_FromSlog_Slog(t *testing.T) {
	var buf bytes.Buffer
	slogger := slog.New(slog.NewTextHandler(&buf, nil))
	xlogger := FromSlog(slogger)

	if xlogger.Slog() != slogger {
		t.Error("Slog() must return the original *slog.Logger")
	}
	xlogger.Info("converted-probe", "k", "v")

	if !strings.Contains(buf.String(), "converted-probe") {
		t.Errorf("message lost during conversion: %q", buf.String())
	}
}

// Test_NewNop_Discards - nop-логгер ничего не пишет и никого не пропускает.
// spec: A7
func Test_NewNop_Discards(t *testing.T) {
	log := NewNop()

	if log.Enabled(nil, LevelError) {
		t.Error("nop logger must have Enabled=false for any level")
	}
	log.Error("must-not-appear") // не должно паниковать
	if log.Slog().Enabled(nil, LevelError) {
		t.Error("nop slog logger must have Enabled=false")
	}
}

// Test_Helpers - пустые/неинтересные значения не создают атрибутов.
// spec: A12
func Test_Helpers(t *testing.T) {
	if a := Err(nil); a.Key != "" {
		t.Errorf("Err(nil) = %v, want empty attr", a)
	}
	if a := String("k", ""); a.Key != "" {
		t.Errorf("String empty = %v, want empty attr", a)
	}
	if a := Int("k", 0); a.Key != "" {
		t.Errorf("Int 0 = %v, want empty attr", a)
	}
	if a := Bool("k", false); a.Key != "" {
		t.Errorf("Bool false = %v, want empty attr", a)
	}
	if a := String("k", "v"); a.Key != "k" || a.Value.String() != "v" {
		t.Errorf("String = %v, want k=v", a)
	}
	if a := Int("k", 7); a.Key != "k" || a.Value.Int64() != 7 {
		t.Errorf("Int = %v, want k=7", a)
	}
	if a := Bool("k", true); a.Key != "k" || !a.Value.Bool() {
		t.Errorf("Bool = %v, want k=true", a)
	}
}

// Test_NewLineWriter - писатель в канал завершает строки "\r\n".
// spec: W3
func Test_NewLineWriter(t *testing.T) {
	var buf bytes.Buffer
	w := NewLineWriter(&buf)

	if _, err := w.Write([]byte("one\ntwo\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got, want := buf.String(), "one\r\ntwo\r\n"; got != want {
		t.Errorf("NewLineWriter output = %q, want %q", got, want)
	}
}

// Test_NewMultiWriter - набор приёмников получает одну и ту же запись.
// spec: W2
func Test_NewMultiWriter(t *testing.T) {
	var a, b bytes.Buffer
	mw := NewMultiWriter()
	mw.Add(&a)
	mw.Add(&b)

	if _, err := mw.Write([]byte("multi\n")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if a.String() != "multi\n" || b.String() != "multi\n" {
		t.Errorf("multi writer output = %q/%q", a.String(), b.String())
	}
}

// Test_NewIdHandler_IdAndSum - идентификатор и контрольная сумма попадают
// в запись, а xlogscan-формат остаётся разбираемым.
// spec: K1
func Test_NewIdHandler_IdAndSum(t *testing.T) {
	var buf bytes.Buffer
	cfg := Config{
		Level:    "info",
		Format:   "json",
		IdOn:     true,
		SumOn:    true,
		SumAlone: true, // КС отдельным атрибутом logSum
	}
	log := NewWithWriter(cfg, &buf)
	log.Info("id-sum-probe", "k", "v")

	out := buf.String()
	if !strings.Contains(out, "logId") {
		t.Errorf("logId missing: %q", out)
	}
	if !strings.Contains(out, "logSum") {
		t.Errorf("logSum missing with SumAlone: %q", out)
	}
	if !strings.Contains(out, "id-sum-probe") {
		t.Errorf("message missing: %q", out)
	}
}

// Test_NewMiddlewareNoPasswd_HidesSecret - значения "секретных" ключей
// скрываются до вывода (SPEC B2).
// spec: R2
func Test_NewMiddlewareNoPasswd_HidesSecret(t *testing.T) {
	var buf bytes.Buffer
	cfg := Config{Level: "info", Format: "logfmt", ColorOff: true}
	log := NewWithWriter(cfg, &buf, NewMiddlewareNoPasswd())

	log.Info("auth", "password", "s3cr3t", "user", "bob")

	out := buf.String()
	if strings.Contains(out, "s3cr3t") {
		t.Errorf("password leaked: %q", out)
	}
	if !strings.Contains(out, "bob") {
		t.Errorf("non-secret attribute lost: %q", out)
	}
}

// Test_NewMiddlewareNoPasswd_CustomKeys - явный список ключей (регистр не
// важен) и значения других типов не ломают запись.
// spec: R2
func Test_NewMiddlewareNoPasswd_CustomKeys(t *testing.T) {
	var buf bytes.Buffer
	cfg := Config{Level: "info", Format: "logfmt", ColorOff: true}
	log := NewWithWriter(cfg, &buf, NewMiddlewareNoPasswd("ApiKey"))

	log.Info("auth", "apikey", "top-secret", "n", 7)

	out := buf.String()
	if strings.Contains(out, "top-secret") {
		t.Errorf("secret leaked: %q", out)
	}
	if !strings.Contains(out, "n=7") {
		t.Errorf("non-secret attribute lost: %q", out)
	}
}

// Test_Sprint_Types - Sprint выводит структуры/время/Stringer читаемо.
// spec: A13
func Test_Sprint_Types(t *testing.T) {
	type item struct {
		Name string `json:"name"`
		Num  int    `json:"num"`
	}

	out := Sprint(item{Name: "x", Num: 2})
	if !strings.Contains(out, "name") || !strings.Contains(out, "x") {
		t.Errorf("Sprint struct = %q", out)
	}

	tm := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	if out := Sprint(tm); !strings.Contains(out, "2026") {
		t.Errorf("Sprint time = %q", out)
	}
	if out := Sprint(complex(1, 2)); out == "" {
		t.Error("Sprint complex returned empty string")
	}
}

// Test_Version_MatchesFile - Version() совпадает с VERSION.txt.
// spec: A15
func Test_Version_MatchesFile(t *testing.T) {
	got := Version()
	want := strings.TrimSpace(readFile(t, "VERSION.txt"))

	if got == "" || got != want {
		t.Errorf("Version() = %q, want %q", got, want)
	}
}

// readFile читает файл как строку (тестовый помощник).
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}
