// File: "fatalfunc.go"

package xlog

import "os"

// FatalFunc - глобальная функция, используемая при вызовах FatalXXX.
// Значение по умолчанию - os.Exit, но можно переопределить.
var FatalFunc func(int) = os.Exit

// EOF: "fatalfunc.go"
