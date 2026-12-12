// File: "level_test.go"

package xlog

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"testing"
)

// ============================================================================
// Тесты: ParseLevel — парсинг уровней из строки
// ============================================================================

// spec: A14, L6
func TestParseLevel_TagNames_CaseInsensitive(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected slog.Level
	}{
		{"info lower", "info", LevelInfo},
		{"INFO upper", "INFO", LevelInfo},
		{"Info mixed", "Info", LevelInfo},
		{"debug", "debug", LevelDebug},
		{"DEBUG", "DEBUG", LevelDebug},
		{"warn", "warn", LevelWarn},
		{"error", "error", LevelError},
		{"trace", "trace", LevelTrace},
		{"flood", "flood", LevelFlood},
		{"notice", "notice", LevelNotice},
		{"crit", "crit", LevelCrit},
		{"alert", "alert", LevelAlert},
		{"emerg", "emerg", LevelEmerg},
		{"fatal", "fatal", LevelFatal},
		{"panic", "panic", LevelPanic},
		{"all", "all", LevelAll},
		{"silent", "silent", LevelSilent},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got := ParseLevelOr(tt.input, 1000) // Level
				if got != tt.expected {
					t.Errorf(
						"ParseLevelOr(%q, 1000) = %v (%d), want %v (%d)",
						tt.input, Level(got), got, Level(tt.expected), tt.expected)
				}
			})
	}
}

// spec: A14, L7
func TestParseLevel_NumericStrings(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected slog.Level
	}{
		{"zero", "0", LevelInfo},
		{"debug value", "-4", LevelDebug},
		{"trace value", "-8", LevelTrace},
		{"flood value", "-12", LevelFlood},
		{"warn value", "4", LevelWarn},
		{"error value", "8", LevelError},
		{"crit value", "10", LevelCrit},
		{"fatal value", "16", LevelFatal},
		{"panic value", "18", LevelPanic},
		{"all value", "-20", LevelAll},
		{"silent value", "20", LevelSilent},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got := ParseLevelOr(tt.input, 1000) // Level
				if got != tt.expected {
					t.Errorf(
						"ParseLevelOr(%q, 1000) = %v (%d), want %v (%d)",
						tt.input, Level(got), got, Level(tt.expected), tt.expected)
				}
			})
	}
}

// spec: A14, L6
func TestParseLevel_Offset_Plus(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected slog.Level
	}{
		{"info+2", "info+2", LevelInfo + 2},
		{"INFO+5", "INFO+5", LevelInfo + 5},
		{"debug+1", "debug+1", LevelDebug + 1},
		{"warn+3", "warn+3", LevelWarn + 3},
		{"error+2", "ERROR+2", LevelError + 2},
		{"trace+4", "trace+4", LevelTrace + 4},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got, _ := ParseLevel(tt.input) // Level
				if got != tt.expected {
					t.Errorf(
						"ParseLevel(%q) = %v (%d), want %v (%d)",
						tt.input, Level(got), got, Level(tt.expected), tt.expected)
				}
			})
	}
}

// spec: A14, L6
func TestParseLevel_Offset_Minus(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected slog.Level
	}{
		{"warn-2", "warn-2", LevelWarn - 2},
		{"WARN-4", "WARN-4", LevelWarn - 4}, // warn-4 = info
		{"error-4", "error-4", LevelError - 4},
		{"info-2", "info-2", LevelInfo - 2},
		{"debug-2", "debug-2", LevelDebug - 2},
		{"crit-2", "CRIT-2", LevelCrit - 2},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got, _ := ParseLevel(tt.input) // Level
				if got != tt.expected {
					t.Errorf(
						"ParseLevel(%q) = %v (%d), want %v (%d)",
						tt.input, Level(got), got, Level(tt.expected), tt.expected)
				}
			})
	}
}

// spec: A14, L6
func TestParseLevel_WhitespaceAndEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected slog.Level
	}{
		{"TRACE+1", "TrAcE +1", LevelTrace + 1},
		{"DEBUG-1", " DeBuG - 1 ", LevelDebug - 1},
		{"ERROR+1", " erroR+ 1 ", LevelError + 1},
		{"NOTICE", " notIce", LevelNotice},
		{"with spaces", "  info  ", LevelInfo},
		{"tab+newline", "\tDEBUG\n", LevelDebug},
		{"empty string", "", slog.Level(DefaultLevel)},
		{"invalid tag", "INVALID", slog.Level(DefaultLevel)},
		{"invalid offset", "info+abc", slog.Level(DefaultLevel)},
		{"invalid number", "not-a-number", slog.Level(DefaultLevel)},
		{"partial tag", "inf", slog.Level(DefaultLevel)},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got, err := ParseLevel(tt.input)
				if err != nil && got != DefaultLevel {
					t.Errorf(
						"ParseLevel(%q) = %v (%d), want %v",
						tt.input, Level(got), got, Level(DefaultLevel))
				}
				if got != tt.expected {
					t.Errorf(
						"ParseLevel(%q) = %v (%d), want %v (%d)",
						tt.input, Level(got), got, Level(tt.expected), tt.expected)
				}
			})
	}
}

