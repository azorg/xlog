// File: "fields_middleware_test.go"
//go:build go1.27

package xlog

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"
)

// TestFields проверяет Args/Attrs/Value и Value().
// spec: R1
func TestFieldsMore(t *testing.T) {
	fields := Fields{"b": 2, "a": "x", "nil": nil, "": 1}
	args := fields.Args()
	if len(args) != 4 || args[0] != "a" || args[1] != "x" {
		t.Fatalf("Args() = %v", args)
	}
	attrs := fields.Attrs()
	if len(attrs) != 2 || attrs[0].Key != "a" {
		t.Fatalf("Attrs() = %v", attrs)
	}
	if group := fields.Value(); group.Kind() != slog.KindGroup {
		t.Fatalf("Value().Kind() = %v", group.Kind())
	}
	if (Fields{"nil": nil, "": 1}).Args() != nil {
		t.Fatal("Args() of empty fields is not nil")
	}
	if (Fields{"nil": nil}).Attrs() != nil {
		t.Fatal("Attrs() of empty fields is not nil")
	}
	if (Fields{}).Value().Kind() != slog.KindGroup {
		t.Fatal("Value(empty).Kind() != group")
	}
	if (Fields{"a": 1}).Fields()["a"] != 1 {
		t.Fatal("FieldsProvider.Fields() is wrong")
	}

	values := []any{"s", 1, int64(2), uint64(3), 1.5, true,
		time.Now(), time.Second, []byte("b"), net.ParseIP("127.0.0.1"),
		errors.New("err"), struct{ A int }{1}}
	for _, v := range values {
		_ = Value(v)
	}
}

// TestWithFields проверяет обогащение логгера полями.
// spec: R1
func TestWithFieldsMore(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter(Config{Format: "text"}, &buf)
	if got := slogWithFields(log.Logger); got == nil {
		t.Fatal("slogWithFields() = nil")
	}
	if got := log.WithFields(); got == nil {
		t.Fatal("WithFields() = nil")
	}
	if got := log.WithFields(Fields{"a": 1}, Fields{"b": 2}); got == nil {
		t.Fatal("WithFields(fields) = nil")
	}
	log.WithFields(Fields{"a": 1}).Info("msg")
	if !strings.Contains(buf.String(), "a=1") {
		t.Fatalf("output = %q", buf.String())
	}
}

// TestMiddlewareExamples проверяет примеры middleware.
// spec: R3
func TestMiddlewareExamples(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter(Config{Format: "text"}, &buf)
	var multi bytes.Buffer
	multiLog := NewWithWriter(Config{Format: "text"}, &multi)
	mws := []Middleware{
		NewMiddlewareMulti(multiLog),
		NewMiddlewareWithFields(Fields{"field": "v"}),
		NewMiddlewareNoPasswd("secret", "pin"),
	}
	h := log.WithMiddleware(mws...)
	h.Info("msg", "secret", "top", "pin", 123, "k", "v")
	if !strings.Contains(buf.String(), "********") || !strings.Contains(buf.String(), "field=v") {
		t.Fatalf("output = %q", buf.String())
	}
	if multi.Len() == 0 {
		t.Fatal("multi logger is empty")
	}
	if mw := NewMiddlewareWithFields(nil); mw == nil {
		t.Fatal("NewMiddlewareWithFields(nil) = nil")
	}
	var errBuf bytes.Buffer
	errLog := NewWithWriter(Config{Format: "text"}, &errBuf)
	mwErr := NewMiddlewareForError(errLog)
	r := slog.NewRecord(time.Now(), slog.LevelError, "fail", 0)
	r.Add("err", errors.New("boom"))
	handle := mwErr(func(context.Context, slog.Record) error { return nil })
	if err := handle(context.Background(), r); err != nil {
		t.Fatalf("ForError() error: %v", err)
	}
	if errBuf.Len() == 0 {
		t.Fatal("error logger is empty")
	}
	func() {
		defer func() { _ = recover() }()
		NewMiddlewareForError(nil)
		t.Fatal("NewMiddlewareForError(nil) did not panic")
	}()

	mh := NewMiddlewareHandler(slog.NewTextHandler(&bytes.Buffer{}, nil), mws...)
	if mh.WithAttrs(nil) != mh {
		t.Fatal("WithAttrs(nil) != handler")
	}
	if mh.WithGroup("") != mh {
		t.Fatal("WithGroup(empty) != handler")
	}
	if err := mh.Handle(context.Background(), slog.Record{Message: "x"}); err != nil {
		t.Fatalf("Handle() error: %v", err)
	}
}

// EOF: "fields_middleware_test.go"
