package lexer

import (
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

func tokenTypes(tokens []token.Token) []token.TokenType {
	types := make([]token.TokenType, len(tokens))
	for i, t := range tokens {
		types[i] = t.Type
	}
	return types
}

func expectToken(t *testing.T, tok token.Token, typ token.TokenType, literal string) {
	t.Helper()
	if tok.Type != typ {
		t.Errorf("expected type %s, got %s", typ, tok.Type)
	}
	if tok.Literal != literal {
		t.Errorf("expected literal %q, got %q", literal, tok.Literal)
	}
}

func TestLexerEmptyInput(t *testing.T) {
	l := New("", "test")
	tokens := l.Tokenize()
	if len(tokens) != 1 {
		t.Fatalf("expected 1 token (EOF), got %d", len(tokens))
	}
	expectToken(t, tokens[0], token.TOKEN_EOF, "")
}

func TestLexerWhitespaceOnly(t *testing.T) {
	l := New("   \t\t  \r  ", "test")
	tokens := l.Tokenize()
	if len(tokens) != 1 {
		t.Fatalf("expected 1 token (EOF), got %d", len(tokens))
	}
}

func TestLexerNewlines(t *testing.T) {
	l := New("a\nb\n", "test")
	tokens := l.Tokenize()
	expected := []token.TokenType{
		token.TOKEN_IDENT, token.TOKEN_NEWLINE,
		token.TOKEN_IDENT, token.TOKEN_NEWLINE,
		token.TOKEN_EOF,
	}
	types := tokenTypes(tokens)
	if len(types) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(types))
	}
	for i, exp := range expected {
		if types[i] != exp {
			t.Errorf("token %d: expected %s, got %s", i, exp, types[i])
		}
	}
}

func TestLexerIntegers(t *testing.T) {
	tests := []struct {
		input   string
		literal string
	}{
		{"0", "0"},
		{"42", "42"},
		{"1_000_000", "1_000_000"},
		{"0xFF", "0xFF"},
		{"0b1010", "0b1010"},
		{"0o777", "0o777"},
		{"0xDEAD_BEEF", "0xDEAD_BEEF"},
	}
	for _, tt := range tests {
		l := New(tt.input, "test")
		tokens := l.Tokenize()
		if tokens[0].Type != token.TOKEN_INT {
			t.Errorf("input %q: expected INT, got %s", tt.input, tokens[0].Type)
		}
		if tokens[0].Literal != tt.literal {
			t.Errorf("input %q: expected literal %q, got %q", tt.input, tt.literal, tokens[0].Literal)
		}
	}
}

func TestLexerFloats(t *testing.T) {
	tests := []struct {
		input   string
		literal string
	}{
		{"3.14", "3.14"},
		{"0.5", "0.5"},
		{"1.0e10", "1.0e10"},
		{"2.5E-3", "2.5E-3"},
		{"1e5", "1e5"},
		{"3.14_15", "3.14_15"},
	}
	for _, tt := range tests {
		l := New(tt.input, "test")
		tokens := l.Tokenize()
		if tokens[0].Type != token.TOKEN_FLOAT {
			t.Errorf("input %q: expected FLOAT, got %s", tt.input, tokens[0].Type)
		}
		if tokens[0].Literal != tt.literal {
			t.Errorf("input %q: expected literal %q, got %q", tt.input, tt.literal, tokens[0].Literal)
		}
	}
}