// spec: A14, L6
func TestParseLevel_DefaultFallback(t *testing.T) {

	// Неизвестные значения должны возвращать DefaultLevel (LevelInfo)
	unknown, err := ParseLevel("unknown_level_12345")
	if err == nil {
		t.Errorf("ParseLevel(unknown) should return error, got %v", unknown)
	}
	if unknown != DefaultLevel {
		t.Errorf("ParseLevel(unknown) should return DefaultLevel, got %v", unknown)
	}

	// Пустая строка после тримма
	empty, err := ParseLevel("   ")
	if err == nil {
		t.Errorf("ParseLevel(empty) should return error, got %v", empty)
	}
	if empty != DefaultLevel {
		t.Errorf("ParseLevel(empty) should return DefaultLevel, got %v", empty)
	}
}

// ============================================================================
// Тесты: Level.String() — форматирование уровня в строку
// ============================================================================

// spec: L2
func TestLevelString_ExactMatches(t *testing.T) {
	tests := []struct {
		level    slog.Level
		expected string
	}{
		{LevelAll, "ALL"},
		{LevelFlood, "FLOOD"},
		{LevelTrace, "TRACE"},
		{LevelDebug, "DEBUG"},
		{LevelInfo, "INFO"},
		{LevelNotice, "NOTICE"},
		{LevelWarn, "WARN"},
		{LevelError, "ERROR"},
		{LevelCrit, "CRIT"},
		{LevelAlert, "ALERT"},
		{LevelEmerg, "EMERG"},
		{LevelFatal, "FATAL"},
		{LevelPanic, "PANIC"},
		{LevelSilent, "SILENT"},
	}

	for _, tt := range tests {
		t.Run(
			tt.expected, func(t *testing.T) {
				got := Level(tt.level).String()
				if got != tt.expected {
					t.Errorf(
						"Level(%d).String() = %q, want %q",
						slog.Level(tt.level), got, tt.expected)
				}
			})
	}
}

// spec: L2
func TestLevelString_WithOffsets(t *testing.T) {
	tests := []struct {
		level    slog.Level
		expected string
	}{
		{LevelInfo + 1, "INFO+1"},
		{LevelInfo + 5, "WARN+1"},
		{LevelDebug - 1, "DEBUG-1"},
		{LevelDebug - 2, "DEBUG-2"},
		{LevelWarn + 2, "WARN+2"},
		{LevelError - 2, "WARN+2"},
		{LevelTrace + 2, "DEBUG-2"},
		{LevelFlood + 4, "TRACE"},
		{LevelAll, "ALL"},
		{LevelAll + 1, "FLOOD-7"},
		{LevelFlood - 1, "FLOOD-1"},
		{LevelTrace - 1, "TRACE-1"},
		{LevelDebug - 1, "DEBUG-1"},
		{LevelInfo - 1, "DEBUG+3"},
		{LevelNotice - 1, "INFO+1"},
		{LevelWarn - 1, "NOTICE+1"},
		{LevelError - 1, "WARN+3"},
		{LevelCrit - 1, "ERROR+1"},
		{LevelAlert - 1, "CRIT+1"},
		{LevelEmerg - 1, "ALERT+1"},
		{LevelFatal - 1, "EMERG+1"},
		{LevelPanic - 1, "FATAL+1"},
		{LevelSilent - 1, "PANIC+1"},
		{LevelSilent, "SILENT"},
		{LevelSilent + 10, "SILENT+10"},
		{LevelFlood + 1, "TRACE-3"},
		{LevelTrace - 1, "TRACE-1"},
	}

	for _, tt := range tests {
		t.Run(
			tt.expected, func(t *testing.T) {
				got := Level(tt.level).String()
				if got != tt.expected {
					t.Errorf(
						"Level(%d).String() = %q, want %q",
						slog.Level(tt.level), got, tt.expected)
				}
			})
	}
}

