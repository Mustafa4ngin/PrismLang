package parser

import (
	"github.com/Mustafa4ngin/PrismLang/pkg/errors"
	"github.com/Mustafa4ngin/PrismLang/pkg/lexer"
	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

type internalLexer struct {
	lex *lexer.Lexer
}

func newInternalLexer(source, filename string) *internalLexer {
	return &internalLexer{lex: lexer.New(source, filename)}
}

func (il *internalLexer) Tokenize() []token.Token {
	raw := il.lex.Tokenize()
	filtered := make([]token.Token, 0, len(raw))
	for _, tok := range raw {
		if tok.Type == token.TOKEN_NEWLINE {
			continue
		}
		filtered = append(filtered, tok)
	}
	return filtered
}

func (il *internalLexer) Errors() *errors.ErrorList {
	return il.lex.Errors()
}