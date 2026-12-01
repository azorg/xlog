// File: "logger.go"

package logx

import "log/slog"

// Logger - фронтенд над *slog.Logger с дополнительными уровнями
// логирования типа Flood, Trace, Notice, Crit и др.
//
// Данная надстройка реализует лишь "фронтенд" логгера, в качестве "бекэнд"
// используется хендлер заданного slog логгера.
//
// Обеспечивается минимальный оверхед: размер экземпляра = 8 байт (один
// указатель на amd64), методы *slog.Logger доступны напрямую
// через встраивание.
//
// Стандартные уровни (Debug, Info, Warn, Error) доступны напрямую
// через встраивание *slog.Logger. Дополнительные уровни (Flood, Trace,
// Notice, Crit, Alert, Emerg, Fatal, Panic) реализованы как методы Logger.
//
// Реализованы дополнительные "сахарные" методы, такие как:
//   - Floodf, Tracef, Debugf, Infof, Noticef, Warnf, Errorf
//   - Critf, Alertf, Emergf, Fatalf
//   - WithFields, WithAttrs, With, WithGroup
type Logger struct{ *slog.Logger }

// EOF: "logger.go"
