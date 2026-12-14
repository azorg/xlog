// File: "xlog_test.go"
//go:build go1.27

package xlog

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog" // go>=1.21
	"net"
	"testing"
	"time"
)

// Все уровни логирования
var lvls = []string{
	"all",
	"flood", "trace", "debug", "info", "notice", "warn", "error",
	"crit", "alert", "emerg", "fatal", "panic",
	"silent",
}

// Создать набор опций (*xlog.Flags)
var logFlags = NewFlags("log-")

// Тестирование рефлексии
// spec: A13
func TestReflect(t *testing.T) {
	cfg := Config{
		Level: "info",
	}
	//Setup(cfg)

	fmt.Println(Sprint(cfg))
	fmt.Println(Sprint(&cfg))

	sl := []string{"AAA", "BBB"}

	fmt.Println(Sprint(sl))
	fmt.Println(Sprint(&sl))

	Info("slice", "someSlice", sl)

	//Fatal("")
}

// Тестирование логгера по умолчанию
// spec: A6
func TestDefault(t *testing.T) {
	SetLevel(slog.Level(ParseLevelOr("trace", 0)))

	slog.Debug("slog.Debug() by default")
	slog.Info("slog.Info() by default")

	Debug("Debug() by default", "level", Level(GetLevel()))
	Info("Info() by default")

	Alert("Alert() by default")
	Emerg("Emerg() by default")

	Notice("some slice", "slice", []string{"a", "b", "c"})

	//Fatal("Fatal() by default")
}

// Самое простое применение
// spec: A1
func TestSimple(t *testing.T) {

	// Заполнить структуру конфигурации
	cfg := Config{
		Level: "info",
	}

	// Обогатить структуру конфигурации переменными окружения
	Env(&cfg)

	// Обогатить conf опциями командной строки
	logFlags.UpdateConfig(&cfg)

	// Настроить все глобальные логгеры однотипно
	Setup(cfg)

	// Обновить уровень логирования глобального логгера
	SetLevel(slog.LevelDebug)

	// Использовать глобальные логгеры log/slog
	slog.Debug("debug message", "value", 42)
	slog.Info("simple slog", "logLevel", Level(GetLevel()))
	slog.Error("error", "err", errors.New("some error"))
	log.Print("legacy logger")
}

// Вывести в цикле все метки логирования
// spec: L1
func TestLevels(t *testing.T) {
	fmt.Println("Color level labels:")
	for _, lvl := range lvls {
		level, _ := ParseLevel(lvl)
		fmt.Printf(
			" %3d: %s:%s (slog=%s)\n",
			int(level),
			Level(level).String(),
			TintLevel(level).String(),
			level.String())
	}
}

// Проверить вывод Logger'а по умолчанию,
// но с обработкой переменных окружения
// spec: C4
func TestFullDefaultEnv(t *testing.T) {

	// Структура конфигурации по умолчанию
	cfg := Config{Level: "all"}

	//conf.Prefix = "PREFIX"
	cfg.AddKey = "app"
	cfg.AddValue = struct {
		Name    string
		Version string
	}{
		Name:    "testApp",
		Version: "0.0.1",
	}

	// Обогатить структуру конфигурации переменными окружения
	Env(&cfg)

	// Обогатить conf опциями командной строки
	logFlags.UpdateConfig(&cfg)

	// Настроить все глобальные логгеры однотипно
	Setup(cfg)

	slog.Info("slog.Info() - default logger", "someInt", 42)
	level := Level(ParseLevelOr(cfg.Level, 0))
	WithGroup("conf").Notice("log level from Conf structure", "level", level)
	slog.Info("full logger configuration", "cfg", cfg)
	slog.Info("error message", "err1", errors.New("some error"))

	for _, lvl := range lvls {
		level, _ := ParseLevel(lvl)
		Log(context.Background(), slog.Level(level), "default logger", "level", Level(level))
	}

	log.Print("log.Print()")
}

// Проверка ещё...
// spec: H1
func TestYetAnother(t *testing.T) {

	// Структура конфигурации по умолчанию
	cfg := Config{Level: "trace"}

	// Обогатить структуру конфигурации переменными окружения
	Env(&cfg)

	// Обгадить conf опциями командной строки
	logFlags.UpdateConfig(&cfg)

	// Создать X-Logger (*xlog.Logger)
	logger := New(cfg)
	slogger := logger.Logger

	// Проверка встраивания +2026.04.28
	logger.Log(
		context.Background(), LevelTrace,
		"custom logger", "cnt", 12345678)

	logger.Notice(
		"Hello, Logger",
		"version", "1.0.0", "logLevel", Level(logger.GetLevel()))
	mylog := slogger.With("app", "helloworld")
	mylog.Info("application started")

	stuff := Fields{
		"user_id":   123,
		"ip":        "203.0.113.1",
		"timestamp": time.Now(),
	}

	mylog.Debug("user login", "stuff", stuff)
}

