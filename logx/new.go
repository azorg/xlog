// File: "new.go"

package logx

import "log/slog"

// New создаёт обёртку над существующим *slog.Logger.
// Если в качестве log передан nil, то создается Nop логгер.
func New(log *slog.Logger) *Logger {
	if log == nil {
		return NewNop()
	}
	return &Logger{log}
}

// EOF: "new.go"
