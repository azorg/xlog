// File: "version.go"

package xlog

import (
	_ "embed"
	"strings"
)

//go:embed VERSION.txt
var rawVersion string

// Version возвращает текущую версию библиотеки на этапе
// компиляции (например, "0.0.25")
func Version() string {
	return strings.TrimSpace(rawVersion)
}

// EOF: "version.go"