// Проверка ротации
// spec: W4
func TestRotate(t *testing.T) {
	fmt.Println(">>> Test Rotate")

	cfg := Config{} // create default config
	cfg.Pipe = "stdout"
	cfg.Level = "flood" // set logger level
	cfg.Format = "tint" // select tinted logger
	cfg.Src = true      // add source file:line to log
	cfg.SrcPkg = false  // add package name
	cfg.SrcFunc = true  // add function mame to log
	cfg.SrcExt = true   // don't remove ".go" extension
	cfg.ColorOff = true // color OFF

	//cfg.Time = true
	cfg.TimeFormat = "dateTimeMilli" // add custom timestamp

	cfg.File = "logs/test.log" // log file
	//cfg.FileMode = "0600"

	cfg.Rotate.Enable = true
	cfg.Rotate.MaxBackups = 3

	// Обогатить структуру конфигурации переменными окружения
	Env(&cfg, "LOG_")

	// Обогатить conf опциями командной строки
	logFlags.UpdateConfig(&cfg)

	log := New(cfg) // create xlog with TintHandler
	//x.SetDefault() // set default xlog

	log.Info("hello 1")
	err := log.Rotate()
	if err != nil {
		log.Error("can't rotate", "err", err)
	}
	log.Info("hello 2")
	time.Sleep(time.Second)
	log.Close()
}

// Общая структура для всех записей в журнале (абстрактно)
type LogSystem struct {
	Os        string `json:"os"`
	OsVersion string `json:"osVersion"`
	Hostname  string `json:"hostanme"`
	Arch      string `json:"arch"`
}

var logSystem = LogSystem{
	Os:        "windows",
	OsVersion: "3.11",
	Hostname:  "main.kremlin.ru",
	Arch:      "e2k",
}

// Некоторый JSON
type SomeJSON struct {
	Num      int     `json:"num"`
	NickName string  `json:"nickName"`
	Value    float64 `json:"value"`
}

// Событие журнала
type LogEvent struct {
	Type   string    `json:"type"`
	Action string    `json:"action"`
	Status string    `json:"status"`
	System LogSystem `json:"system"`
	Other  *SomeJSON `json:"other"`
}

// Контекст записи в журнале
type LogContext struct {
	TraceId       string `json:"traceId"`
	CorrelationId string `json:"correlationID"`
}

// Пример журнала по черновику А.Мате
// spec: H1
func TestMate(t *testing.T) {

	// Структура конфигурации по умолчанию
	cfg := Config{Level: "trace"}

	// Обогатить структуру конфигурации переменными окружения
	Env(&cfg)

	// Обогатить conf опциями командной строки
	logFlags.UpdateConfig(&cfg)

	// Создать Logger (*xlog.Logger)
	log := New(cfg)
	log = log.With("system", logSystem)

	someJSON := SomeJSON{
		Num:      2022,
		NickName: "V.V.Putin",
		Value:    3.1415926,
	}

	evt := LogEvent{
		Type:   "LOGIN_FAILED",
		Action: "user_login",
		Status: "failure",
		System: logSystem,
		Other:  &someJSON,
	}

	ctx := LogContext{
		TraceId:       "12345678",
		CorrelationId: "87654321",
	}

	log.Notice(
		"login user",
		"event", evt,
		"context", ctx)

	log.Emerg(
		"emergency", "level", slog.Level(100),
		"someJSON", &someJSON, "cfg", &cfg)

	m := map[string]int{
		"a": 1,
		"b": 2,
	}

	s := []string{"qqq", "www"}

	log.Alert("alert", "map", m, "slice", s)

	a := [...]int{1, 2, 3, 4, 5}

	log.Notice("notice", "array", a, "dt", time.Second)

	//q := int64(0x0102030405)
	//fmt.Printf("q=0x%02X\n", byte(q>>16))
}

// Проверка групп
// spec: A11
func TestGroup(t *testing.T) {

	// Структура конфигурации по умолчанию
	cfg := Config{Level: "trace"}

	// Обогатить структуру конфигурации переменными окружения
	Env(&cfg)

	// Обогатить conf опциями командной строки
	logFlags.UpdateConfig(&cfg)

	// Создать Logger (*xlog.Logger)
	log := New(cfg)

	log.Info("root", "pi", 3.14)

	log1 := log.WithGroup("group")

	log2 := log1.With("app", "superApp")

	log2.Info("sub info", slog.Group("request", "val", 333))
}