func TestLexerStrings(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{`"hello"`, "hello"},
		{`"hello world"`, "hello world"},
		{`"escape\nnewline"`, "escape\nnewline"},
		{`"tab\there"`, "tab\there"},
		{`"quote\""`, `quote"`},
		{`"backslash\\"`, `backslash\`},
		{`'single quotes'`, "single quotes"},
		{`""`, ""},
	}
	for _, tt := range tests {
		l := New(tt.input, "test")
		tokens := l.Tokenize()
		if tokens[0].Type != token.TOKEN_STRING {
			t.Errorf("input %q: expected STRING, got %s", tt.input, tokens[0].Type)
		}
		if tokens[0].Literal != tt.expected {
			t.Errorf("input %q: expected %q, got %q", tt.input, tt.expected, tokens[0].Literal)
		}
	}
}

func TestLexerStringEscapeHex(t *testing.T) {
	l := New(`"\x41\x42"`, "test")
	tokens := l.Tokenize()
	expectToken(t, tokens[0], token.TOKEN_STRING, "AB")
}

func TestLexerStringEscapeUnicode(t *testing.T) {
	l := New(`"\u0041\u0042"`, "test")
	tokens := l.Tokenize()
	expectToken(t, tokens[0], token.TOKEN_STRING, "AB")
}

func TestLexerUnterminatedString(t *testing.T) {
	l := New(`"hello`, "test")
	l.Tokenize()
	if !l.errors.HasErrors() {
		t.Error("expected error for unterminated string")
	}
}

func TestLexerKeywords(t *testing.T) {
	tests := []struct {
		input string
		typ   token.TokenType
	}{
		{"let", token.TOKEN_LET},
		{"fn", token.TOKEN_FN},
		{"return", token.TOKEN_RETURN},
		{"if", token.TOKEN_IF},
		{"else", token.TOKEN_ELSE},
		{"while", token.TOKEN_WHILE},
		{"for", token.TOKEN_FOR},
		{"break", token.TOKEN_BREAK},
		{"continue", token.TOKEN_CONTINUE},
		{"true", token.TOKEN_TRUE},
		{"false", token.TOKEN_FALSE},
		{"nil", token.TOKEN_NIL},
		{"and", token.TOKEN_AND},
		{"or", token.TOKEN_OR},
		{"not", token.TOKEN_NOT},
		{"in", token.TOKEN_IN},
		{"import", token.TOKEN_IMPORT},
	}
	for _, tt := range tests {
		l := New(tt.input, "test")
		tokens := l.Tokenize()
		if tokens[0].Type != tt.typ {
			t.Errorf("input %q: expected %s, got %s", tt.input, tt.typ, tokens[0].Type)
		}
	}
}

func TestLexerIdentifiers(t *testing.T) {
	tests := []string{"foo", "bar_baz", "_private", "camelCase", "PascalCase", "x1", "utf8Ident"}
	for _, input := range tests {
		l := New(input, "test")
		tokens := l.Tokenize()
		if tokens[0].Type != token.TOKEN_IDENT {
			t.Errorf("input %q: expected IDENT, got %s", input, tokens[0].Type)
		}
		if tokens[0].Literal != input {
			t.Errorf("input %q: expected literal %q, got %q", input, input, tokens[0].Literal)
		}
	}
}

func TestLexerOperators(t *testing.T) {
	tests := []struct {
		input string
		typ   token.TokenType
	}{
		{"+", token.TOKEN_PLUS},
		{"-", token.TOKEN_MINUS},
		{"*", token.TOKEN_STAR},
		{"/", token.TOKEN_SLASH},
		{"%", token.TOKEN_PERCENT},
		{"**", token.TOKEN_POWER},
		{"=", token.TOKEN_ASSIGN},
		{"+=", token.TOKEN_PLUS_ASSIGN},
		{"-=", token.TOKEN_MINUS_ASSIGN},
		{"*=", token.TOKEN_STAR_ASSIGN},
		{"/=", token.TOKEN_SLASH_ASSIGN},
		{"==", token.TOKEN_EQ},
		{"!=", token.TOKEN_NEQ},
		{"<", token.TOKEN_LT},
		{">", token.TOKEN_GT},
		{"<=", token.TOKEN_LTE},
		{">=", token.TOKEN_GTE},
		{"->", token.TOKEN_ARROW},
		{"=>", token.TOKEN_FAT_ARROW},
	}
	for _, tt := range tests {
		l := New(tt.input, "test")
		tokens := l.Tokenize()
		if tokens[0].Type != tt.typ {
			t.Errorf("input %q: expected %s, got %s", tt.input, tt.typ, tokens[0].Type)
		}
	}
}

func TestLexerDelimiters(t *testing.T) {
	tests := []struct {
		input string
		typ   token.TokenType
	}{
		{"(", token.TOKEN_LPAREN},
		{")", token.TOKEN_RPAREN},
		{"{", token.TOKEN_LBRACE},
		{"}", token.TOKEN_RBRACE},
		{"[", token.TOKEN_LBRACKET},
		{"]", token.TOKEN_RBRACKET},
		{",", token.TOKEN_COMMA},
		{".", token.TOKEN_DOT},
		{":", token.TOKEN_COLON},
		{";", token.TOKEN_SEMICOLON},
		{"|", token.TOKEN_PIPE},
	}
	for _, tt := range tests {
		l := New(tt.input, "test")
		tokens := l.Tokenize()
		if tokens[0].Type != tt.typ {
			t.Errorf("input %q: expected %s, got %s", tt.input, tt.typ, tokens[0].Type)
		}
	}
}

func TestLexerLineComment(t *testing.T) {
	l := New("a // comment\nb", "test")
	tokens := l.Tokenize()
	types := tokenTypes(tokens)
	expected := []token.TokenType{token.TOKEN_IDENT, token.TOKEN_NEWLINE, token.TOKEN_IDENT, token.TOKEN_EOF}
	if len(types) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(types))
	}
	for i, exp := range expected {
		if types[i] != exp {
			t.Errorf("token %d: expected %s, got %s", i, exp, types[i])
		}
	}
}

