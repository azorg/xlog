// File: "multiwriter.go"

package xlog

import "io"

// MultiWriter - это обёртка для io.Writer для направления журналов по
// нескольким направлениям. Может использоваться, если необходимо
// отправлять журналы по нескольким направлениям одновременно
// (например syslog + NATS).
type MultiWriter []io.Writer

// Убедиться в том, что MultiWriter соответствует интерфейсу io.Writer
var _ io.Writer = NewMultiWriter()

// NewMultiWriter создает "пустой" MultiWriter.
// Далее в MultiWriter могут быть добавлены io.Writer'а с помощью
// метода Add.
func NewMultiWriter() MultiWriter { return MultiWriter([]io.Writer{}) }

// Add добавляет заданный io.Writer в MultiWriter
func (mw *MultiWriter) Add(w io.Writer) { *mw = append(*mw, w) }

// Write реализует интерфейс io.Writer для MultiWriter'а.
// Производится последовательная запись данных data во все
// io.Writer'ы MultiWriter'а. Ошибки не возвращаются.
func (mw MultiWriter) Write(data []byte) (n int, err error) {
	n = len(data)
	for _, w := range mw {
		wn, werr := w.Write(data)
		if werr != nil && err == nil {
			n, err = wn, werr // возвращаем n и err для первой ошибки
		}
	}
	return // n, err
}

// EOF: "multiwriter.go"
