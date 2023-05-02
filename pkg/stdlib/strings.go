package stdlib

import (
	"strings"
	"unicode"
)

func ToUpper(s string) string    { return strings.ToUpper(s) }
func ToLower(s string) string    { return strings.ToLower(s) }
func TrimSpace(s string) string  { return strings.TrimSpace(s) }
func TrimLeft(s, cutset string) string  { return strings.TrimLeft(s, cutset) }
func TrimRight(s, cutset string) string { return strings.TrimRight(s, cutset) }

func Contains(s, substr string) bool { return strings.Contains(s, substr) }
func HasPrefix(s, prefix string) bool { return strings.HasPrefix(s, prefix) }
func HasSuffix(s, suffix string) bool { return strings.HasSuffix(s, suffix) }

func IndexOf(s, substr string) int { return strings.Index(s, substr) }
func LastIndexOf(s, substr string) int { return strings.LastIndex(s, substr) }

func Replace(s, old, new string, count int) string {
	return strings.Replace(s, old, new, count)
}
func ReplaceAll(s, old, new string) string { return strings.ReplaceAll(s, old, new) }

func Split(s, sep string) []string { return strings.Split(s, sep) }
func Join(parts []string, sep string) string { return strings.Join(parts, sep) }

func Repeat(s string, count int) string { return strings.Repeat(s, count) }

func Count(s, substr string) int { return strings.Count(s, substr) }

func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func IsPalindrome(s string) bool {
	runes := []rune(strings.ToLower(s))
	filtered := make([]rune, 0, len(runes))
	for _, r := range runes {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			filtered = append(filtered, r)
		}
	}
	for i, j := 0, len(filtered)-1; i < j; i, j = i+1, j-1 {
		if filtered[i] != filtered[j] {
			return false
		}
	}
	return true
}

func IsAlpha(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) { return false }
	}
	return len(s) > 0
}

func IsDigit(s string) bool {
	for _, r := range s {
		if !unicode.IsDigit(r) { return false }
	}
	return len(s) > 0
}

func IsAlnum(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) { return false }
	}
	return len(s) > 0
}

func PadLeft(s string, width int, pad rune) string {
	if len([]rune(s)) >= width { return s }
	diff := width - len([]rune(s))
	return strings.Repeat(string(pad), diff) + s
}

func PadRight(s string, width int, pad rune) string {
	if len([]rune(s)) >= width { return s }
	diff := width - len([]rune(s))
	return s + strings.Repeat(string(pad), diff)
}

func Center(s string, width int, pad rune) string {
	runes := []rune(s)
	if len(runes) >= width { return s }
	diff := width - len(runes)
	left := diff / 2
	right := diff - left
	return strings.Repeat(string(pad), left) + s + strings.Repeat(string(pad), right)
}

func Truncate(s string, maxLen int, suffix string) string {
	runes := []rune(s)
	if len(runes) <= maxLen { return s }
	suffixRunes := []rune(suffix)
	if maxLen <= len(suffixRunes) { return string(runes[:maxLen]) }
	return string(runes[:maxLen-len(suffixRunes)]) + suffix
}

func CharAt(s string, index int) string {
	runes := []rune(s)
	if index < 0 { index = len(runes) + index }
	if index < 0 || index >= len(runes) { return "" }
	return string(runes[index])
}

func Substring(s string, start, end int) string {
	runes := []rune(s)
	if start < 0 { start = 0 }
	if end > len(runes) { end = len(runes) }
	if start >= end { return "" }
	return string(runes[start:end])
}