// Проверка middleware
// spec: R3
func TestMiddleware(t *testing.T) {
	srcFields := Fields{
		"app":    "test",
		"ver":    "1.2.3",
		"testID": 12345,
	}

	// Создать логгер для ошибок с выводом "os.Stderr"
	cfg := Config{
		Pipe: "stderr", Level: "debug", Format: "tint", ColorOff: false,
		Src: false, SrcPkg: false, SrcFunc: true, SrcFields: &srcFields,
		GoId: true, IdOn: false, SumOn: true, SumAlone: true,
		AddKey: "errorLog", AddValue: true}

	//Env(&cfg)                   // обогатить структуру конфигурации переменными окружения
	//logFlags.UpdateConfig(&cfg) // обогатить conf опциями командной строки
	logErr := New(cfg).With("logErr", true)
	logErr.Info("logErr.Info", "anyValue", 3.1415926)

	// Создать "основной" логгер с middleware
	cfg = Config{
		Pipe: "", Level: "trace", Format: "slog",
		Src: false, SrcPkg: true, SrcFunc: true, SrcFields: &srcFields,
		GoId: false, IdOn: false, SumOn: true, SumAlone: true,
		AddKey: "addKey", AddValue: "addValue"}

	Env(&cfg)                   // обогатить структуру конфигурации переменными окружения
	logFlags.UpdateConfig(&cfg) // обогатить conf опциями командной строки
	log := New(cfg, NewMiddlewareForError(logErr))
	log = log.WithMiddleware(NewMiddlewareNoPasswd("passwd", "token"))
	log = log.With("pin", 1234)

	srcFields["srcField"] = "extra source"

	log.Info("hello middleware", "passwd", "superSecret")
	log.Error("hello middleware with error", "err", errors.New("fake error"), "passwd", "SECRET-1234")
}

// Проверка Fields
// spec: A11
func TestFields(t *testing.T) {

	// Настроить логгер(ы)
	cfg := Config{Level: "debug"}
	Env(&cfg)                   // обогатить структуру конфигурации переменными окружения
	logFlags.UpdateConfig(&cfg) // обогатить conf опциями командной строки
	Setup(cfg)

	Slog().LogAttrs(
		context.Background(),
		slog.LevelInfo, "hello fields (Attrs)",
		Fields{
			"app": "test",
			"now": time.Now(),
			"num": 65536,
		}.Attrs()...)

	Error(
		"error with fields (Args)",
		"err", errors.New("error"),
		slog.Group(
			"header",
			Fields{
				"type": "magic",
				"size": 16384,
			}.Args()...))

	log := WithAttrs(
		Fields{
			"application": "testApplication",
			"version":     "1.2.3",
		}.Attrs())

	log.Notice("notice with fields (Args)", "someFlag", true)

	log.Debug(
		"debug with fields",
		Fields{
			"now":        time.Now(),
			"superValue": 123,
			"str":        "some string",
			"pi":         3.1415926,
		}.Args()...)

	logXY := WithFields(
		Fields{
			"x": 1,
			"y": 2,
		})

	logXY.Debug("vector", "z", 3)
}

// Проверка WithFields
// spec: A11
func TestWithFields(t *testing.T) {

	// Настроить логгер(ы)
	cfg := Config{
		Level: "debug",
		Src:   true, SrcFields: &Fields{"src": true},
	}
	Env(&cfg)                   // обогатить структуру конфигурации переменными окружения
	logFlags.UpdateConfig(&cfg) // обогатить conf опциями командной строки
	Setup(cfg)

	fields := Fields{"eee": 321}
	fields["app"] = "app"
	fields["cnt"] = 123.456
	log := With("fff", fields)
	fields["eee"] = "-+-"
	log.Info("with fields")

	//if true {
	//	return
	//}

	log = log.With("withSingle", "one")
	log = log.WithGroup("grp")
	log = log.With("withGroup", "grp")
	log.Info("text WithFields()", "pi-pi", 3.1415926)
}

// Проверка Fields #2
// spec: A11
func TestFields2(t *testing.T) {

	// Настроить логгер
	srcFields := Fields{"src": false}

	cfg := Config{
		Level: "debug",
		Src:   true, SrcFields: &srcFields,
	}

	Env(&cfg)                   // обогатить структуру конфигурации переменными окружения
	logFlags.UpdateConfig(&cfg) // обогатить conf опциями командной строки

	log := New(cfg)

	log.Info("hello #1 (src must false)")

	srcFields["src"] = true

	log.Info("hello #2 (src must true)")

	v := Fields{"x": 1, "y": 2}

	log = log.WithFields(Fields{"a": 1980})
	log = log.WithGroup("v")
	log = log.WithFields(v)

	//log.Info("grp value", "grp", v)
	log.Info("hello #3", "z", 3)

}

