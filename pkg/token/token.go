package token

import "fmt"

type TokenType int

const (
	// Literals
	TOKEN_INT TokenType = iota
	TOKEN_FLOAT
	TOKEN_STRING
	TOKEN_TRUE
	TOKEN_FALSE
	TOKEN_NIL

	// Identifiers & Keywords
	TOKEN_IDENT
	TOKEN_LET
	TOKEN_FN
	TOKEN_RETURN
	TOKEN_IF
	TOKEN_ELSE
	TOKEN_WHILE
	TOKEN_FOR
	TOKEN_BREAK
	TOKEN_CONTINUE
	TOKEN_AND
	TOKEN_OR
	TOKEN_NOT
	TOKEN_IN
	TOKEN_IMPORT

	// Operators
	TOKEN_PLUS
	TOKEN_MINUS
	TOKEN_STAR
	TOKEN_SLASH
	TOKEN_PERCENT
	TOKEN_POWER
	TOKEN_ASSIGN
	TOKEN_PLUS_ASSIGN
	TOKEN_MINUS_ASSIGN
	TOKEN_STAR_ASSIGN
	TOKEN_SLASH_ASSIGN
	TOKEN_PERCENT_ASSIGN
	TOKEN_POWER_ASSIGN

	// Comparison
	TOKEN_EQ
	TOKEN_NEQ
	TOKEN_LT
	TOKEN_GT
	TOKEN_LTE
	TOKEN_GTE

	// Delimiters
	TOKEN_LPAREN
	TOKEN_RPAREN
	TOKEN_LBRACE
	TOKEN_RBRACE
	TOKEN_LBRACKET
	TOKEN_RBRACKET
	TOKEN_COMMA
	TOKEN_DOT
	TOKEN_COLON
	TOKEN_SEMICOLON
	TOKEN_ARROW
	TOKEN_FAT_ARROW
	TOKEN_PIPE
	TOKEN_QUESTION_QUESTION // ??

	// String interpolation
	TOKEN_INTERP_START  // `... ${
	TOKEN_INTERP_MID    // } ... ${
	TOKEN_INTERP_END    // } ... `
	TOKEN_TEMPLATE_STR  // `no interpolation`

	// Special
	TOKEN_EOF
	TOKEN_NEWLINE
	TOKEN_ILLEGAL
)

var tokenNames = map[TokenType]string{
	TOKEN_INT: "INT", TOKEN_FLOAT: "FLOAT", TOKEN_STRING: "STRING",
	TOKEN_TRUE: "TRUE", TOKEN_FALSE: "FALSE", TOKEN_NIL: "NIL",
	TOKEN_IDENT: "IDENT", TOKEN_LET: "LET", TOKEN_FN: "FN",
	TOKEN_RETURN: "RETURN", TOKEN_IF: "IF", TOKEN_ELSE: "ELSE",
	TOKEN_WHILE: "WHILE", TOKEN_FOR: "FOR", TOKEN_BREAK: "BREAK",
	TOKEN_CONTINUE: "CONTINUE", TOKEN_AND: "AND", TOKEN_OR: "OR",
	TOKEN_NOT: "NOT", TOKEN_IN: "IN", TOKEN_IMPORT: "IMPORT",
	TOKEN_PLUS: "PLUS", TOKEN_MINUS: "MINUS", TOKEN_STAR: "STAR",
	TOKEN_SLASH: "SLASH", TOKEN_PERCENT: "PERCENT", TOKEN_POWER: "POWER",
	TOKEN_ASSIGN: "ASSIGN", TOKEN_PLUS_ASSIGN: "PLUS_ASSIGN",
	TOKEN_MINUS_ASSIGN: "MINUS_ASSIGN", TOKEN_STAR_ASSIGN: "STAR_ASSIGN",
	TOKEN_SLASH_ASSIGN:   "SLASH_ASSIGN",
	TOKEN_PERCENT_ASSIGN: "PERCENT_ASSIGN",
	TOKEN_POWER_ASSIGN:   "POWER_ASSIGN",
	TOKEN_EQ: "EQ", TOKEN_NEQ: "NEQ", TOKEN_LT: "LT", TOKEN_GT: "GT",
	TOKEN_LTE: "LTE", TOKEN_GTE: "GTE",
	TOKEN_LPAREN: "LPAREN", TOKEN_RPAREN: "RPAREN",
	TOKEN_LBRACE: "LBRACE", TOKEN_RBRACE: "RBRACE",
	TOKEN_LBRACKET: "LBRACKET", TOKEN_RBRACKET: "RBRACKET",
	TOKEN_COMMA: "COMMA", TOKEN_DOT: "DOT", TOKEN_COLON: "COLON",
	TOKEN_SEMICOLON: "SEMICOLON", TOKEN_ARROW: "ARROW",
	TOKEN_FAT_ARROW: "FAT_ARROW", TOKEN_PIPE: "PIPE",
	TOKEN_QUESTION_QUESTION: "QUESTION_QUESTION",
	TOKEN_INTERP_START: "INTERP_START", TOKEN_INTERP_MID: "INTERP_MID",
	TOKEN_INTERP_END: "INTERP_END", TOKEN_TEMPLATE_STR: "TEMPLATE_STR",
	TOKEN_EOF: "EOF", TOKEN_NEWLINE: "NEWLINE", TOKEN_ILLEGAL: "ILLEGAL",
}