func TestLexerBlockComment(t *testing.T) {
	l := New("a /* block\ncomment */ b", "test")
	tokens := l.Tokenize()
	if tokens[0].Type != token.TOKEN_IDENT || tokens[0].Literal != "a" {
		t.Errorf("first token: expected IDENT 'a', got %s %q", tokens[0].Type, tokens[0].Literal)
	}
}

func TestLexerNestedBlockComment(t *testing.T) {
	l := New("a /* outer /* inner */ still comment */ b", "test")
	tokens := l.Tokenize()
	identCount := 0
	for _, tok := range tokens {
		if tok.Type == token.TOKEN_IDENT {
			identCount++
		}
	}
	if identCount != 2 {
		t.Errorf("expected 2 identifiers, got %d", identCount)
	}
}

func TestLexerUnterminatedBlockComment(t *testing.T) {
	l := New("a /* unterminated", "test")
	l.Tokenize()
	if !l.errors.HasErrors() {
		t.Error("expected error for unterminated block comment")
	}
}

func TestLexerComplexExpression(t *testing.T) {
	input := `let result = factorial(n - 1) * n`
	l := New(input, "test")
	tokens := l.Tokenize()
	expected := []token.TokenType{
		token.TOKEN_LET, token.TOKEN_IDENT, token.TOKEN_ASSIGN,
		token.TOKEN_IDENT, token.TOKEN_LPAREN, token.TOKEN_IDENT,
		token.TOKEN_MINUS, token.TOKEN_INT, token.TOKEN_RPAREN,
		token.TOKEN_STAR, token.TOKEN_IDENT, token.TOKEN_EOF,
	}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, exp := range expected {
		if tokens[i].Type != exp {
			t.Errorf("token %d: expected %s, got %s (%q)", i, exp, tokens[i].Type, tokens[i].Literal)
		}
	}
}

func TestLexerFunctionDefinition(t *testing.T) {
	input := `fn add(a, b) { return a + b }`
	l := New(input, "test")
	tokens := l.Tokenize()
	expected := []token.TokenType{
		token.TOKEN_FN, token.TOKEN_IDENT, token.TOKEN_LPAREN,
		token.TOKEN_IDENT, token.TOKEN_COMMA, token.TOKEN_IDENT,
		token.TOKEN_RPAREN, token.TOKEN_LBRACE, token.TOKEN_RETURN,
		token.TOKEN_IDENT, token.TOKEN_PLUS, token.TOKEN_IDENT,
		token.TOKEN_RBRACE, token.TOKEN_EOF,
	}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, exp := range expected {
		if tokens[i].Type != exp {
			t.Errorf("token %d: expected %s, got %s", i, exp, tokens[i].Type)
		}
	}
}

func TestLexerArrayLiteral(t *testing.T) {
	input := `[1, 2, 3]`
	l := New(input, "test")
	tokens := l.Tokenize()
	expected := []token.TokenType{
		token.TOKEN_LBRACKET, token.TOKEN_INT, token.TOKEN_COMMA,
		token.TOKEN_INT, token.TOKEN_COMMA, token.TOKEN_INT,
		token.TOKEN_RBRACKET, token.TOKEN_EOF,
	}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
}

func TestLexerPositionTracking(t *testing.T) {
	l := New("ab\ncd", "file.prism")
	tokens := l.Tokenize()
	if tokens[0].Span.Start.Line != 1 || tokens[0].Span.Start.Column != 1 {
		t.Errorf("first token: expected 1:1, got %d:%d",
			tokens[0].Span.Start.Line, tokens[0].Span.Start.Column)
	}
	// tokens[1] is NEWLINE
	if tokens[2].Span.Start.Line != 2 || tokens[2].Span.Start.Column != 1 {
		t.Errorf("third token: expected 2:1, got %d:%d",
			tokens[2].Span.Start.Line, tokens[2].Span.Start.Column)
	}
}

func TestLexerFileNameInSpan(t *testing.T) {
	l := New("x", "myfile.prism")
	tokens := l.Tokenize()
	if tokens[0].Span.File != "myfile.prism" {
		t.Errorf("expected file 'myfile.prism', got %q", tokens[0].Span.File)
	}
}

