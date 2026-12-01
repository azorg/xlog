// File: "defaults.go"

package xlog

// DefaultConfig возвращает конфигурацию логгера по умолчанию
func DefaultConfig() Config {
	return Config{
		Level:      "info",
		Pipe:       "stderr",
		File:       "",
		FileMode:   "0640",
		Format:     "tint",
		GoId:       false,
		IdOn:       false,
		SumOn:      false,
		SumFull:    false,
		SumChain:   false,
		SumAlone:   false,
		TimeOff:    false,
		TimeUTC:    false, // локальное время (по умолчанию)
		TimeMicro:  false,
		TimeFormat: "StdTime",
		Src:        true,
		SrcPkg:     true,
		SrcFunc:    false,
		SrcExt:     false,
		SrcFields:  nil,
		ColorOff:   false,
		LevelOff:   false,
		Prefix:     "",
		AddKey:     "",
		AddValue:   "",
		RateLimit: RateLimitConfig{
			Disable:       false,
			MaxNum:        100,
			IntervalMs:    1000,
			FlushPeriodMs: 5000,
		},
		Rotate: RotateConfig{
			Enable:     true,
			MaxSize:    10, // MB
			MaxAge:     10, // days
			MaxBackups: 100,
			TimeUTC:    false, // локальное время (по умолчанию)
			Compress:   true,
		},
	}
}

// EOF: "defaults.go"
