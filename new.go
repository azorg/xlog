// File: "new.go"
//go:build go1.27

package xlog

import (
	"io"
	"log"
	"log/slog" // go>=1.21
	"os"
)

// NewLog создает стандартный (legacy) логгер и настраивает его с учётом
// унифицированной структуры конфигурации Config для X-logger
func NewLog(cfg Config) *log.Logger {
	logger := log.New(os.Stdout, "", 0)
	SetupLog(logger, cfg)
	return logger
}

// New - создаёт новый X-logger на основе заданной структуры
// конфигурации Config с возможностью вывода журнала в заданный канал
// (stdout/stderr) и/или с записью журнала в заданный файл с возможностью
// ротации (при необходимости), с формированием журнала в заданном формате
// (JSON/Text).
// Функция является простой надстройкой над NewWriter() и NewEx().
//
//	cfg - обобщенная конфигурация логгера
//	mws - обёртки (middleware) для метода Handle() интерфейса slog.Handler
func New(cfg Config, mws ...Middleware) *Logger {
	w := NewWriter(cfg.Pipe, cfg.File, cfg.FileMode, &cfg.Rotate, nil)
	return NewEx(cfg, w, mws...)
}

// NewWithWriter - создаёт новый X-logger на основе заданной структуры
// конфигурации Config с возможностью вывода журнала в заданный канал
// (stdout/stderr) и/или с записью журнала в заданный файл с возможностью
// ротации (при необходимости), с формированием журнала в заданном формате
// (JSON/Text), а если указан writer, то с отправкой журналов
// в заданный io.Writer.
// Функция является простой надстройкой над NewWriter() и NewEx().
//
//	cfg - обобщенная конфигурация логгера
//	writer - заданный писатель логов
//	mws - обёртки (middleware) для метода Handle() интерфейса slog.Handler
func NewWithWriter(cfg Config, writer io.Writer, mws ...Middleware) *Logger {
	w := NewWriter(cfg.Pipe, cfg.File, cfg.FileMode, &cfg.Rotate, writer)
	return NewEx(cfg, w, mws...)
}

// NewEx - создаёт новый X-logger на основе заданной структуры
// конфигурации Config с выдачей журнала через заданный Writer.
// Поля Pipe и File структуры cfg при этом игнорируются,
// направления вывода журнала определяются только заданным writer.
// Может быть задана произвольная цепочка Middleware.
//
//	cfg - обобщенная конфигурация логгера
//	writer - заданный писатель логов (в т.ч. возможно с ротацией)
//	mws - обёртки (middleware) для метода Handle() интерфейса slog.Handler
func NewEx(cfg Config, writer Writer, mws ...Middleware) *Logger {
	var handler slog.Handler
	var level *slog.LevelVar

	fmt := logFormat(cfg.Format)
	if fmt == logFmtDefault {

		// Для стандартного хендлера вывод возможен только на stdout
		writer = pipeWriter{os.Stdout}
	}

	// Создать slog.Handler и вернуть *slog.LevelVar
	handler, level = NewHandler(cfg, writer, mws...)

	return &Logger{
		Logger: slog.New(handler),
		Level:  level,
		Writer: writer,
	}
}

// FromSlog создает X-logger из *slog.Logger.
// У результирующего "суррогатного" логгера нет возможности изменять
// уровень логирования, но можно использовать его "сахарные"
// методы типа Trace() или Noticef().
func FromSlog(logger *slog.Logger) *Logger {
	if logger == nil {
		return Default()
	}
	var level slog.LevelVar
	return &Logger{
		Logger: logger,
		Level:  &level,
		Writer: nullWriter{},
	}
}

// EOF: "new.go"
