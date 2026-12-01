// File: "sprint.go"

package xlog

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

// Типы данных, соответствующие данному интерфейсу
// выводятся с помощью метода String() без рефлексии
// с помощью функции Sprint() при использовании TintHandler
type Stringer interface {
	String() string
}

// Sprint - преобразует структуру данных в строку в формате
// близком к стандартному формату "%+v", но с обработкой
// указателей и вложенных структур.
// Используется рефлексия.
// Опционально могут поддерживаться JSON теги (если UseJSONTags=true)
// Функция используется для отображения структур данных в TintHandler'е.
// Если интерфейс имеет метод String, то для преобразования к строке
// используется он.
//
//	val - значение произвольного типа, включая структуры, указатели
//	на структуры, ошибки и карты.
func Sprint(val any) string {
	return sprint("", val)
}

// Sprint - преобразует структуру данных в строку в формате
// близком к стандартному формату "%+v", но с обработкой
// указателей и вложенных структур.
// Используется рефлексия.
// Опционально могут поддерживаться JSON теги (если UseJSONTags=true).
// Если интерфейс имеет метод String, то для преобразования к строке
// используется он.
//
//	prefix - префикс "&", если данная структура была доступна по указателю
func sprint(prefix string, val any) string {
	stringer, ok := val.(Stringer)
	if ok {
		return stringer.String()
	}

	switch v := val.(type) {
	case error:
		return v.Error()

	case time.Time:
		return v.Format(RFC3339Micro)

	case time.Duration:
		return fmt.Sprintf("%v", v)
	}

	v := reflect.ValueOf(val)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsZero() {
			return "<nil>"
		}
		elem := v.Elem()
		return sprint("&", elem.Interface())

	case reflect.Struct:
		buf := newBuffer()
		defer buf.Free()
		buf.WriteString(prefix + "{")
		delim := ""
		for i := 0; i < v.NumField(); i++ {
			field := v.Type().Field(i)
			name := field.Name
			if UseJSONTags {
				if tag := field.Tag.Get("json"); tag != "" {
					tags := strings.Split(tag, ",")
					name = tags[0] // использовать только первый токен до ","
				}
			}
			value := sprint("", v.Field(i).Interface())
			buf.WriteString(delim + name + ":" + value)
			delim = " "
		} // for
		buf.WriteString("}")
		return buf.String()

	default:
		return fmt.Sprintf("%+v", val)
	}
}

// EOF: "sprint.go"
