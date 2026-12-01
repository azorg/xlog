// File: "setup.go"

package xlog

import (
	"io"
	"log"
	"log/slog"
)

// SetupLogWithWriter производит настройку стандартного *log.Logger
// на основе унифицированной структуры конфигурации Config с
// направлением вывода в заданный io.Writer вместо заданного файла
func SetupLogWithWriter(logger *log.Logger, cfg Config, writer io.Writer) {
	flag := 0
	if !cfg.TimeOff {
		flag |= log.LstdFlags
		if cfg.TimeMicro {
			flag |= log.Lmicroseconds
		}
	}
	if cfg.Src {
		if cfg.SrcPkg {
			flag |= log.Llongfile
		} else {
			flag |= log.Lshortfile
		}
	}
	if cfg.Prefix != "" {
		flag |= log.Lmsgprefix
		logger.SetPrefix(cfg.Prefix + " ")
	}

	logger.SetOutput(writer)
	logger.SetFlags(flag)
}

// SetupLog производит настройку стандартного *log.Logger на основе
// унифицированной структуры конфигурации Config с направлением вывода
// в файл с ротацией (если предусмотрено конфигурацией).
// Функция вызывает последовательно NewWriter() и SetupLogWithWriter().
func SetupLog(logger *log.Logger, cfg Config) {
	writer := NewWriter(cfg.Pipe, cfg.File, cfg.FileMode, &cfg.Rotate, nil)
	SetupLogWithWriter(logger, cfg, writer)
}

// Setup - мега функция, которая настраивает все глобальные логгеры
// в соответствии с заданной структурой конфигурации Config.
// Функция не потокобезопасная!
func Setup(cfg Config) {

	// Настроить стандартный (legacy) логгер
	SetupLog(defaultLog, cfg)

	// Настроить структурированный slog логгер
	logger := New(cfg)

	// Сохранить структурированный логгер как текущий (глобальный)
	SetDefault(logger)

	// Настроить глобальный логгер slog.
	// При этом legacy лог автоматически перенаправляется в данный slog.Logger.
	slog.SetDefault(logger.Logger)

	if logFmt := logFormat(cfg.Format); logFmt == logFmtDefault {

		// Грязный хук для исключения "зацикливания" логгеров
		// в связи с особенностью реализации slog.SetDefault()
		SetupLog(defaultLog, cfg)
	}

	// В экспериментальном slog есть ошибка:
	// При добавлении хендлера для управления уровнем
	// логирования некорректно выводятся имена файлов (и строк).
	// Что интересно, в Go v1.21 в log/slog всё исправлено.
	// Используя Go до версии 1.21 (например 1.20) при включении
	// управления уровнем логирования при работе slog через slog.defaultHandler
	// в угоду возможности управления уровнями отключаем вывод файлов и строк.
	if oldSlogFix { // "runtime.Version() < go1.21.0"
		if currentLog.GetLevel() != DefaultLevel {
			flag := defaultLog.Flags()
			flag = flag &^ (log.Lshortfile | log.Llongfile) // sorry...
			defaultLog.SetFlags(flag)
		}
	}
}

// EOF: "setup.go"
