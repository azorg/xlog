// File: "shortcuts.go"

package xlog

// OriginalConfig - конфигурация максимально приближенная к стандартному
// slog.TextHandler "из коробки" и совместимая с некоторыми проектами
func OriginalConfig() Config {
	return Config{
		Level:   "info",
		Format:  "logfmt",
		IdOn:    false,
		SumOn:   false,
		Src:     true,
		SrcPkg:  true,
		SrcFunc: true,
		TimeUTC: false, // локальное время, как у стандартного log
	}
}

// SetupOriginalConfig устанавливает конфигурацию логгера максимально
// близкую к стандартному slog.TextHandler "из коробки" и совместимую
// с некоторыми проектами
func SetupOriginalConfig() Config {
	cfg := OriginalConfig()
	Env(&cfg)
	Setup(cfg)
	return cfg
}

// EOF: "shortcuts.go"