// Проверка "Multi Handler"
// spec: H1
func TestMultiHandler(t *testing.T) {

	// Настройки журнала для вывода в JSON файл с ротацией
	cfg := Config{
		Level:    "debug",
		File:     "logs/file.log",
		FileMode: "0600",
		Format:   "json", // JSON handler
		GoId:     true,
		IdOn:     true,
		SumOn:    true,
		SumFull:  true,
		SumAlone: true,
		TimeUTC:  true, // UTC
		Src:      true,
		SrcPkg:   true,
		SrcFunc:  true,
		SrcFields: &Fields{
			"id":   "itcagent", // идентификатор сервиса
			"host": "arm1.dev.corp.com",
		},
		Rotate: RotateConfig{
			Enable:     true,
			MaxSize:    5,    // MB
			MaxAge:     7,    // days
			MaxBackups: 100,  // number
			TimeUTC:    true, // UTC
			Compress:   true,
		},
	}

	// Создать логгер (хендлер) для вывода в файл
	log := New(cfg)

	// Настройки "человеческого" журнала для вывода на stdout
	cfg = Config{
		Level:      "trace",
		Pipe:       "stdout",
		Format:     "tint", // tinted handler
		GoId:       false,
		IdOn:       false,
		SumOn:      false,
		TimeUTC:    false,   // Local time
		TimeFormat: "space", // 2006-01-02_15.04.05.999999999
		Src:        true,
		SrcPkg:     false,
		SrcFunc:    false,
		ColorOff:   false,
	}

	// Создать "Multi Handler" логгер (stdout/text + file/JSON)
	log = New(cfg, NewMiddlewareMulti(log))

	log.Debug("Hello, Multi Handler!", "cnt", 1) // попадет в JSON файл и на stdout
	log.Trace("Hello, Multi Handler!", "cnt", 2) // попадет только на stdout
	log.Flood("Hello, Multi Handler!", "cnt", 3) // будет пропущено
}

// Проверка "Rate Limiter'а"
// spec: R4
func TestRateLimit(t *testing.T) {

	// Настройки журнала
	cfg := Config{
		Level:    "debug",
		Pipe:     "stderr",
		Format:   "tint",
		ColorOff: false,
		GoId:     false,
		IdOn:     false,
		SumOn:    false,
		SumFull:  false,
		SumAlone: false,
		TimeUTC:  false, // Local time
		Src:      true,
		SrcPkg:   false,
		SrcFunc:  false,
		SrcFields: &Fields{
			"id": "rl-tst", // идентификатор сервиса
		},
		RateLimit: RateLimitConfig{
			Disable:       false,
			MaxNum:        10,
			IntervalMs:    1000,
			FlushPeriodMs: 2000,
		},
		Rotate: RotateConfig{
			Enable:     false,
			MaxSize:    5,    // MB
			MaxAge:     7,    // days
			MaxBackups: 100,  // number
			TimeUTC:    true, // UTC
			Compress:   true,
		},
	}

	// Создать логгер (хендлер) для вывода в файл
	log := New(cfg)

	log.Notice("test rate limiter start")

	for i := 0; i < 11; i++ {
		log.Info("repeated message", "i", i, fmt.Sprintf("cnt%d", i), i)
		time.Sleep(1 * time.Millisecond)
	}

	time.Sleep(5000 * time.Millisecond)

	//i := 99
	//log.Info("repeated message", "i", i, fmt.Sprintf("cnt%d", i), i)

	log.Notice("test rate limiter finish")
}

// spec: A13
func TestToString(t *testing.T) {
	fmt.Println("\n>>> Test convert net.TCPAddr to string")
	cfg := Config{
		Level:    "debug",
		Pipe:     "stderr",
		Format:   "tint",
		ColorOff: false,
		GoId:     false,
		IdOn:     false,
		SumOn:    false,
		SumFull:  false,
		SumAlone: false,
		TimeUTC:  false, // Local time
		Src:      true,
		SrcPkg:   false,
		SrcFunc:  false,
	}

	Env(&cfg)
	log := New(cfg)

	addr := &net.TCPAddr{
		IP:   net.ParseIP("203.0.113.2"),
		Port: 8443,
		Zone: "eth1",
	}

	log.Info("parse TCPAddr", "addr", addr)
}

// EOF: "xlog_test.go"
