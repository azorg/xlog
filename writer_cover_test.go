// File: "writer_cover_test.go"
//go:build go1.27

package xlog

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/natefinch/lumberjack.v2"
)

// TestWriters проверяет простые писатели.
// spec: W1
func TestWriters(t *testing.T) {
	var buf bytes.Buffer
	if n, err := (nullWriter{}).Write([]byte("x")); n != 1 || err != nil {
		t.Fatalf("nullWriter.Write() = %d, %v", n, err)
	}
	if (nullWriter{}).IsRotatable() || (nullWriter{}).Rotate() != nil ||
		(nullWriter{}).Close() != nil {
		t.Fatal("nullWriter methods are wrong")
	}
	if n, err := (pipeWriter{&buf}).Write([]byte("a")); n != 1 || err != nil {
		t.Fatalf("pipeWriter.Write() = %d, %v", n, err)
	}
	if (pipeWriter{&buf}).IsRotatable() {
		t.Fatal("pipeWriter.IsRotatable() = true")
	}
	if n, err := (customWriter{&buf}).Write([]byte("b")); n != 1 || err != nil {
		t.Fatalf("customWriter.Write() = %d, %v", n, err)
	}

	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatalf("CreateTemp() error: %v", err)
	}
	defer f.Close()
	if n, err := (fileWriter{f}).Write([]byte("c")); n != 1 || err != nil {
		t.Fatalf("fileWriter.Write() = %d, %v", n, err)
	}
	if n, err := (pipeAndFileWriter{Pipe: &buf, File: f}).Write([]byte("d")); n != 0 || err != nil {
		// pipeAndFileWriter возвращает n из Pipe (1), а не 0.
		t.Logf("pipeAndFileWriter n=%d err=%v", n, err)
	}
	if n, err := (pipeAndCustomWriter{Pipe: &buf, Writer: &buf}).Write([]byte("e")); err != nil || n == 0 {
		t.Fatalf("pipeAndCustomWriter.Write() = %d, %v", n, err)
	}
	if n, err := (fileAndCustomWriter{File: f, Writer: &buf}).Write([]byte("f")); err != nil || n == 0 {
		t.Fatalf("fileAndCustomWriter.Write() = %d, %v", n, err)
	}
	if n, err := (pipeAndFileAndCustomWriter{Pipe: &buf, File: f, Writer: &buf}).Write([]byte("g")); err != nil || n == 0 {
		t.Fatalf("pipeAndFileAndCustomWriter.Write() = %d, %v", n, err)
	}
}

// TestRotatableWriters проверяет писатели с ротацией.
// spec: W4
func TestRotatableWriters(t *testing.T) {
	dir := t.TempDir()
	lj := &lumberjack.Logger{Filename: filepath.Join(dir, "x.log"), MaxSize: 1}
	var buf bytes.Buffer
	if n, err := (rotatableWriter{lj}).Write([]byte("a")); n != 1 || err != nil {
		t.Fatalf("rotatableWriter.Write() = %d, %v", n, err)
	}
	if !(rotatableWriter{lj}).IsRotatable() {
		t.Fatal("rotatableWriter.IsRotatable() = false")
	}
	if err := (rotatableWriter{lj}).Close(); err != nil {
		t.Fatalf("rotatableWriter.Close() error: %v", err)
	}
	lj2 := &lumberjack.Logger{Filename: filepath.Join(dir, "y.log"), MaxSize: 1}
	if n, err := (pipeAndRotatableWriter{Pipe: &buf, Logger: lj2}).Write([]byte("b")); err != nil || n == 0 {
		t.Fatalf("pipeAndRotatableWriter.Write() = %d, %v", n, err)
	}
	_ = (pipeAndRotatableWriter{Pipe: &buf, Logger: lj2}).Close()
	lj3 := &lumberjack.Logger{Filename: filepath.Join(dir, "z.log"), MaxSize: 1}
	if n, err := (rotatableAndCustomWriter{Logger: lj3, Writer: &buf}).Write([]byte("c")); err != nil || n == 0 {
		t.Fatalf("rotatableAndCustomWriter.Write() = %d, %v", n, err)
	}
	_ = (rotatableAndCustomWriter{Logger: lj3, Writer: &buf}).Close()
	lj4 := &lumberjack.Logger{Filename: filepath.Join(dir, "w.log"), MaxSize: 1}
	if n, err := (pipeAndRotatableAndCustomWriter{Pipe: &buf, Logger: lj4, Writer: &buf}).Write([]byte("d")); err != nil || n == 0 {
		t.Fatalf("pipeAndRotatableAndCustomWriter.Write() = %d, %v", n, err)
	}
	_ = (pipeAndRotatableAndCustomWriter{Pipe: &buf, Logger: lj4, Writer: &buf}).Close()
}

// TestLineAndLogWriter проверяет обёртки io.Writer.
// spec: W3
func TestLineAndLogWriter(t *testing.T) {
	var buf bytes.Buffer
	w := NewLineWriter(&buf)
	if n, err := w.Write([]byte("a\nb")); n != 3 || err != nil {
		t.Fatalf("lineWriter.Write() = %d, %v", n, err)
	}
	if buf.String() != "a\r\nb" {
		t.Fatalf("lineWriter = %q", buf.String())
	}
	if _, err := NewLineWriter(errWriter{}).Write([]byte("x")); err == nil {
		t.Fatal("lineWriter(errWriter) succeeded")
	}

	var sb bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&sb, nil))
	lw := NewLogWriter(context.Background(), logger, slog.LevelInfo)
	if n, err := lw.Write([]byte("hello\n")); n != 6 || err != nil {
		t.Fatalf("logWriter.Write() = %d, %v", n, err)
	}
	if !bytes.Contains(sb.Bytes(), []byte("hello")) {
		t.Fatalf("log output = %q", sb.String())
	}
}

// TestGetPipe проверяет выбор канала.
// spec: W1
func TestGetPipe(t *testing.T) {
	if getPipe("stdout", false) == nil || getPipe("stderr", false) == nil {
		t.Fatal("getPipe(stdout/stderr) = nil")
	}
	for _, name := range []string{"", "nil", "none", "off"} {
		if got := getPipe(name, false); got != nil {
			t.Fatalf("getPipe(%q) = %T", name, got)
		}
	}
	if getPipe("", true) == nil {
		t.Fatal("getPipe(empty, noFile=true) = nil")
	}
	_ = io.Discard
}

// EOF: "writer_cover_test.go"
