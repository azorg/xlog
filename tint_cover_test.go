// File: "tint_cover_test.go"
//go:build go1.27

package xlog

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"runtime"
	"strings"
	"testing"
	"time"
)

type tintValuer struct{}

func (tintValuer) LogValue() slog.Value { return slog.StringValue("valuer") }

// TestTintHandler проверяет форматирование и атрибуты tint-хендлера.
// spec: H2
func TestTintHandler(t *testing.T) {
	var buf bytes.Buffer
	opts := &TintOptions{
		Level:      slog.LevelDebug,
		AddSource:  true,
		SourcePkg:  true,
		SourceFunc: true,
		TimeUTC:    true,
		TimeFormat: "15:04:05",
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			return a
		},
	}
	h := NewTintHandler(&buf, opts)
	log := slog.New(h)
	ctx := context.Background()
	if !h.Enabled(ctx, slog.LevelInfo) {
		t.Fatal("Enabled(info) = false")
	}
	if h.Enabled(ctx, slog.Level(-100)) {
		t.Fatal("Enabled(below) = true")
	}
	log.Debug("msg", "k", "v", "err", errors.New("boom"),
		"t", time.Now(), "d", time.Second, "n", 42, "f", 1.5,
		"nested", struct{ A int }{1}, "nil", nil, "valuer", tintValuer{})
	log.WithGroup("grp").Info("grouped", "a", "b")
	log.With("attr", "x").Warn("with attrs")

	var pcs [1]uintptr
	runtime.Callers(1, pcs[:])
	rec := slog.NewRecord(time.Now(), slog.LevelInfo, "record", pcs[0])
	rec.Add("k", "v")
	if s := h.FormatString(rec); s == "" {
		t.Fatal("FormatString() is empty")
	}
	if err := h.Handle(ctx, rec); err != nil {
		t.Fatalf("Handle() error: %v", err)
	}
	if got := h.WithAttrs([]slog.Attr{slog.String("x", "y")}); got == nil {
		t.Fatal("WithAttrs() = nil")
	}
	if got := h.WithGroup("g"); got == nil {
		t.Fatal("WithGroup() = nil")
	}
	if buf.Len() == 0 {
		t.Fatal("no output")
	}
}

// TestTintNoColor проверяет отключение цвета/уровня/расширения.
// spec: H3
func TestTintNoColor(t *testing.T) {
	var buf bytes.Buffer
	h := NewTintHandler(&buf, &TintOptions{
		NoColor: true, NoLevel: true, NoExt: true,
		AddSource: true, TimeUTC: false,
	})
	log := slog.New(h)
	log.Info("plain", "k", "v")
	if strings.Contains(buf.String(), "\x1b[") {
		t.Fatalf("output has ANSI: %q", buf.String())
	}
	if err := h.Handle(context.Background(), slog.Record{}); err != nil {
		t.Fatalf("Handle(empty) error: %v", err)
	}
}

// EOF: "tint_cover_test.go"
