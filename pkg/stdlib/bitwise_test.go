package stdlib

import "testing"

func TestBitAnd(t *testing.T) {
	if BitAnd(0xFF, 0x0F) != 0x0F { t.Error("AND") }
}

func TestBitOr(t *testing.T) {
	if BitOr(0xF0, 0x0F) != 0xFF { t.Error("OR") }
}

func TestBitXor(t *testing.T) {
	if BitXor(0xFF, 0x0F) != 0xF0 { t.Error("XOR") }
}

func TestBitNot(t *testing.T) {
	if BitNot(0) != -1 { t.Error("NOT 0") }
}

func TestBitShift(t *testing.T) {
	if BitShiftLeft(1, 3) != 8 { t.Error("shift left") }
	if BitShiftRight(8, 3) != 1 { t.Error("shift right") }
}

func TestPopCount(t *testing.T) {
	if PopCount(0) != 0 { t.Error("popcount 0") }
	if PopCount(1) != 1 { t.Error("popcount 1") }
	if PopCount(7) != 3 { t.Error("popcount 7") }
	if PopCount(255) != 8 { t.Error("popcount 255") }
}

func TestLeadingZeros(t *testing.T) {
	if LeadingZeros(0) != 64 { t.Error("LZ 0") }
	if LeadingZeros(1) != 63 { t.Error("LZ 1") }
}

func TestTrailingZeros(t *testing.T) {
	if TrailingZeros(0) != 64 { t.Error("TZ 0") }
	if TrailingZeros(8) != 3 { t.Error("TZ 8") }
	if TrailingZeros(1) != 0 { t.Error("TZ 1") }
}

func TestIsPowerOfTwo(t *testing.T) {
	if !IsPowerOfTwo(1) { t.Error("1") }
	if !IsPowerOfTwo(2) { t.Error("2") }
	if !IsPowerOfTwo(1024) { t.Error("1024") }
	if IsPowerOfTwo(3) { t.Error("3") }
	if IsPowerOfTwo(0) { t.Error("0") }
	if IsPowerOfTwo(-1) { t.Error("-1") }
}

func TestNextPowerOfTwo(t *testing.T) {
	if NextPowerOfTwo(0) != 1 { t.Error("0") }
	if NextPowerOfTwo(3) != 4 { t.Error("3") }
	if NextPowerOfTwo(5) != 8 { t.Error("5") }
	if NextPowerOfTwo(8) != 8 { t.Error("8") }
	if NextPowerOfTwo(1000) != 1024 { t.Error("1000") }
}