package token

import (
	"testing"
)

func TestTokenTypeString(t *testing.T) {
	tests := []struct {
		tt   TokenType
		want string
	}{
		{TOKEN_INT, "INT"}, {TOKEN_FLOAT, "FLOAT"}, {TOKEN_STRING, "STRING"},
		{TOKEN_TRUE, "TRUE"}, {TOKEN_FALSE, "FALSE"}, {TOKEN_NIL, "NIL"},
		{TOKEN_IDENT, "IDENT"}, {TOKEN_LET, "LET"}, {TOKEN_FN, "FN"},
		{TOKEN_RETURN, "RETURN"}, {TOKEN_IF, "IF"}, {TOKEN_ELSE, "ELSE"},
		{TOKEN_WHILE, "WHILE"}, {TOKEN_FOR, "FOR"}, {TOKEN_BREAK, "BREAK"},
		{TOKEN_CONTINUE, "CONTINUE"}, {TOKEN_AND, "AND"}, {TOKEN_OR, "OR"},
		{TOKEN_NOT, "NOT"}, {TOKEN_IN, "IN"}, {TOKEN_IMPORT, "IMPORT"},
		{TOKEN_PLUS, "PLUS"}, {TOKEN_MINUS, "MINUS"}, {TOKEN_STAR, "STAR"},
		{TOKEN_SLASH, "SLASH"}, {TOKEN_PERCENT, "PERCENT"}, {TOKEN_POWER, "POWER"},
		{TOKEN_EQ, "EQ"}, {TOKEN_NEQ, "NEQ"}, {TOKEN_LT, "LT"}, {TOKEN_GT, "GT"},
		{TOKEN_EOF, "EOF"}, {TOKEN_NEWLINE, "NEWLINE"}, {TOKEN_ILLEGAL, "ILLEGAL"},
	}
	for _, tt := range tests {
		if got := tt.tt.String(); got != tt.want {
			t.Errorf("TokenType(%d).String() = %q, want %q", int(tt.tt), got, tt.want)
		}
	}
}

func TestTokenTypeStringUnknown(t *testing.T) {
	s := TokenType(999).String()
	if s == "" {
		t.Error("unknown token type should have non-empty string")
	}
}

func TestLookupIdent(t *testing.T) {
	tests := []struct {
		ident string
		want  TokenType
	}{
		{"let", TOKEN_LET}, {"fn", TOKEN_FN}, {"return", TOKEN_RETURN},
		{"if", TOKEN_IF}, {"else", TOKEN_ELSE}, {"while", TOKEN_WHILE},
		{"for", TOKEN_FOR}, {"break", TOKEN_BREAK}, {"continue", TOKEN_CONTINUE},
		{"true", TOKEN_TRUE}, {"false", TOKEN_FALSE}, {"nil", TOKEN_NIL},
		{"and", TOKEN_AND}, {"or", TOKEN_OR}, {"not", TOKEN_NOT},
		{"in", TOKEN_IN}, {"import", TOKEN_IMPORT},
		{"foo", TOKEN_IDENT}, {"bar", TOKEN_IDENT}, {"_x", TOKEN_IDENT},
		{"Let", TOKEN_IDENT}, {"IF", TOKEN_IDENT},
	}
	for _, tt := range tests {
		if got := LookupIdent(tt.ident); got != tt.want {
			t.Errorf("LookupIdent(%q) = %v, want %v", tt.ident, got, tt.want)
		}
	}
}

func TestIsKeyword(t *testing.T) {
	if !IsKeyword("let") {
		t.Error("'let' should be keyword")
	}
	if !IsKeyword("fn") {
		t.Error("'fn' should be keyword")
	}
	if IsKeyword("foo") {
		t.Error("'foo' should not be keyword")
	}
	if IsKeyword("") {
		t.Error("empty string should not be keyword")
	}
}

func TestIsOperator(t *testing.T) {
	if !IsOperator(TOKEN_PLUS) {
		t.Error("PLUS should be operator")
	}
	if !IsOperator(TOKEN_STAR) {
		t.Error("STAR should be operator")
	}
	if IsOperator(TOKEN_INT) {
		t.Error("INT should not be operator")
	}
	if IsOperator(TOKEN_EOF) {
		t.Error("EOF should not be operator")
	}
}

func TestIsComparison(t *testing.T) {
	if !IsComparison(TOKEN_EQ) {
		t.Error("EQ should be comparison")
	}
	if !IsComparison(TOKEN_LTE) {
		t.Error("LTE should be comparison")
	}
	if IsComparison(TOKEN_PLUS) {
		t.Error("PLUS should not be comparison")
	}
}

func TestIsLiteral(t *testing.T) {
	if !IsLiteral(TOKEN_INT) {
		t.Error("INT should be literal")
	}
	if !IsLiteral(TOKEN_STRING) {
		t.Error("STRING should be literal")
	}
	if !IsLiteral(TOKEN_NIL) {
		t.Error("NIL should be literal")
	}
	if IsLiteral(TOKEN_IDENT) {
		t.Error("IDENT should not be literal")
	}
}

func TestKeywords(t *testing.T) {
	kw := Keywords()
	if len(kw) == 0 {
		t.Error("keywords should not be empty")
	}
	if kw["let"] != TOKEN_LET {
		t.Error("keywords should contain 'let'")
	}
	kw["test"] = TOKEN_IDENT
	kw2 := Keywords()
	if _, ok := kw2["test"]; ok {
		t.Error("Keywords() should return a copy")
	}
}

func TestPositionString(t *testing.T) {
	p := Position{Line: 10, Column: 5, Offset: 100}
	s := p.String()
	if s != "10:5" {
		t.Errorf("Position.String() = %q, want %q", s, "10:5")
	}
}

func TestSpanString(t *testing.T) {
	s := Span{
		Start: Position{Line: 1, Column: 1},
		End:   Position{Line: 1, Column: 5},
		File:  "main.prism",
	}
	str := s.String()
	if str != "main.prism:1:1-1:5" {
		t.Errorf("Span.String() = %q", str)
	}
}

func TestSpanStringNoFile(t *testing.T) {
	s := Span{
		Start: Position{Line: 3, Column: 2},
		End:   Position{Line: 3, Column: 8},
	}
	str := s.String()
	if str != "3:2-3:8" {
		t.Errorf("Span.String() = %q", str)
	}
}

func TestNewToken(t *testing.T) {
	sp := Span{Start: Position{Line: 1, Column: 1}, End: Position{Line: 1, Column: 4}}
	tok := NewToken(TOKEN_LET, "let", sp)
	if tok.Type != TOKEN_LET {
		t.Error("type mismatch")
	}
	if tok.Literal != "let" {
		t.Error("literal mismatch")
	}
}

func TestTokenString(t *testing.T) {
	tok := NewToken(TOKEN_INT, "42", Span{})
	s := tok.String()
	if s == "" {
		t.Error("Token.String() should not be empty")
	}
}