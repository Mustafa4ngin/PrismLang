package lexer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Mustafa4ngin/PrismLang/pkg/errors"
	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

type Lexer struct {
	source   string
	filename string
	pos      int
	line     int
	col      int
	errors   *errors.ErrorList
	tokens   []token.Token
}

func New(source, filename string) *Lexer {
	return &Lexer{
		source:   source,
		filename: filename,
		pos:      0,
		line:     1,
		col:      1,
		errors:   errors.NewErrorList(),
	}
}

func (l *Lexer) Errors() *errors.ErrorList {
	return l.errors
}

func (l *Lexer) Tokenize() []token.Token {
	l.tokens = l.tokens[:0]
	for {
		tok := l.nextToken()
		l.tokens = append(l.tokens, tok)
		if tok.Type == token.TOKEN_EOF {
			break
		}
	}
	return l.tokens
}

func (l *Lexer) currentPos() token.Position {
	return token.Position{Line: l.line, Column: l.col, Offset: l.pos}
}

func (l *Lexer) makeSpan(start token.Position) token.Span {
	return token.Span{Start: start, End: l.currentPos(), File: l.filename}
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.source) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.source[l.pos:])
	return r
}

func (l *Lexer) peekAt(offset int) rune {
	pos := l.pos + offset
	if pos >= len(l.source) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.source[pos:])
	return r
}

