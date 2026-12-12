// File: "misc_cover_test.go"
//go:build go1.27

package xlog

import (
	"bytes"
	"errors"
	"testing"
)

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// TestStringToNumbers проверяет разбор строк.
// spec: A12
func TestStringToNumbers(t *testing.T) {
	for _, s := range []string{"true", "on", "YES", "1", "42", " 2 "} {
		if !StringToBool(s) {
			t.Fatalf("StringToBool(%q) = false", s)
		}
	}
	for _, s := range []string{"false", "off", "no", "", "bad", "0"} {
		if StringToBool(s) {
			t.Fatalf("StringToBool(%q) = true", s)
		}
	}
	if got := StringToInt("42"); got != 42 {
		t.Fatalf("StringToInt(42) = %d", got)
	}
	if got := StringToInt("bad"); got != 0 {
		t.Fatalf("StringToInt(bad) = %d", got)
	}
}

// TestHelpers проверяет обёртки slog.Attr.
// spec: A12
func TestHelpers(t *testing.T) {
	if Err(nil).Key != "" {
		t.Fatal("Err(nil) is not empty")
	}
	if Err(errors.New("x")).Key != ErrKey {
		t.Fatal("Err(err) has wrong key")
	}
	if String("", "v").Key != "" || String("k", "").Key != "" {
		t.Fatal("String(empty) is not empty")
	}
	if String("k", "v").Value.String() != "v" {
		t.Fatal("String() has wrong value")
	}
	if Version() == "" {
		t.Fatal("Version() is empty")
	}
	if Slog() == nil {
		t.Fatal("Slog() = nil")
	}
}

// TestMultiWriter проверяет запись в несколько writer'ов.
// spec: W2
func TestMultiWriter(t *testing.T) {
	var a, b bytes.Buffer
	mw := NewMultiWriter()
	mw.Add(&a)
	mw.Add(&b)
	if n, err := mw.Write([]byte("x")); err != nil || n != 1 {
		t.Fatalf("Write() = %d, %v", n, err)
	}
	if a.String() != "x" || b.String() != "x" {
		t.Fatalf("writers = %q/%q", a.String(), b.String())
	}
	bad := NewMultiWriter()
	bad.Add(errWriter{})
	if _, err := bad.Write([]byte("x")); err == nil {
		t.Fatal("Write(errWriter) succeeded")
	}
}

// TestBuffer проверяет буфер логирования.
// spec: W3
func TestBuffer(t *testing.T) {
	b := newBuffer()
	if b.Write([]byte("ab")) != 2 {
		t.Fatal("Write() != 2")
	}
	if b.WriteString("cd") != 2 {
		t.Fatal("WriteString() != 2")
	}
	if b.WriteStringIf(false, "x") != 0 || b.WriteStringIf(true, "e") != 1 {
		t.Fatal("WriteStringIf() is wrong")
	}
	if b.String() != "abcde" {
		t.Fatalf("String() = %q", b.String())
	}
	if err := b.WriteByte('f'); err != nil {
		t.Fatalf("WriteByte() error: %v", err)
	}
	b.Free()
}

// EOF: "misc_cover_test.go"