func TestLexerIllegalCharacter(t *testing.T) {
	l := New("@", "test")
	tokens := l.Tokenize()
	if tokens[0].Type != token.TOKEN_ILLEGAL {
		t.Errorf("expected ILLEGAL, got %s", tokens[0].Type)
	}
	if !l.errors.HasErrors() {
		t.Error("expected error for illegal character")
	}
}

func TestLexerUTF8Identifiers(t *testing.T) {
	l := New("değişken", "test")
	tokens := l.Tokenize()
	if tokens[0].Type != token.TOKEN_IDENT {
		t.Errorf("expected IDENT, got %s", tokens[0].Type)
	}
	if tokens[0].Literal != "değişken" {
		t.Errorf("expected 'değişken', got %q", tokens[0].Literal)
	}
}

func TestLexerMixedExpressions(t *testing.T) {
	input := `if x >= 10 and y != 0 { return x / y }`
	l := New(input, "test")
	tokens := l.Tokenize()
	expected := []token.TokenType{
		token.TOKEN_IF, token.TOKEN_IDENT, token.TOKEN_GTE,
		token.TOKEN_INT, token.TOKEN_AND, token.TOKEN_IDENT,
		token.TOKEN_NEQ, token.TOKEN_INT, token.TOKEN_LBRACE,
		token.TOKEN_RETURN, token.TOKEN_IDENT, token.TOKEN_SLASH,
		token.TOKEN_IDENT, token.TOKEN_RBRACE, token.TOKEN_EOF,
	}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, exp := range expected {
		if tokens[i].Type != exp {
			t.Errorf("token %d: expected %s, got %s", i, exp, tokens[i].Type)
		}
	}
}

func TestLexerCompoundAssignment(t *testing.T) {
	tests := []struct {
		input string
		typ   token.TokenType
	}{
		{"x += 1", token.TOKEN_PLUS_ASSIGN},
		{"x -= 1", token.TOKEN_MINUS_ASSIGN},
		{"x *= 2", token.TOKEN_STAR_ASSIGN},
		{"x /= 3", token.TOKEN_SLASH_ASSIGN},
	}
	for _, tt := range tests {
		l := New(tt.input, "test")
		tokens := l.Tokenize()
		if tokens[1].Type != tt.typ {
			t.Errorf("input %q: expected %s at pos 1, got %s", tt.input, tt.typ, tokens[1].Type)
		}
	}
}

func TestLexerBooleanLiterals(t *testing.T) {
	l := New("true false", "test")
	tokens := l.Tokenize()
	expectToken(t, tokens[0], token.TOKEN_TRUE, "true")
	expectToken(t, tokens[1], token.TOKEN_FALSE, "false")
}

func TestLexerNilLiteral(t *testing.T) {
	l := New("nil", "test")
	tokens := l.Tokenize()
	expectToken(t, tokens[0], token.TOKEN_NIL, "nil")
}

func TestLexerNoErrorsOnValidInput(t *testing.T) {
	inputs := []string{
		`let x = 42`,
		`fn foo(a, b) { return a + b }`,
		`if true { 1 } else { 2 }`,
		`[1, 2, 3]`,
		`"hello world"`,
		`// comment`,
		`/* block */`,
	}
	for _, input := range inputs {
		l := New(input, "test")
		l.Tokenize()
		if l.errors.HasErrors() {
			t.Errorf("input %q: unexpected error: %s", input, l.errors.Format())
		}
	}
}

func TestLexerMultipleTokensPerLine(t *testing.T) {
	l := New("a+b*c", "test")
	tokens := l.Tokenize()
	if len(tokens) != 6 { // a + b * c EOF
		t.Fatalf("expected 6 tokens, got %d", len(tokens))
	}
	expectToken(t, tokens[0], token.TOKEN_IDENT, "a")
	expectToken(t, tokens[1], token.TOKEN_PLUS, "+")
	expectToken(t, tokens[2], token.TOKEN_IDENT, "b")
	expectToken(t, tokens[3], token.TOKEN_STAR, "*")
	expectToken(t, tokens[4], token.TOKEN_IDENT, "c")
}

func TestLexerPowerOperator(t *testing.T) {
	l := New("2 ** 10", "test")
	tokens := l.Tokenize()
	expectToken(t, tokens[1], token.TOKEN_POWER, "**")
}

func TestLexerNegativeNumber(t *testing.T) {
	l := New("-42", "test")
	tokens := l.Tokenize()
	expectToken(t, tokens[0], token.TOKEN_MINUS, "-")
	expectToken(t, tokens[1], token.TOKEN_INT, "42")
}