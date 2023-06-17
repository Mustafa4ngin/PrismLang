package repl

import "strings"

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorCyan   = "\033[36m"
	ColorGray   = "\033[90m"
)

var highlightKeywords = map[string]string{
	"let": ColorBlue, "fn": ColorBlue, "return": ColorBlue,
	"if": ColorBlue, "else": ColorBlue, "while": ColorBlue,
	"for": ColorBlue, "break": ColorBlue, "continue": ColorBlue,
	"in": ColorBlue, "import": ColorBlue,
	"true": ColorCyan, "false": ColorCyan, "nil": ColorCyan,
	"and": ColorYellow, "or": ColorYellow, "not": ColorYellow,
}

func Highlight(input string) string {
	words := tokenizeForHighlight(input)
	var sb strings.Builder
	for _, w := range words {
		if color, ok := highlightKeywords[w]; ok {
			sb.WriteString(color)
			sb.WriteString(w)
			sb.WriteString(ColorReset)
		} else if isStringToken(w) {
			sb.WriteString(ColorGreen)
			sb.WriteString(w)
			sb.WriteString(ColorReset)
		} else if isNumberToken(w) {
			sb.WriteString(ColorCyan)
			sb.WriteString(w)
			sb.WriteString(ColorReset)
		} else if isComment(w) {
			sb.WriteString(ColorGray)
			sb.WriteString(w)
			sb.WriteString(ColorReset)
		} else {
			sb.WriteString(w)
		}
	}
	return sb.String()
}

func tokenizeForHighlight(input string) []string {
	var tokens []string
	i := 0
	for i < len(input) {
		ch := input[i]
		if ch == ' ' || ch == '\t' {
			j := i
			for j < len(input) && (input[j] == ' ' || input[j] == '\t') {
				j++
			}
			tokens = append(tokens, input[i:j])
			i = j
		} else if ch == '"' || ch == '\'' || ch == '`' {
			j := i + 1
			for j < len(input) && input[j] != ch {
				if input[j] == '\\' { j++ }
				j++
			}
			if j < len(input) { j++ }
			tokens = append(tokens, input[i:j])
			i = j
		} else if ch == '/' && i+1 < len(input) && input[i+1] == '/' {
			tokens = append(tokens, input[i:])
			break
		} else if isIdentStartByte(ch) {
			j := i + 1
			for j < len(input) && isIdentByte(input[j]) {
				j++
			}
			tokens = append(tokens, input[i:j])
			i = j
		} else if ch >= '0' && ch <= '9' {
			j := i + 1
			for j < len(input) && (input[j] >= '0' && input[j] <= '9' || input[j] == '.' || input[j] == '_') {
				j++
			}
			tokens = append(tokens, input[i:j])
			i = j
		} else {
			tokens = append(tokens, string(ch))
			i++
		}
	}
	return tokens
}

func isIdentStartByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}

func isIdentByte(b byte) bool {
	return isIdentStartByte(b) || (b >= '0' && b <= '9')
}

func isStringToken(s string) bool {
	return len(s) >= 2 && (s[0] == '"' || s[0] == '\'' || s[0] == '`')
}

func isNumberToken(s string) bool {
	if len(s) == 0 { return false }
	return s[0] >= '0' && s[0] <= '9'
}

func isComment(s string) bool {
	return strings.HasPrefix(s, "//")
}