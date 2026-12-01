// File "doc.go"
//go:build go1.27

// Генерация "api_generated.go"
//go:generate go run generate.go

// Package logx предоставляет лёгкую и выразительную надстройку над стандартным
// пакетом log/slog для структурированного логирования.
//
// Тип Logger реализует исключительно фронтенд-обёртку над slog.Logger.
//
// # Возможности
//
// Пакет logx расширяет стандартный slog следующими возможностями:
//   - Дополнительные уровни логирования: Trace, Notice, Crit, Alert, Emerg, Fatal, Panic
//   - Сигнатуры методов With, WithGroup, Log аналогичны методам *slog.Logger
//   - Удобные "сахарные" методы: Info(), Errorf(), WithFields() и др.
//   - Хелперы без аллокаций: Err(), String(), Int(), Bool()
//   - Тип Fields для структурированного логирования ключ/значение с автоматической
//     сортировкой и фильтрацией пустых значений
//   - Два стиля API: глобальные функции и экземплярные методы с идентичным интерфейсом
//
// # Требования
//
//   - Go 1.27+ (используется пакет log/slog; модуль xlog/v3)
//
// # Сгенерированные методы
//
// Для каждого уровня логирования автоматически генерируются:
//   - Метод экземпляра: Logger.Level(msg, args...)
//   - Метод с контекстом: Logger.LevelContext(ctx, msg, args...)
//   - Глобальная функция: logx.Level(msg, args...)
//   - Глобальная с контекстом: logx.LevelContext(ctx, msg, args...)
//   - Форматированные версии: Logger.Levelf(format, args...)
//   - Форматированные с контекстом: Logger.LevelfContext(ctx, format, args...)
//   - Глобальные форматированные: logx.Levelf(format, args...)
//   - Глобальные форматированные с контекстом: logx.LevelfContext(ctx, format, args...)
//
// Доступные уровни:
//   - Flood, Trace, Debug, Info, Notice, Warn, Error, Crit, Alert, Emerg, Fatal, Panic
//
// # Пример
//
//	log := logx.Default().With("app", "server")
//	log.InfoContext(ctx, "server started", "port", 8080)
//	log.DebugfContext(ctx, "user %s logged in", username)
//
// См. также сгенерированную документацию в файле "api_generated.go".
//
// # Быстрый старт
//
//	// Использование глобального логгера
//	logx.Info("сервер запущен", "port", 8080)
//	logx.Error("ошибка подключения", logx.Fields{"host": addr, "err": err})
//
//	// Создание логгера с контекстом
//	log := logx.Default().WithFields(logx.Fields{"module": "auth"})
//	log.Trace("токен проверен", "user_id", uid)
//
//	// Условные атрибуты (пропускаются пустые значения)
//	logx.Info("запрос",
//		logx.String("trace_id", traceID),
//		logx.Err(err), // не добавится, если err == nil
//	)
//
//	// Кастомный хендлер
//	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
//	log := logx.New(slog.New(h))
//
// # Принципы проектирования
//
//   - Минимальный оверхед: Logger - это struct{ *slog.Logger } (8 байт на amd64)
//   - Без ломающих изменений: все методы *slog.Logger доступны через встраивание
//   - Явный контекст: методы, требующие context, принимают его первым аргументом
//   - Без магии: "сахарные" методы - тонкие обёртки, легко трассируются и тестируются
//
// # Уровни логирования
//
//	logx.LevelAll    = slog.Level(-20) // ALL    (-20) [включить все сообщения]
//	logx.LevelFlood  = slog.Level(-12) // FLOOD  (-12) [избыточные отладочные сообщения]
//	logx.LevelTrace  = slog.Level(-8)  // TRACE  (-8)  [подробная трассировка]
//	logx.LevelDebug  = slog.LevelDebug // DEBUG  (-4)  [обычная отладка или опытная эксплуатация]
//	logx.LevelInfo   = slog.LevelInfo  // INFO   (0)   [стандартный уровень логирования]
//	logx.LevelNotice = slog.Level(2)   // NOTICE (2)   [особые сообщения]
//	logx.LevelWarn   = slog.LevelWarn  // WARN   (4)   [предупреждения]
//	logx.LevelError  = slog.LevelError // ERROR  (8)   [ошибки]
//	logx.LevelCrit   = slog.Level(10)  // CRIT   (10)  [критическая ошибка]
//	logx.LevelAlert  = slog.Level(12)  // ALERT  (12)  [ошибка - требуется немедленное действие]
//	logx.LevelEmerg  = slog.Level(14)  // EMERG  (14)  [ошибка - система неработоспособна]
//	logx.LevelFatal  = slog.Level(16)  // FATAL  (16)  [ошибка + os.Exit(1)]
//	logx.LevelPanic  = slog.Level(18)  // PANIC  (18)  [ошибка + panic()]
//	logx.LevelSilent = slog.Level(20)  // SILENT (20)  [отключить все сообщения]
//
// Для продакшена настройте хендлер на фильтрацию уровней:
//
//	logLevel := xlog.ParseLevelOr("trace", slog.LevelInfo)
//	opts := &slog.HandlerOptions{Level: logLevel.Level()}
//	h := slog.NewJSONHandler(os.Stdout, opts)
//	log := logx.New(slog.New(h)).With("service", "name")
//	log.Info("init logger", "logLevel", logLevel)
//
// См. также: https://pkg.go.dev/log/slog
//
// # Тестирование
//
// Используйте logx.NewNop() для отключения логирования в тестах,
// или перехватывайте вывод через slog.NewTextHandler() на bytes.Buffer.
//
// # Исходные файлы пакета
//
//	api.go           - Основной API: With*, Log, LogAttrs, Logf, ...
//	api_generated.go - Сгенерированные "сахарные" методы и функции
//	generate.go      - Кодогенератор для api_generated.go
//	default.go       - Default()/SetDefault() - обёртка над slog.Default()/slog.SetDefault()
//	doc.go           - Документация пакета (godoc)
//	fields.go        - Тип Fields, преобразования, LogValue
//	helpers.go       - Хелперы: Err, String, Int, Bool
//	internal.go      - Внутренние обёртки: logs, logf, logAttrs
//	levels.go        - Все доступные уровни логирования
//	logger.go        - Тип Logger (встраивание *slog.Logger)
//	new.go           - New() - создание с кастомным slog хендлером
//	nop.go           - NewNop(), nopHandler - для тестов
//	logx_test.go     - Тесты для компонента Logger
package logx

// EOF: "doc.go"
