// File: "crc16_test.go"

package crc16

import "testing"

// algorithms - все предопределённые алгоритмы с эталонным значением Check
// (CRC строки "123456789").
var algorithms = []Params{
	CRC16_ARC, CRC16_AUG_CCITT, CRC16_BUYPASS, CRC16_CCITT_FALSE,
	CRC16_CDMA2000, CRC16_DDS_110, CRC16_DECT_R, CRC16_DECT_X, CRC16_DNP,
	CRC16_EN_13757, CRC16_GENIBUS, CRC16_MAXIM, CRC16_MCRF4XX,
	CRC16_RIELLO, CRC16_T10_DIF, CRC16_TELEDISK, CRC16_TMS37157,
	CRC16_USB, CRC16_CRC_A, CRC16_KERMIT, CRC16_MODBUS, CRC16_X_25,
	CRC16_XMODEM,
}

func Test_CRC16_Check(t *testing.T) {
	data := []byte("123456789")
	for _, p := range algorithms {
		table := MakeTable(p)
		if got := Checksum(data, table); got != p.Check {
			t.Fatalf("%s: checksum=%#04x; want %#04x", p.Name, got, p.Check)
		}
	}
}

func Test_CRC16_Hash(t *testing.T) {
	data := []byte("123456789")
	table := MakeTable(CRC16_MODBUS)
	h := New(table)

	if h.Size() != 2 || h.BlockSize() != 1 {
		t.Fatalf("Size/BlockSize = %d/%d; want 2/1", h.Size(), h.BlockSize())
	}
	if _, err := h.Write(data[:4]); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Write(data[4:]); err != nil {
		t.Fatal(err)
	}

	got := h.Sum16()
	if got != CRC16_MODBUS.Check {
		t.Fatalf("Sum16=%#04x; want %#04x", got, CRC16_MODBUS.Check)
	}

	// Sum - big-endian представление Sum16 и не меняет состояние.
	sum := h.Sum(nil)
	if len(sum) != 2 || uint16(sum[0])<<8|uint16(sum[1]) != got {
		t.Fatalf("Sum=%x; want big-endian of %#04x", sum, got)
	}
	if h.Sum16() != got {
		t.Fatalf("Sum changed digest state")
	}

	// Reset + повторный прогон даёт тот же результат.
	h.Reset()
	h.Write(data)
	if h.Sum16() != got {
		t.Fatalf("after Reset: Sum16=%#04x; want %#04x", h.Sum16(), got)
	}
}

// EOF: "crc16_test.go"
