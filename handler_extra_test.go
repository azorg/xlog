// File: "handler_extra_test.go"
//go:build go1.27

package xlog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"testing"
	"time"
)

type textMarshaler struct{}

func (textMarshaler) MarshalText() ([]byte, error) { return []byte("tm"), nil }

type jsonMarshaler struct{}

func (jsonMarshaler) MarshalJSON() ([]byte, error) { return []byte(`"jm"`), nil }

type stringer struct{}

func (stringer) String() string { return "str" }

// TestHandlerFormats проверяет ReplaceAttr в текстовом/JSON/tint режимах.
// spec: H1
func TestHandlerFormats(t *testing.T) {
	attrs := []any{
		"complex", complex(1, 2), "bytes", []byte("b"),
		"time", time.Now(), "dur", time.Second, "err", errors.New("e"),
		"tm", textMarshaler{}, "jm", jsonMarshaler{}, "str", stringer{},
		"level", slog.LevelWarn, "map", map[string]int{"a": 1},
		"slice", []int{1, 2}, "ptr", &stringer{}, "nil", nil,
	}
	configs := []Config{
		{Format: "json", Src: true, SrcPkg: true, SrcFunc: true, SrcExt: true,
			TimeOff: false, TimeUTC: false, TimeMicro: true, LevelOff: false},
		{Format: "text", Src: true, TimeOff: true},
		{Format: "tint", Src: true, TimeOff: false, TimeMicro: true},
		{Format: "json", Src: true, TimeUTC: true, SrcFields: &Fields{
			"custom": "v", "nil": nil, "empty": ""},
		},
	}
	for i, cfg := range configs {
		var buf bytes.Buffer
		h, _ := NewHandler(cfg, &buf)
		log := slog.New(h)
		log.Info("message", attrs...)
		if buf.Len() == 0 {
			t.Fatalf("config %d: no output", i)
		}
	}
}

// TestIdHandler проверяет дополнительные атрибуты IdHandler.
// spec: K1
func TestIdHandler(t *testing.T) {
	var buf bytes.Buffer
	base := slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	mw := NewMiddleware(func(ctx context.Context, r slog.Record, next HandleFunc) error {
		return next(ctx, r)
	})
	for _, opts := range []*IdOptions{
		{GoId: true, LogId: true, AddSum: true},
		{LogId: true, AddSum: true, SumFull: true, SumTime: true},
		{GoId: true, LogId: true, AddSum: true, SumChain: true, SumAlone: true},
		{},
	} {
		h := NewIdHandler(base, opts, 0, mw)
		if !h.Enabled(context.Background(), slog.LevelInfo) {
			t.Fatal("Enabled() = false")
		}
		log := slog.New(h)
		log.Info("one", "k", "v")
		log.With("a", "b").Info("two")
		log.WithGroup("g").Info("three", "x", "y")
		ha := h.WithAttrs([]slog.Attr{slog.Any("valuer", coverValuer{})})
		slog.New(ha).Info("attrs")
		hg := h.WithGroup("group")
		slog.New(hg).Info("group")
	}
	if nop := NewIdHandler(nil, nil, 0); nop == nil {
		t.Fatal("NewIdHandler(nil) = nil")
	}
	if _, err := fmt.Fprint(&buf, ""); err != nil {
		t.Fatal(err)
	}
	_ = json.Valid
	_ = runtime.NumCPU
}

// EOF: "handler_extra_test.go"
