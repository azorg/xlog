// File: "writer_new_test.go"
//go:build go1.27

package xlog

import (
	"bytes"
	"io"
	"path/filepath"
	"testing"
)

// TestNewWriterVariants проверяет все 12 реализаций Writer.
// spec: W1
func TestNewWriterVariants(t *testing.T) {
	dir := t.TempDir()
	var custom bytes.Buffer
	rot := &RotateConfig{Enable: true, MaxSize: 1}
	cases := []struct {
		name   string
		pipe   string
		file   string
		rotate *RotateConfig
		writer io.Writer
	}{
		{"null", "nil", "", nil, nil},
		{"pipe", "stdout", "", nil, nil},
		{"file", "nil", filepath.Join(dir, "a.log"), nil, nil},
		{"rotatable", "nil", filepath.Join(dir, "b.log"), rot, nil},
		{"custom", "nil", "", nil, &custom},
		{"pipe+file", "stdout", filepath.Join(dir, "c.log"), nil, nil},
		{"pipe+rot", "stdout", filepath.Join(dir, "d.log"), rot, nil},
		{"pipe+custom", "stdout", "", nil, &custom},
		{"file+custom", "nil", filepath.Join(dir, "e.log"), nil, &custom},
		{"rot+custom", "nil", filepath.Join(dir, "f.log"), rot, &custom},
		{"pipe+file+custom", "stdout", filepath.Join(dir, "g.log"), nil, &custom},
		{"pipe+rot+custom", "stdout", filepath.Join(dir, "h.log"), rot, &custom},
	}
	for _, c := range cases {
		w := NewWriter(c.pipe, c.file, "0644", c.rotate, c.writer)
		if w == nil {
			t.Fatalf("%s: NewWriter() = nil", c.name)
		}
		_ = w.IsRotatable()
		_ = w.Rotate()
		if n, err := w.Write([]byte("x")); err != nil || n == 0 {
			t.Fatalf("%s: Write() = %d, %v", c.name, n, err)
		}
		_ = w.Close()
	}
}

// TestNewWriterBadPaths проверяет откат при недоступных путях.
// spec: W5
func TestNewWriterBadPaths(t *testing.T) {
	// Каталог вместо файла: OpenFile завершится ошибкой.
	dir := t.TempDir()
	w := NewWriter("nil", dir, "bad-mode", nil, nil)
	if w == nil {
		t.Fatal("NewWriter(bad path) = nil")
	}
	if w.IsRotatable() {
		t.Fatal("bad path is rotatable")
	}
	_ = w.Close()
}

// EOF: "writer_new_test.go"