func (t TokenType) String() string {
	if name, ok := tokenNames[t]; ok {
		return name
	}
	return fmt.Sprintf("UNKNOWN(%d)", int(t))
}

var keywords = map[string]TokenType{
	"let":      TOKEN_LET,
	"fn":       TOKEN_FN,
	"return":   TOKEN_RETURN,
	"if":       TOKEN_IF,
	"else":     TOKEN_ELSE,
	"while":    TOKEN_WHILE,
	"for":      TOKEN_FOR,
	"break":    TOKEN_BREAK,
	"continue": TOKEN_CONTINUE,
	"true":     TOKEN_TRUE,
	"false":    TOKEN_FALSE,
	"nil":      TOKEN_NIL,
	"and":      TOKEN_AND,
	"or":       TOKEN_OR,
	"not":      TOKEN_NOT,
	"in":       TOKEN_IN,
	"import":   TOKEN_IMPORT,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return TOKEN_IDENT
}

type Position struct {
	Line   int
	Column int
	Offset int
}

func (p Position) String() string {
	return fmt.Sprintf("%d:%d", p.Line, p.Column)
}

type Span struct {
	Start Position
	End   Position
	File  string
}

func (s Span) String() string {
	if s.File != "" {
		return fmt.Sprintf("%s:%s-%s", s.File, s.Start, s.End)
	}
	return fmt.Sprintf("%s-%s", s.Start, s.End)
}

type Token struct {
	Type    TokenType
	Literal string
	Span    Span
}

func (t Token) String() string {
	return fmt.Sprintf("Token(%s, %q, %s)", t.Type, t.Literal, t.Span)
}

func NewToken(typ TokenType, literal string, span Span) Token {
	return Token{Type: typ, Literal: literal, Span: span}
}

func IsKeyword(s string) bool {
	_, ok := keywords[s]
	return ok
}

func IsOperator(t TokenType) bool {
	return t >= TOKEN_PLUS && t <= TOKEN_SLASH_ASSIGN
}

func IsComparison(t TokenType) bool {
	return t >= TOKEN_EQ && t <= TOKEN_GTE
}

func IsLiteral(t TokenType) bool {
	return t >= TOKEN_INT && t <= TOKEN_NIL
}

func Keywords() map[string]TokenType {
	result := make(map[string]TokenType, len(keywords))
	for k, v := range keywords {
		result[k] = v
	}
	return result
}