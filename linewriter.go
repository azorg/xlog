// File: "linewriter.go"

package xlog

import (
	"bytes"
	"io"
)

// lineWriter реализует обертку над io.Writer для
// замены переводов строки "\n" на "\r\n"
type lineWriter struct {
	io.Writer
}

// NewLineWriter образует обертку над io.Writer для
// замены переводов строки "\n" на "\r\n"
func NewLineWriter(w io.Writer) io.Writer {
	return &lineWriter{w}
}

func (w *lineWriter) Write(p []byte) (n int, err error) {

	// Заменяем все "\n" на "\r\n" максимально просто
	_, err = w.Writer.Write(bytes.ReplaceAll(p, []byte{'\n'}, []byte{'\r', '\n'}))
	if err != nil {
		return 0, err
	}
	return len(p), nil // важно вернуть размер данных ДО подстановок
}

// EOF: "linewriter.go"
