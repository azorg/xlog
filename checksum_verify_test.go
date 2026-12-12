// File: "checksum_verify_test.go"
//go:build go1.27

package xlog

import (
	"encoding/json"
	"testing"
	"time"
	"uuid"
)

// baseRecord формирует корректную JSON-запись.
func baseRecord(t *testing.T) map[string]any {
	t.Helper()
	id := uuid.NewV7()
	return map[string]any{
		TimeKey:   time.Now().UTC().Format(RFC3339Milli),
		LevelKey:  "info",
		MsgKey:    "message",
		GoKey:     float64(7),
		IdKey:     id.String(),
		SourceKey: map[string]any{"file": "f.go", "line": float64(1)},
	}
}

// TestChecksumVerifyFull проверяет полную проверку записи.
// spec: K4
func TestChecksumVerifyFull(t *testing.T) {
	rec := baseRecord(t)
	res, err := ChecksumVerify(true, rec)
	if err != nil {
		t.Fatalf("VerifyFull() error: %v", err)
	}
	if res.Message != "message" || res.Goroutine != 7 || res.LogId == uuid.Nil() {
		t.Fatalf("res = %+v", res)
	}
	if _, err = ChecksumVerifyFull(rec); err != nil {
		t.Fatalf("VerifyFull() direct error: %v", err)
	}

	// logSum вместо logId.
	rec2 := baseRecord(t)
	delete(rec2, IdKey)
	rec2[SumKey] = "00ff"
	res, err = ChecksumVerifyFull(rec2)
	if err != nil || res.LogSum != 0xff {
		t.Fatalf("VerifyFull(logSum) = %+v, %v", res, err)
	}
	// goroutine как int и json.Number.
	rec2 = baseRecord(t)
	rec2[GoKey] = 9
	if res, err = ChecksumVerifyFull(rec2); err != nil || res.Goroutine != 9 {
		t.Fatalf("VerifyFull(int goroutine) = %+v, %v", res, err)
	}
	rec2[GoKey] = json.Number("11")
	if res, err = ChecksumVerifyFull(rec2); err != nil || res.Goroutine != 11 {
		t.Fatalf("VerifyFull(json.Number) = %+v, %v", res, err)
	}
	// source не map игнорируется.
	rec2 = baseRecord(t)
	rec2[SourceKey] = "bad"
	if _, err = ChecksumVerifyFull(rec2); err != nil {
		t.Fatalf("VerifyFull(bad source) error: %v", err)
	}
}

// TestChecksumVerifyFullErrors проверяет ошибки полной проверки.
// spec: K4
func TestChecksumVerifyFullErrors(t *testing.T) {
	cases := []map[string]any{
		{IdKey: "not-uuid"},
		{TimeKey: "bad"},
		{MsgKey: 42, IdKey: uuid.NewV7().String()},
		{SumKey: "zz", MsgKey: "m"},
		{MsgKey: "m"},
	}
	for i, rec := range cases {
		if _, err := ChecksumVerify(true, rec); err == nil {
			t.Fatalf("case %d: VerifyFull succeeded", i)
		}
	}
}

// TestChecksumVerifySimple проверяет упрощённую проверку.
// spec: K5
func TestChecksumVerifySimple(t *testing.T) {
	rec := baseRecord(t)
	res, err := ChecksumVerify(false, rec)
	if err != nil {
		t.Fatalf("VerifySimple() error: %v", err)
	}
	if res.Message != "message" || res.LogId == uuid.Nil() {
		t.Fatalf("res = %+v", res)
	}
	// logSum.
	rec2 := baseRecord(t)
	delete(rec2, IdKey)
	rec2[SumKey] = "00ff"
	if res, err = ChecksumVerifySimple(rec2); err != nil || res.LogSum != 0xff {
		t.Fatalf("VerifySimple(logSum) = %+v, %v", res, err)
	}
	// Пустые необязательные поля.
	rec3 := map[string]any{IdKey: uuid.NewV7().String()}
	if _, err = ChecksumVerifySimple(rec3); err != nil {
		t.Fatalf("VerifySimple(minimal) error: %v", err)
	}
}

// TestChecksumVerifySimpleErrors проверяет ошибки упрощённой проверки.
// spec: K5
func TestChecksumVerifySimpleErrors(t *testing.T) {
	cases := []map[string]any{
		{TimeKey: "bad", IdKey: uuid.NewV7().String()},
		{MsgKey: 42, IdKey: uuid.NewV7().String()},
		{IdKey: "not-uuid"},
		{SumKey: "zz", MsgKey: "m"},
		{MsgKey: "m"},
	}
	for i, rec := range cases {
		if _, err := ChecksumVerifySimple(rec); err == nil {
			t.Fatalf("case %d: VerifySimple succeeded", i)
		}
	}
}

// EOF: "checksum_verify_test.go"
