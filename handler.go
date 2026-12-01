// File: "handler.go"
//go:build go1.27

package xlog

import (
	"fmt"
	"io"
	"log/slog" // go>=1.21
	"path"
	"path/filepath"
	"time"
)

// NewHandler создаёт новый *slog.Handler на основе заданной структуры
// конфигурации cfg с выдачей журнала через заданный writer.
// Возвращаемый хендлер в соответствии с конфигурацией будет формировать
// требуемые дополнительные атрибуты (goroutine, logId, logSum, repeated).
// Заодно возвращается указатель на slog.LevelVar для возможности
// безопасного управления уровнем логирования в будущем.
//
//	cfg - параметры конфигурации логгера
//	writer - писатель журнала
//	mws - дополнительные обёртки для метода Handle() интерфейса slog.Handler
func NewHandler(
	cfg Config, writer io.Writer, mws ...Middleware) (
	handler slog.Handler, _ *slog.LevelVar) {

	// Если не отключен Rate Limiter, то обогатить перечень middleware
	if !cfg.RateLimit.Disable {
		ms := make([]Middleware, 0, len(mws)+1)
		ms = append(ms, NewMiddlewareRateLimit(cfg.RateLimit))
		mws = append(ms, mws...)
	}

	format := logFormat(cfg.Format)
	if format == logFmtDefault {

		// Не использовать Text/JSON/Tint handler,
		// немного подстроить стандартный slog-handler по умолчанию
		// для реализации возможности управления уровнем логирования,
		// обогатить перечень атрибутов по умолчанию.
		// При этом нельзя управлять выводом (только stdout).
		return NewStdHandler(cfg, mws...)
	}

	var level slog.LevelVar
	level.Set(ParseLevelOr(cfg.Level, DefaultLevel))

	if format == logFmtTint { // использовать TintHandler

		// Выбрать формат временной метки.
		// TimeOff имеет приоритет над TimeFormat: явное отключение
		// метки времени не должно "возвращаться" из-за заданного формата.
		timeFormat := ""
		switch {
		case cfg.TimeOff:
			timeFormat = "" // пустая строка - служебный признак "без времени"
		case cfg.TimeFormat == "":
			timeFormat = defaultTime
			if cfg.TimeMicro {
				timeFormat = defaultTimeMicro
			}
		default:
			timeFormat, _ = TimeFormat(cfg.TimeFormat)
		}

		// Использовать Tinted Handler
		opts := &TintOptions{
			Level:       &level, // slog.Leveler
			AddSource:   cfg.Src,
			SourcePkg:   cfg.SrcPkg,
			SourceFunc:  cfg.SrcFunc,
			NoExt:       !cfg.SrcExt,
			NoLevel:     cfg.LevelOff,
			TimeUTC:     cfg.TimeUTC,
			TimeFormat:  timeFormat,
			NoColor:     cfg.ColorOff,
			ReplaceAttr: nil,
		}

		handler = NewTintHandler(writer, opts)
	} else { // использовать стандартный slog Text/JSON handler
		opts := &slog.HandlerOptions{
			AddSource: cfg.Src,
			Level:     &level, // slog.Leveler
		}

		if format == logFmtJSON {
			cfg.SrcFunc = false // в JSON режиме не требуется
		}

		opts.ReplaceAttr = func(groups []string, a slog.Attr) slog.Attr {
			if format == logFmtJSON {

				// Выдать значение complex128 в JSON журнал как строку
				cval, ok := a.Value.Any().(complex128)
				if ok {
					return slog.String(a.Key, fmt.Sprintf("%v", cval))
				}
			}

			if addLevels { // заменить метод String() типа slog.Level
				level, ok := a.Value.Any().(slog.Level)
				if ok {
					a.Value = slog.StringValue(Level(level).String())
				}
			}

			if len(groups) != 0 { // модифицируем только корневые атрибуты
				return a // вернуть атрибут как есть
			}

			switch a.Key {
			case slog.TimeKey:
				if cfg.TimeOff { // удалить временную метку
					return slog.Attr{}
				}

				t, ok := a.Value.Any().(time.Time)
				if !ok {
					return a // вернуть атрибут как есть (это не время)
				}

				if cfg.TimeUTC { // вывести метку времени в UTC
					t = t.UTC()
					var tstr string
					if cfg.TimeMicro {
						tstr = t.Format(RFC3339Micro)
					} else {
						tstr = t.Format(RFC3339Milli)
					}
					return slog.String(slog.TimeKey, tstr)
				}

				// Тут небольшая "магия" в связи с тем, что slog.TextHandler и
				// slog.JSONHandler реализованы несколько по разному:
				//  - TextHandler по умолчанию формирует метку времени с миллисекундами;
				//  - JSONHandler по умолчанию формирует метку времени БЕЗ долей секунд.
				// Код ниже "выравнивает" этот перекос.
				if cfg.TimeMicro {
					return slog.String(slog.TimeKey, t.Format(RFC3339Micro))
				} else if format == logFmtJSON {
					return slog.String(slog.TimeKey, t.Format(RFC3339Milli))
				}

			case slog.SourceKey:
				src, ok := a.Value.Any().(*slog.Source)
				if ok {
					if src.File == "" { // FIX some bug if slog work as standard logger
						return slog.Attr{}
					}
					if cfg.SrcPkg { // directory + file name
						dir, file := filepath.Split(src.File)
						src.File = filepath.Join(filepath.Base(dir), file)
					} else { // only file name
						src.File = path.Base(src.File)
					}
					if !cfg.SrcExt { // remove ".go" extension
						src.File = removeGoExt(src.File)
					}
					src.Function = cropFuncName(src.Function)
					if cfg.SrcFunc { // add function name (not for JSON)
						if src.Function != "" {
							src.File += ":" + src.Function + "()"
						}
					}

					if format == logFmtJSON && // только для JSON
						cfg.SrcFields != nil && len(*cfg.SrcFields) != 0 {

						// Обогатить блок "source" заменив slog.Source на Fields
						srcFields := Fields{
							"function": src.Function,
							"file":     src.File,
							"line":     src.Line,
						}
						for k, v := range *cfg.SrcFields {
							if v != nil { // пропустить <nil> и пустые строки
								if str, ok := v.(string); !ok || str != "" {
									srcFields[k] = v
								}
							}
						} // for
						a.Value = slog.AnyValue(srcFields)
					} else {
						a.Value = slog.AnyValue(src)
					}
				}

			case slog.LevelKey:
				if cfg.LevelOff { // удалить метку уровня
					return slog.Attr{}
				}
			} // switch

			return a
		} // opt.ReplaceAttr

		if format == logFmtText { // logfmt
			handler = slog.NewTextHandler(writer, opts)
		} else { // JSON
			handler = slog.NewJSONHandler(writer, opts)
		}
	}

	if format != logFmtJSON && cfg.Src &&
		cfg.SrcFields != nil /*&& len(cfg.SrcFields.Fields()) != 0*/ {

		// Для текстовых форматов обогатить вывод cfg.SrcFields
		ms := make([]Middleware, 0, len(mws)+1)
		ms = append(ms, NewMiddlewareWithFields(cfg.SrcFields))
		mws = append(ms, mws...)
	}

	// Использовать IdHandler безусловно: он нужен для полноценной работы
	// slog.LogValuer'ов и для применения middleware, даже если logId/logSum
	// и goroutine не запрашивались.
	{

		// Создать дополнительный хендлер-обёртку
		// для добавления в журнал goroutine, logId, logSum
		// и с заданными middleware(s)
		idOpts := &IdOptions{
			GoId:     cfg.GoId,
			LogId:    cfg.IdOn,
			AddSum:   cfg.SumOn,
			SumFull:  cfg.SumFull,
			SumTime:  !cfg.TimeOff,
			SumChain: cfg.SumChain,
			SumAlone: cfg.SumAlone,
		}
		handler = NewIdHandler(handler, idOpts, 0x00, mws...) // sum=0x00
	}

	if cfg.AddKey != "" && cfg.AddValue != nil {

		// Обогатить вывод хендлера заданным дополнительным Key/Value
		attr := slog.Any(cfg.AddKey, slog.AnyValue(cfg.AddValue))
		handler = handler.WithAttrs([]slog.Attr{attr})
	}

	return handler, &level
}

