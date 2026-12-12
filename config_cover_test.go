// File: "config_cover_test.go"
//go:build go1.27

package xlog

import (
	"flag"
	"testing"
)

// TestEnvConfig проверяет чтение всех переменных окружения.
// spec: C4, E1
func TestEnvConfig(t *testing.T) {
	vars := map[string]string{
		"LOG_LEVEL": "debug", "LOG_PIPE": "stderr", "LOG_FILE": "/tmp/x.log",
		"LOG_FILE_MODE": "0640", "LOG_FORMAT": "json", "LOG_GOID": "on",
		"LOG_ID": "on", "LOG_SUM": "on", "LOG_SUM_FULL": "on",
		"LOG_SUM_CHAIN": "on", "LOG_SUM_ALONE": "on", "LOG_TIME": "off",
		"LOG_TIME_UTC": "on", "LOG_TIME_MICRO": "on",
		"LOG_TIME_FORMAT": "15:04", "LOG_SRC": "on", "LOG_SRC_PKG": "on",
		"LOG_SRC_FUNC": "on", "LOG_SRC_EXT": "on", "LOG_COLOR": "off",
		"LOG_LEVEL_OFF": "on", "LOG_ROTATE": "on",
		"LOG_ROTATE_MAX_SIZE": "7", "LOG_ROTATE_MAX_AGE": "8",
		"LOG_ROTATE_MAX_BACKUPS": "9", "LOG_ROTATE_TIME_UTC": "on",
		"LOG_ROTATE_COMPRESS": "on",
	}
	for k, v := range vars {
		t.Setenv(k, v)
	}
	cfg := Config{}
	Env(&cfg)
	if cfg.Level != "debug" || cfg.Pipe != "stderr" || cfg.File != "/tmp/x.log" ||
		cfg.FileMode != "0640" || cfg.Format != "json" || !cfg.GoId ||
		!cfg.IdOn || !cfg.SumOn || !cfg.SumFull || !cfg.SumChain ||
		!cfg.SumAlone || !cfg.TimeUTC || !cfg.TimeMicro ||
		cfg.TimeFormat != "15:04" || !cfg.Src || !cfg.SrcPkg || !cfg.SrcFunc ||
		!cfg.ColorOff || !cfg.LevelOff || !cfg.Rotate.Enable ||
		cfg.Rotate.MaxSize != 7 || cfg.Rotate.MaxAge != 8 ||
		cfg.Rotate.MaxBackups != 9 || !cfg.Rotate.TimeUTC || !cfg.Rotate.Compress {
		t.Fatalf("Env() = %+v", cfg)
	}

	// LOG_SOURCE включает pkg/func и выключает ext.
	t.Setenv("X_SOURCE", "on")
	cfg = Config{}
	cfg.Getenv("x")
	if !cfg.Src || !cfg.SrcPkg || !cfg.SrcFunc || cfg.SrcExt {
		t.Fatalf("Getenv(SOURCE) = %+v", cfg)
	}
}

// TestFlagsConfig проверяет разбор флагов логгера.
// spec: C4, E2
func TestFlagsConfig(t *testing.T) {
	fs := flag.NewFlagSet("xlog", flag.ContinueOnError)
	f := FlagSet(fs, "x")
	args := []string{
		"--x-level=warn", "--x-pipe=stderr", "--x-file=/tmp/x.log",
		"--x-file-mode=0644", "--x-format=json", "--x-goid=on",
		"--x-id=on", "--x-sum=on", "--x-sum-full=on", "--x-sum-chain=on",
		"--x-sum-alone=on", "--x-time=off", "--x-time-utc=on",
		"--x-time-micro=on", "--x-time-format=15:04", "--x-src=on",
		"--x-src-pkg=on", "--x-src-func=on", "--x-src-ext=on",
		"--x-source", "--x-color=off", "--x-level-off=on",
		"--x-rate-limit=on", "--x-rate-limit-max-num=5",
		"--x-rate-limit-interval-ms=100", "--x-rate-limit-flush-period-ms=200",
		"--x-rotate=on", "--x-rotate-max-size=7", "--x-rotate-max-age=8",
		"--x-rotate-max-backups=9", "--x-rotate-time-utc=on",
		"--x-rotate-compress=on",
	}
	if err := fs.Parse(args); err != nil {
		t.Fatalf("Parse() error: %v", err)
	}
	cfg := Config{}
	f.UpdateConfig(&cfg)
	if cfg.Level != "warn" || cfg.Pipe != "stderr" || cfg.File != "/tmp/x.log" ||
		cfg.FileMode != "0644" || cfg.Format != "json" || !cfg.GoId ||
		!cfg.IdOn || !cfg.SumOn || !cfg.SumFull || !cfg.SumChain ||
		!cfg.SumAlone || !cfg.TimeUTC || !cfg.TimeMicro ||
		cfg.TimeFormat != "15:04" || !cfg.Src || !cfg.SrcPkg || !cfg.SrcFunc ||
		!cfg.ColorOff || !cfg.LevelOff || !cfg.Rotate.Enable ||
		cfg.Rotate.MaxSize != 7 || cfg.Rotate.MaxAge != 8 ||
		cfg.Rotate.MaxBackups != 9 || !cfg.Rotate.TimeUTC || !cfg.Rotate.Compress {
		t.Fatalf("UpdateConfig() = %+v", cfg)
	}
}

// EOF: "config_cover_test.go"