// spec: L2
func TestLevelString_VsStandardSlog(t *testing.T) {
	tests := []struct {
		name     string
		level    slog.Level
		wantLogx string // реализация logx
		wantSlog string // стандартная slog
	}{
		{"all-10", LevelAll - 10, "ALL-10", "DEBUG-26"},
		{"all-4", LevelAll - 4, "ALL-4", "DEBUG-20"},
		{"all", LevelAll, "ALL", "DEBUG-16"},
		{"all+2", LevelAll + 2, "FLOOD-6", "DEBUG-14"},
		{"flood-2", LevelFlood - 2, "FLOOD-2", "DEBUG-10"},
		{"flood", LevelFlood, "FLOOD", "DEBUG-8"},
		{"flood+2", LevelFlood + 2, "TRACE-2", "DEBUG-6"},
		{"trace-1", LevelTrace - 1, "TRACE-1", "DEBUG-5"},
		{"trace", LevelTrace, "TRACE", "DEBUG-4"},
		{"trace+2", LevelTrace + 2, "DEBUG-2", "DEBUG-2"},
		{"debug", LevelDebug, "DEBUG", "DEBUG"},
		{"debug+1", LevelDebug + 1, "DEBUG+1", "DEBUG+1"},
		{"info-1", LevelInfo - 1, "DEBUG+3", "DEBUG+3"},
		{"info", LevelInfo, "INFO", "INFO"},
		{"info+1", LevelInfo + 1, "INFO+1", "INFO+1"},
		{"notice", LevelNotice, "NOTICE", "INFO+2"},
		{"notice+1", LevelNotice + 1, "NOTICE+1", "INFO+3"},
		{"warn-2", LevelWarn - 2, "NOTICE", "INFO+2"},
		{"warn", LevelWarn, "WARN", "WARN"},
		{"warn+1", LevelWarn + 1, "WARN+1", "WARN+1"},
		{"error", LevelError, "ERROR", "ERROR"},
		{"error+1", LevelError + 1, "ERROR+1", "ERROR+1"},
		{"error+2", LevelError + 2, "CRIT", "ERROR+2"},
		{"crit", LevelCrit, "CRIT", "ERROR+2"},
		{"crit+1", LevelCrit + 1, "CRIT+1", "ERROR+3"},
		{"alert", LevelAlert, "ALERT", "ERROR+4"},
		{"alert+1", LevelAlert + 1, "ALERT+1", "ERROR+5"},
		{"emerg", LevelEmerg, "EMERG", "ERROR+6"},
		{"emerg+1", LevelEmerg + 1, "EMERG+1", "ERROR+7"},
		{"fatal", LevelFatal, "FATAL", "ERROR+8"},
		{"fatal+1", LevelFatal + 1, "FATAL+1", "ERROR+9"},
		{"panic", LevelPanic, "PANIC", "ERROR+10"},
		{"panic+1", LevelPanic + 1, "PANIC+1", "ERROR+11"},
		{"silent", LevelSilent, "SILENT", "ERROR+12"},
		{"silent+10", LevelSilent + 10, "SILENT+10", "ERROR+22"},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {

				// Реализация logx
				gotLogx := Level(tt.level).String()
				if gotLogx != tt.wantLogx {
					t.Errorf(
						"logx.Level(%d).String() = %q, want %q",
						tt.level, gotLogx, tt.wantLogx)
				}

				// Стандартная slog
				gotSlog := tt.level.String()
				if gotSlog != tt.wantSlog {
					t.Errorf(
						"slog.Level(%d).String() = %q, want %q",
						tt.level, gotSlog, tt.wantSlog)
				}

				// Обратный парсинг попутно
				str := strings.ToLower(" " + gotLogx + " ")
				level, err := ParseLevel(str)
				if err != nil {
					t.Errorf(
						"slog.ParseLevel(%s) = %d with error, want %d and no error",
						str, level, tt.level)
				}
				if level != tt.level {
					t.Errorf("slog.ParseLevel(%s) = %d, want %d", str, level, tt.level)
				}
			})
	}
}

// ============================================================================
// Тесты: Level как slog.Leveler
// ============================================================================

// spec: L1
func TestLevel_Leveler_Interface(t *testing.T) {

	// Проверка, что *Level реализует slog.Leveler
	var _ slog.Leveler = (*Level)(nil)

	// Проверка метода Level()
	l := Level(LevelInfo + 3)
	if got := l.Level(); got != slog.Level(LevelInfo+3) {
		t.Errorf("Level.Level() = %d, want %d", got, slog.Level(LevelInfo+3))
	}

	// Проверка через указатель
	ptr := &l
	if got := ptr.Level(); got != slog.Level(LevelInfo+3) {
		t.Errorf("(*Level).Level() = %d, want %d", got, slog.Level(LevelInfo+3))
	}
}

