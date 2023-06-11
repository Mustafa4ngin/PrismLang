package stdlib

import "testing"

func TestParseInt(t *testing.T) {
	v, ok := ParseInt("42")
	if !ok || v != 42 { t.Errorf("ParseInt(42) = %d, %v", v, ok) }

	v, ok = ParseInt("0xFF")
	if !ok || v != 255 { t.Errorf("ParseInt(0xFF) = %d, %v", v, ok) }

	_, ok = ParseInt("abc")
	if ok { t.Error("ParseInt(abc) should fail") }
}

func TestParseFloat(t *testing.T) {
	v, ok := ParseFloat("3.14")
	if !ok || v != 3.14 { t.Errorf("ParseFloat = %f, %v", v, ok) }

	_, ok = ParseFloat("not a number")
	if ok { t.Error("should fail") }
}

func TestParseBool(t *testing.T) {
	tests := []struct{ s string; want bool; ok bool }{
		{"true", true, true}, {"false", false, true},
		{"1", true, true}, {"0", false, true},
		{"yes", true, true}, {"no", false, true},
		{"on", true, true}, {"off", false, true},
		{"maybe", false, false},
	}
	for _, tt := range tests {
		v, ok := ParseBool(tt.s)
		if ok != tt.ok || (ok && v != tt.want) {
			t.Errorf("ParseBool(%q) = %v, %v", tt.s, v, ok)
		}
	}
}

func TestFormatInt(t *testing.T) {
	if FormatInt(42, 10) != "42" { t.Error("base 10") }
	if FormatInt(255, 16) != "ff" { t.Error("base 16") }
	if FormatInt(10, 2) != "1010" { t.Error("base 2") }
}

func TestFormatFloat(t *testing.T) {
	if FormatFloat(3.14159, 2) != "3.14" { t.Error("precision 2") }
	s := FormatFloat(3.14, -1)
	if s != "3.14" { t.Errorf("auto = %q", s) }
}

func TestIntToHex(t *testing.T) {
	if IntToHex(255) != "0xff" { t.Error("hex") }
}

func TestIntToBin(t *testing.T) {
	if IntToBin(10) != "0b1010" { t.Error("bin") }
}

func TestIntToOct(t *testing.T) {
	if IntToOct(8) != "0o10" { t.Error("oct") }
}

func TestCharCode(t *testing.T) {
	if CharCode("A") != 65 { t.Error("A should be 65") }
	if CharCode("") != 0 { t.Error("empty should be 0") }
}

func TestFromCharCode(t *testing.T) {
	if FromCharCode(65) != "A" { t.Error("65 should be A") }
	if FromCharCode(48) != "0" { t.Error("48 should be 0") }
}