// Создать модернизированный хендлер стандартного slog логгера по умолчанию
// с возможностью управления уровнем логирования и с формированием
// дополнительных атрибутов (goroutine, logId, logSum) и middleware
//
//	cfg - параметры конфигурации логгера
//	mws - обёртки для метода Handle() интерфейса slog.Handler
func NewStdHandler(
	cfg Config, mws ...Middleware) (
	slog.Handler, *slog.LevelVar) {

	// Настроить стандартный (legacy) логгер
	SetupLog(defaultLog, cfg)

	var level slog.LevelVar
	level.Set(ParseLevelOr(cfg.Level, DefaultLevel))

	handler := defaultSlog.Handler() // slog.defaultHandler

	// Создать дополнительный хендлер-обёртку для того, чтобы управлять
	// уровнем логирования стандартного логгера slog
	handler = newLvlHandler(handler, &level)

	if cfg.Src &&
		cfg.SrcFields != nil && len(*cfg.SrcFields) != 0 {

		// Обогатить вывод данных cfg.SrcFields
		mw := NewMiddlewareWithFields(cfg.SrcFields)
		ms := make([]Middleware, 0, len(mws)+1)
		ms = append(ms, mw)
		mws = append(ms, mws...)
	}

	if cfg.GoId || cfg.IdOn || cfg.SumOn || len(mws) != 0 {

		// Создать дополнительный хендлер-обёртку
		// для добавления в журнал goroutine, logId, logSum
		// и с заданными middleware(s)
		idOpts := &IdOptions{
			GoId:     cfg.GoId,
			LogId:    cfg.IdOn,
			AddSum:   cfg.SumOn,
			SumFull:  cfg.SumFull,
			SumTime:  !cfg.TimeOff,
			SumChain: cfg.SumChain,
			SumAlone: cfg.SumAlone,
		}
		handler = NewIdHandler(handler, idOpts, 0x00, mws...) // sum=0x00
	}

	if cfg.AddKey != "" && cfg.AddValue != nil {

		// Обогатить вывод хендлера заданным дополнительным Key/Value
		attr := slog.Any(cfg.AddKey, slog.AnyValue(cfg.AddValue))
		handler = handler.WithAttrs([]slog.Attr{attr})
	}

	return handler, &level
}

// EOF: "handler.go"
