package stdlib

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseInt(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	v, err := strconv.ParseInt(s, 0, 64)
	return v, err == nil
}

func ParseFloat(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

func ParseBool(s string) (bool, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "true", "1", "yes", "on":
		return true, true
	case "false", "0", "no", "off":
		return false, true
	default:
		return false, false
	}
}

func FormatInt(v int64, base int) string {
	return strconv.FormatInt(v, base)
}

func FormatFloat(v float64, precision int) string {
	if precision < 0 {
		return fmt.Sprintf("%g", v)
	}
	return strconv.FormatFloat(v, 'f', precision, 64)
}

func FormatBool(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func IntToHex(v int64) string {
	return fmt.Sprintf("0x%x", v)
}

func IntToBin(v int64) string {
	return fmt.Sprintf("0b%b", v)
}

func IntToOct(v int64) string {
	return fmt.Sprintf("0o%o", v)
}

func CharCode(s string) int64 {
	if len(s) == 0 {
		return 0
	}
	runes := []rune(s)
	return int64(runes[0])
}

func FromCharCode(code int64) string {
	return string(rune(code))
}