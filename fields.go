// File: "fields.go"

package xlog

import (
	"encoding/base64"
	"log/slog"
	"net"
	"sort"
	"time"
)

// Fields - простая обёртка для добавления атрибутов в запись журнала
// на основе карты ключ/значение.
//
// Ключи с пустыми строками или значениями nil автоматически исключаются.
// При преобразовании в аргументы или атрибуты ключи сортируются по алфавиту
// для детерминированного порядка в выводе.
type Fields map[string]any

// FieldsProvider - интерфейс для получения атрибутов в виде ключ/значение.
// Позволяет передавать в методы логирования как готовые карты, так и
// пользовательские типы, реализующие этот интерфейс.
type FieldsProvider interface {
	Fields() Fields
}

// Fields реализует интерфейс FieldsProvider, что позволяет передавать
// Fields напрямую в методы, ожидающие FieldsProvider.
func (f Fields) Fields() Fields {
	return f
}

// Args преобразует Fields в последовательность аргументов []any
// для вызова методов типа Log, Info, Debug, With и т.п.
//
//   - Значения nil и пустые ключи исключаются из результата
//   - Ключи возвращаются в отсортированном порядке
//   - Возвращаемый слайс готов к передаче в ...any-параметр
func (fields Fields) Args() []any {
	keys := make([]string, 0, len(fields))
	for k, v := range fields {
		if v != nil && k != "" {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return nil
	}
	sort.Strings(keys) // гарантировать порядок ключей

	args := make([]any, 0, len(keys)*2)
	for _, k := range keys {
		args = append(args, k, fields[k])
	}
	return args
}

// Value эффективно преобразует значение произвольного типа в slog.Value
// без лишних аллокаций для часто используемых типов.
//
// Поддерживаемые оптимизации:
//   - string, int, int64, uint64, float64, bool
//   - time.Time, time.Duration
//   - []byte (кодируется в base64 URL-safe)
//   - net.IP (преобразуется в строковое представление)
//   - error (извлекается сообщение через Error())
//
// Для остальных типов используется slog.AnyValue.
func Value(value any) slog.Value {
	switch val := value.(type) {
	case string:
		return slog.StringValue(val)
	case int:
		return slog.IntValue(val)
	case int64:
		return slog.Int64Value(val)
	case uint64:
		return slog.Uint64Value(val)
	case float64:
		return slog.Float64Value(val)
	case time.Time:
		return slog.TimeValue(val)
	case time.Duration:
		return slog.DurationValue(val)
	case bool:
		return slog.BoolValue(val)
	case []byte:
		return slog.StringValue(base64.URLEncoding.EncodeToString(val))
	case net.IP:
		return slog.StringValue(val.String())
	case error:
		return slog.StringValue(val.Error())
	default:
		return slog.AnyValue(value)
	} // switch
}

// Attrs преобразует Fields в последовательность []slog.Attr
// для вызова высокоэффективного slog метода LogAttrs.
// Значение nil и пустые строки исключаются.
// Атрибуты возвращаются в отсортированном порядке.
func (fields Fields) Attrs() []slog.Attr {
	if len(fields) == 0 {
		return nil
	}
	keys := make([]string, 0, len(fields))
	for k, v := range fields {
		if v != nil && k != "" {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return nil
	}
	sort.Strings(keys)

	as := make([]slog.Attr, 0, len(keys))
	for _, k := range keys {
		as = append(as, slog.Attr{Key: k, Value: Value(fields[k])})
	}
	return as
}

// Value преобразует Fields в групповое значение с помощью slog.GroupValue()
func (fields Fields) Value() slog.Value {
	as := fields.Attrs()
	if len(as) == 0 {

		//return slog.Value{}
		return slog.GroupValue()
	}
	return slog.GroupValue(as...)
}

// slogWithFields создает дочерний *slog.Logger с добавлением заданных атрибутов
//
//	log - исходной slog логгер
//	fields - интерфейс для получения дополнительных атрибутов
func slogWithFields(log *slog.Logger, fields ...FieldsProvider) *slog.Logger {
	if len(fields) == 0 {
		return log
	}

	// Первый проход для подсчёта, чтобы выделить памяти сколько нужно
	totalAttrs := 0
	for _, provider := range fields {
		totalAttrs += len(provider.Fields())
	}

	as := make([]slog.Attr, 0, totalAttrs)
	for i := range fields {
		as = append(as, fields[i].Fields().Attrs()...)
	}

	handler := log.Handler().WithAttrs(as)
	return slog.New(handler)
}

// WithFields создает дочерний логгер с добавлением заданных атрибутов
//
//	fields - интерфейс для получения дополнительных атрибутов
func (log *Logger) WithFields(fields ...FieldsProvider) *Logger {
	return &Logger{
		Logger: slogWithFields(log.Logger, fields...),
		Level:  log.Level,
		Writer: log.Writer,
	}
}

// WithFields создает дочерний логгер с добавлением заданных атрибутов
// на основе глобального логгера
//
//	fields - интерфейс для получения дополнительных атрибутов
func WithFields(fields ...FieldsProvider) *Logger {
	return Default().WithFields(fields...)
}

// EOF: "fields.go"
