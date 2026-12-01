// File: "errors.go"

package xlog

import (
	"errors"
	"io"
	"os"
)

// Ошибка: "ротация файла журнала не предусмотрена конфигурацией"
var ErrNotRotatable = errors.New("logger is not rotatable")

// Ошибка: не передан хендлер (nil)
var ErrNilHandler = errors.New("handler is nil")

// DiagWriter - приёмник диагностических сообщений самой библиотеки
// (ошибки прав файла, каталога, открытия файла журнала).
// По умолчанию os.Stderr. Хозяин может перенаправить вывод в свой журнал
// или отключить его (io.Discard): библиотека не должна печатать в консоль
// неявно, но обязана сообщать о деградации конфигурации.
var DiagWriter io.Writer = os.Stderr

// EOF: "errors.go"