// spec: L1
func TestLevel_Comparison(t *testing.T) {

	// Level основан на slog.Level (int64), поэтому поддерживаются сравнения
	tests := []struct {
		a, b    slog.Level
		less    bool
		equal   bool
		greater bool
	}{
		{LevelDebug, LevelInfo, true, false, false},
		{LevelInfo, LevelInfo, false, true, false},
		{LevelError, LevelWarn, false, false, true},
		{LevelTrace, LevelDebug, true, false, false},
		{LevelFlood, LevelTrace, true, false, false},
		{LevelCrit, LevelError, false, false, true},
		{LevelInfo + 1, LevelInfo, false, false, true},
		{LevelWarn - 1, LevelWarn, true, false, false},
	}

	for _, tt := range tests {
		t.Run(
			"", func(t *testing.T) {
				if (slog.Level(tt.a) < slog.Level(tt.b)) != tt.less {
					t.Errorf("%v < %v: expected %v", tt.a, tt.b, tt.less)
				}
				if (slog.Level(tt.a) == slog.Level(tt.b)) != tt.equal {
					t.Errorf("%v == %v: expected %v", tt.a, tt.b, tt.equal)
				}
				if (slog.Level(tt.a) > slog.Level(tt.b)) != tt.greater {
					t.Errorf("%v > %v: expected %v", tt.a, tt.b, tt.greater)
				}
			})
	}
}

// ============================================================================
// Тесты: интеграция с slog.HandlerOptions
// ============================================================================

// spec: L1
func TestLevel_WithSlogHandlerOptions(t *testing.T) {

	// Level должен корректно работать с slog.HandlerOptions.Level
	levelVar := Level(LevelDebug)
	opts := &slog.HandlerOptions{Level: &levelVar}
	h := slog.NewTextHandler(os.Stdout, opts)
	ctx := context.Background()

	// Проверка, что хендлер использует наш уровень
	if !h.Enabled(ctx, slog.LevelDebug) {
		t.Error("Handler with Level=Debug should enable Debug messages")
	}
	if !h.Enabled(ctx, LevelNotice) {
		t.Error("Handler with Level=Debug should enable Notice messages")
	}
	if h.Enabled(ctx, LevelTrace) {
		t.Error("Handler with Level=Debug should NOT enable Trace messages")
	}

	// Изменение уровня
	levelVar = Level(LevelInfo)
	if h.Enabled(ctx, LevelDebug) {
		t.Error("After change to LevelInfo, Debug should be disabled")
	}
	if !h.Enabled(ctx, slog.LevelInfo) {
		t.Error("After change to LevelInfo, Info should be enabled")
	}
}

// spec: L4
func TestLevel_DynamicLevelVar(t *testing.T) {

	// Тест динамического изменения уровня через slog.LevelVar совместимость
	lv := Level(LevelInfo)
	handler := slog.NewTextHandler(nil, &slog.HandlerOptions{Level: &lv})

	// Проверка Enabled для разных уровней
	if !handler.Enabled(context.Background(), slog.LevelInfo) {
		t.Error("Enabled(Info) should be true at LevelInfo")
	}
	if handler.Enabled(context.Background(), slog.LevelDebug) {
		t.Error("Enabled(Debug) should be false at LevelInfo")
	}

	// Повышаем уровень
	lv = Level(LevelWarn)
	if handler.Enabled(context.Background(), slog.LevelInfo) {
		t.Error("Enabled(Info) should be false at LevelWarn")
	}
	if !handler.Enabled(context.Background(), slog.LevelWarn) {
		t.Error("Enabled(Warn) should be true at LevelWarn")
	}
}

// ============================================================================
// Бенчмарки
// ============================================================================

func BenchmarkParseLevel_Tag(t *testing.B) {
	inputs := []string{"info", "DEBUG", "error", "WARN", "trace"}
	t.ReportAllocs()
	for i := 0; i < t.N; i++ {
		for _, s := range inputs {
			_ = ParseLevelOr(s, 10)
		}
	}
}

func BenchmarkParseLevel_Numeric(t *testing.B) {
	inputs := []string{"0", "-4", "4", "8", "16"}
	t.ReportAllocs()
	for i := 0; i < t.N; i++ {
		for _, s := range inputs {
			_ = ParseLevelOr(s, 0)
		}
	}
}

func BenchmarkParseLevel_Offset(t *testing.B) {
	inputs := []string{"info+2", "debug-1", "warn+3", "error-2"}
	t.ReportAllocs()
	for i := 0; i < t.N; i++ {
		for _, s := range inputs {
			_ = ParseLevelOr(s, LevelFlood)
		}
	}
}

func BenchmarkLevel_String(t *testing.B) {
	levels := []slog.Level{
		LevelAll, LevelFlood, LevelTrace, LevelDebug, LevelInfo,
		LevelNotice, LevelWarn, LevelError, LevelCrit, LevelAlert,
		LevelEmerg, LevelFatal, LevelPanic, LevelSilent,
		LevelInfo + 1, LevelDebug - 2, LevelWarn + 3,
	}
	t.ReportAllocs()
	for i := 0; i < t.N; i++ {
		for _, l := range levels {
			_ = Level(l).String()
		}
	}
}

func BenchmarkLevel_Leveler(t *testing.B) {
	l := Level(LevelInfo + 2)
	t.ReportAllocs()
	for i := 0; i < t.N; i++ {
		_ = l.Level()
	}
}

// EOF: "level_test.go"
