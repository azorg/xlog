// File: "helpers.go"

package logx

import "log/slog"

// Ключ для ошибки в журнале при использовании обертки Err()
const ErrKey = "err"

// Err возвращает slog.Attr с ключом "err" если err != nil
// или возвращает slog.Attr{} (пустую структуру), который игнорируется
// большинством обработчиков slog при выводе.
// Таким образом можно логировать сообщения и исключать
// не информативные записи типа "err=nil".
func Err(err error) slog.Attr {
	if err == nil {
		return slog.Attr{}
	}
	return slog.Any(ErrKey, err)
}

// String возвращает slog.Attr, если  key != "" и value != ""
// или возвращает slog.Attr{} (пустую структуру), который игнорируется
// большинством обработчиков slog при выводе.
// Данная обёртка позволяет исключить из журнала пустые строки.
func String(key, value string) slog.Attr {
	if value == "" || key == "" {
		return slog.Attr{}
	}
	return slog.String(key, value)
}

// Int возвращает slog.Attr, если key != "" и value != 0
// или возвращает slog.Attr{} (пустую структуру), который игнорируется
// большинством обработчиков slog при выводе.
// Данная обёртка позволяет исключить из журнала нулевые значения.
func Int(key string, value int) slog.Attr {
	if value == 0 || key == "" {
		return slog.Attr{}
	}
	return slog.Int(key, value)
}

// Bool возвращает slog.Attr, если key != "" и value == true
// или возвращает slog.Attr{} (пустую структуру), который игнорируется
// большинством обработчиков slog при выводе.
// Данная обёртка позволяет исключить из журнала значения false.
func Bool(key string, value bool) slog.Attr {
	if !value || key == "" {
		return slog.Attr{}
	}
	return slog.Bool(key, true)
}

// EOF: "helpers.go"
