// File: "checksum_cover_test.go"
//go:build go1.27

package xlog

import (
	"errors"
	"log/slog"
	"testing"
	"time"
	"uuid"
)

type csValuer struct{}

func (csValuer) LogValue() slog.Value { return slog.StringValue("v") }

// TestChecksumKinds проверяет ChecksumAttrSlog для всех Kind.
// spec: K1
func TestChecksumKinds(t *testing.T) {
	vals := []slog.Value{
		slog.StringValue("s"),
		slog.BoolValue(true),
		slog.TimeValue(time.Now()),
		slog.DurationValue(time.Second),
		slog.Int64Value(1),
		slog.Uint64Value(2),
		slog.Float64Value(1.5),
		slog.GroupValue(slog.String("a", "b")),
		slog.AnyValue(errors.New("err")),
	}
	for _, v := range vals {
		_ = ChecksumAttrSlog("k", v)
	}
	_ = ChecksumAttrSlog("k", slog.AnyValue(csValuer{}))
}

// TestChecksumAttr проверяет ChecksumAttr для разных типов.
// spec: K2
func TestChecksumAttr(t *testing.T) {
	type st struct{ A int }
	values := []any{
		nil, []byte("b"), errors.New("e"), time.Now(), "s", true,
		int(1), int64(2), uint(3), uint64(4), float32(1.5), float64(2.5),
		[]string{"a", "b"}, map[string]int{"a": 1}, st{A: 1}, &st{A: 2},
	}
	for _, v := range values {
		_ = ChecksumAttr("k", v)
	}
}

// TestChecksumRecords проверяет Simple/Full/Checksum.
// spec: K3
func TestChecksumRecords(t *testing.T) {
	r := slog.NewRecord(time.Now(), slog.LevelInfo, "msg", 0)
	r.Add("k", "v", "n", 1)
	id := uuid.NewV7()
	for _, full := range []bool{false, true} {
		for _, timeOn := range []bool{false, true} {
			_ = Checksum(0, full, timeOn, r, id)
			if full {
				_ = ChecksumFull(0, timeOn, r, id)
			} else {
				_ = ChecksumSimple(0, timeOn, r, id)
			}
		}
	}
	res := ChecksumRes{Source: map[string]any{
		"file": "f.go", "function": "fn", "line": float64(7),
	}}
	if res.SourceToString() == "" {
		t.Fatal("SourceToString() is empty")
	}
}

// EOF: "checksum_cover_test.go"