func (l *Lexer) advance() rune {
	if l.pos >= len(l.source) {
		return 0
	}
	r, size := utf8.DecodeRuneInString(l.source[l.pos:])
	l.pos += size
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

func (l *Lexer) match(expected rune) bool {
	if l.peek() == expected {
		l.advance()
		return true
	}
	return false
}

func (l *Lexer) skipWhitespace() {
	for {
		ch := l.peek()
		if ch == ' ' || ch == '\t' || ch == '\r' {
			l.advance()
		} else {
			break
		}
	}
}

func (l *Lexer) skipLineComment() {
	for l.peek() != '\n' && l.peek() != 0 {
		l.advance()
	}
}

func (l *Lexer) skipBlockComment() {
	depth := 1
	for depth > 0 && l.pos < len(l.source) {
		if l.peek() == '/' && l.peekAt(1) == '*' {
			l.advance()
			l.advance()
			depth++
		} else if l.peek() == '*' && l.peekAt(1) == '/' {
			l.advance()
			l.advance()
			depth--
		} else {
			l.advance()
		}
	}
	if depth > 0 {
		l.errors.AddError(errors.PhaseLexer,
			token.Span{Start: l.currentPos(), End: l.currentPos(), File: l.filename},
			"unterminated block comment")
	}
}

func (l *Lexer) readString(quote rune) token.Token {
	start := l.currentPos()
	l.advance() // skip opening quote

	var sb strings.Builder
	for {
		ch := l.peek()
		if ch == 0 {
			l.errors.AddError(errors.PhaseLexer, l.makeSpan(start), "unterminated string literal")
			return token.NewToken(token.TOKEN_STRING, sb.String(), l.makeSpan(start))
		}
		if ch == quote {
			l.advance()
			break
		}
		if ch == '\\' {
			l.advance()
			escaped := l.advance()
			switch escaped {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			case 'r':
				sb.WriteByte('\r')
			case '\\':
				sb.WriteByte('\\')
			case '\'':
				sb.WriteByte('\'')
			case '"':
				sb.WriteByte('"')
			case '0':
				sb.WriteByte(0)
			case 'x':
				hex := l.readHexEscape(2)
				sb.WriteRune(hex)
			case 'u':
				hex := l.readHexEscape(4)
				sb.WriteRune(hex)
			default:
				l.errors.AddError(errors.PhaseLexer, l.makeSpan(start),
					fmt.Sprintf("invalid escape sequence '\\%c'", escaped))
				sb.WriteRune(escaped)
			}
		} else if ch == '\n' {
			l.errors.AddError(errors.PhaseLexer, l.makeSpan(start), "newline in string literal")
			break
		} else {
			sb.WriteRune(l.advance())
		}
	}
	return token.NewToken(token.TOKEN_STRING, sb.String(), l.makeSpan(start))
}

func (l *Lexer) readTemplateString() token.Token {
	start := l.currentPos()
	l.advance() // skip opening backtick

	var sb strings.Builder
	hasInterp := false
	for {
		ch := l.peek()
		if ch == 0 {
			l.errors.AddError(errors.PhaseLexer, l.makeSpan(start), "unterminated template string")
			break
		}
		if ch == '`' {
			l.advance()
			break
		}
		if ch == '$' && l.peekAt(1) == '{' {
			hasInterp = true
			l.advance() // $
			l.advance() // {
			// For now, we treat template strings as plain strings
			// by reading until } and converting the content
			sb.WriteString("${")
			depth := 1
			for depth > 0 && l.pos < len(l.source) {
				inner := l.peek()
				if inner == '{' {
					depth++
				} else if inner == '}' {
					depth--
					if depth == 0 {
						l.advance()
						sb.WriteByte('}')
						break
					}
				}
				sb.WriteRune(l.advance())
			}
			continue
		}
		sb.WriteRune(l.advance())
	}
	if hasInterp {
		return token.NewToken(token.TOKEN_TEMPLATE_STR, sb.String(), l.makeSpan(start))
	}
	return token.NewToken(token.TOKEN_STRING, sb.String(), l.makeSpan(start))
}

func (l *Lexer) readHexEscape(digits int) rune {
	var value rune
	for i := 0; i < digits; i++ {
		ch := l.peek()
		if !isHexDigit(ch) {
			l.errors.AddError(errors.PhaseLexer,
				token.Span{Start: l.currentPos(), End: l.currentPos(), File: l.filename},
				fmt.Sprintf("expected hex digit, got '%c'", ch))
			return unicode.ReplacementChar
		}
		l.advance()
		value = value*16 + hexVal(ch)
	}
	return value
}

func (l *Lexer) readNumber() token.Token {
	start := l.currentPos()
	startPos := l.pos

	if l.peek() == '0' {
		next := l.peekAt(1)
		if next == 'x' || next == 'X' {
			l.advance()
			l.advance()
			for isHexDigit(l.peek()) || l.peek() == '_' {
				l.advance()
			}
			return token.NewToken(token.TOKEN_INT, l.source[startPos:l.pos], l.makeSpan(start))
		}
		if next == 'b' || next == 'B' {
			l.advance()
			l.advance()
			for l.peek() == '0' || l.peek() == '1' || l.peek() == '_' {
				l.advance()
			}
			return token.NewToken(token.TOKEN_INT, l.source[startPos:l.pos], l.makeSpan(start))
		}
		if next == 'o' || next == 'O' {
			l.advance()
			l.advance()
			for (l.peek() >= '0' && l.peek() <= '7') || l.peek() == '_' {
				l.advance()
			}
			return token.NewToken(token.TOKEN_INT, l.source[startPos:l.pos], l.makeSpan(start))
		}
	}

	for isDigit(l.peek()) || l.peek() == '_' {
		l.advance()
	}

	isFloat := false
	if l.peek() == '.' && isDigit(l.peekAt(1)) {
		isFloat = true
		l.advance()
		for isDigit(l.peek()) || l.peek() == '_' {
			l.advance()
		}
	}

	if l.peek() == 'e' || l.peek() == 'E' {
		isFloat = true
		l.advance()
		if l.peek() == '+' || l.peek() == '-' {
			l.advance()
		}
		if !isDigit(l.peek()) {
			l.errors.AddError(errors.PhaseLexer, l.makeSpan(start), "expected digit in exponent")
		}
		for isDigit(l.peek()) || l.peek() == '_' {
			l.advance()
		}
	}

	literal := l.source[startPos:l.pos]
	if isFloat {
		return token.NewToken(token.TOKEN_FLOAT, literal, l.makeSpan(start))
	}
	return token.NewToken(token.TOKEN_INT, literal, l.makeSpan(start))
}

func (l *Lexer) readIdentifier() token.Token {
	start := l.currentPos()
	startPos := l.pos

	for isIdentChar(l.peek()) {
		l.advance()
	}

	literal := l.source[startPos:l.pos]
	tokType := token.LookupIdent(literal)
	return token.NewToken(tokType, literal, l.makeSpan(start))
}

func (l *Lexer) nextToken() token.Token {
	l.skipWhitespace()

	if l.pos >= len(l.source) {
		return token.NewToken(token.TOKEN_EOF, "", l.makeSpan(l.currentPos()))
	}

	ch := l.peek()

	if ch == '/' {
		next := l.peekAt(1)
		if next == '/' {
			l.advance()
			l.advance()
			l.skipLineComment()
			return l.nextToken()
		}
		if next == '*' {
			l.advance()
			l.advance()
			l.skipBlockComment()
			return l.nextToken()
		}
	}

	if ch == '\n' {
		start := l.currentPos()
		l.advance()
		return token.NewToken(token.TOKEN_NEWLINE, "\n", l.makeSpan(start))
	}

	if ch == '`' {
		return l.readTemplateString()
	}

	if ch == '"' || ch == '\'' {
		return l.readString(ch)
	}

	if isDigit(ch) {
		return l.readNumber()
	}

	if isIdentStart(ch) {
		return l.readIdentifier()
	}

	start := l.currentPos()
	l.advance()

	switch ch {
	case '+':
		if l.match('=') {
			return token.NewToken(token.TOKEN_PLUS_ASSIGN, "+=", l.makeSpan(start))
		}
		return token.NewToken(token.TOKEN_PLUS, "+", l.makeSpan(start))
	case '-':
		if l.match('>') {
			return token.NewToken(token.TOKEN_ARROW, "->", l.makeSpan(start))
		}
		if l.match('=') {
			return token.NewToken(token.TOKEN_MINUS_ASSIGN, "-=", l.makeSpan(start))
		}
		return token.NewToken(token.TOKEN_MINUS, "-", l.makeSpan(start))
	case '*':
		if l.match('*') {
			if l.match('=') {
				return token.NewToken(token.TOKEN_POWER_ASSIGN, "**=", l.makeSpan(start))
			}
			return token.NewToken(token.TOKEN_POWER, "**", l.makeSpan(start))
		}
		if l.match('=') {
			return token.NewToken(token.TOKEN_STAR_ASSIGN, "*=", l.makeSpan(start))
		}
		return token.NewToken(token.TOKEN_STAR, "*", l.makeSpan(start))
	case '/':
		if l.match('=') {
			return token.NewToken(token.TOKEN_SLASH_ASSIGN, "/=", l.makeSpan(start))
		}
		return token.NewToken(token.TOKEN_SLASH, "/", l.makeSpan(start))
	case '%':
		if l.match('=') {
			return token.NewToken(token.TOKEN_PERCENT_ASSIGN, "%=", l.makeSpan(start))
		}
		return token.NewToken(token.TOKEN_PERCENT, "%", l.makeSpan(start))
	case '=':
		if l.match('=') {
			return token.NewToken(token.TOKEN_EQ, "==", l.makeSpan(start))
		}
		if l.match('>') {
			return token.NewToken(token.TOKEN_FAT_ARROW, "=>", l.makeSpan(start))
		}
		return token.NewToken(token.TOKEN_ASSIGN, "=", l.makeSpan(start))
	case '!':
		if l.match('=') {
			return token.NewToken(token.TOKEN_NEQ, "!=", l.makeSpan(start))
		}
		return token.NewToken(token.TOKEN_NOT, "!", l.makeSpan(start))
	case '<':
		if l.match('=') {
			return token.NewToken(token.TOKEN_LTE, "<=", l.makeSpan(start))
		}
		return token.NewToken(token.TOKEN_LT, "<", l.makeSpan(start))
	case '>':
		if l.match('=') {
			return token.NewToken(token.TOKEN_GTE, ">=", l.makeSpan(start))
		}
		return token.NewToken(token.TOKEN_GT, ">", l.makeSpan(start))
	case '(':
		return token.NewToken(token.TOKEN_LPAREN, "(", l.makeSpan(start))
	case ')':
		return token.NewToken(token.TOKEN_RPAREN, ")", l.makeSpan(start))
	case '{':
		return token.NewToken(token.TOKEN_LBRACE, "{", l.makeSpan(start))
	case '}':
		return token.NewToken(token.TOKEN_RBRACE, "}", l.makeSpan(start))
	case '[':
		return token.NewToken(token.TOKEN_LBRACKET, "[", l.makeSpan(start))
	case ']':
		return token.NewToken(token.TOKEN_RBRACKET, "]", l.makeSpan(start))
	case ',':
		return token.NewToken(token.TOKEN_COMMA, ",", l.makeSpan(start))
	case '.':
		return token.NewToken(token.TOKEN_DOT, ".", l.makeSpan(start))
	case ':':
		return token.NewToken(token.TOKEN_COLON, ":", l.makeSpan(start))
	case ';':
		return token.NewToken(token.TOKEN_SEMICOLON, ";", l.makeSpan(start))
	case '|':
		return token.NewToken(token.TOKEN_PIPE, "|", l.makeSpan(start))
	case '?':
		if l.match('?') {
			return token.NewToken(token.TOKEN_QUESTION_QUESTION, "??", l.makeSpan(start))
		}
		l.errors.AddError(errors.PhaseLexer, l.makeSpan(start),
			fmt.Sprintf("unexpected character '%c' (U+%04X)", ch, ch))
		return token.NewToken(token.TOKEN_ILLEGAL, string(ch), l.makeSpan(start))
	default:
		l.errors.AddError(errors.PhaseLexer, l.makeSpan(start),
			fmt.Sprintf("unexpected character '%c' (U+%04X)", ch, ch))
		return token.NewToken(token.TOKEN_ILLEGAL, string(ch), l.makeSpan(start))
	}
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

func isHexDigit(ch rune) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

func hexVal(ch rune) rune {
	switch {
	case ch >= '0' && ch <= '9':
		return ch - '0'
	case ch >= 'a' && ch <= 'f':
		return ch - 'a' + 10
	case ch >= 'A' && ch <= 'F':
		return ch - 'A' + 10
	default:
		return 0
	}
}

func isIdentStart(ch rune) bool {
	return ch == '_' || unicode.IsLetter(ch)
}

func isIdentChar(ch rune) bool {
	return ch == '_' || unicode.IsLetter(ch) || unicode.IsDigit(ch)
}