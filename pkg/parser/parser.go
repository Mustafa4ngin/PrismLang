package parser

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
	"github.com/Mustafa4ngin/PrismLang/pkg/errors"
	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

type Parser struct {
	tokens  []token.Token
	pos     int
	errors  *errors.ErrorList
	loopDepth int
}

func New(tokens []token.Token) *Parser {
	return &Parser{
		tokens: tokens,
		pos:    0,
		errors: errors.NewErrorList(),
	}
}

func (p *Parser) Errors() *errors.ErrorList {
	return p.errors
}

func (p *Parser) Parse() *ast.Program {
	stmts := make([]ast.Stmt, 0)
	for !p.isAtEnd() {
		p.skipNewlines()
		if p.isAtEnd() {
			break
		}
		stmt := p.parseStatement()
		if stmt != nil {
			stmts = append(stmts, stmt)
		}
	}
	var pos token.Span
	if len(stmts) > 0 {
		pos = token.Span{Start: stmts[0].Span().Start, End: stmts[len(stmts)-1].Span().End}
	}
	return &ast.Program{Stmts: stmts, Pos: pos}
}

func (p *Parser) peek() token.Token {
	if p.pos >= len(p.tokens) {
		return token.Token{Type: token.TOKEN_EOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) advance() token.Token {
	tok := p.peek()
	if tok.Type != token.TOKEN_EOF {
		p.pos++
	}
	return tok
}

func (p *Parser) check(typ token.TokenType) bool {
	return p.peek().Type == typ
}

func (p *Parser) match(types ...token.TokenType) bool {
	for _, typ := range types {
		if p.check(typ) {
			p.advance()
			return true
		}
	}
	return false
}

func (p *Parser) expect(typ token.TokenType) token.Token {
	tok := p.peek()
	if tok.Type != typ {
		p.addError(tok.Span, fmt.Sprintf("expected %s, got %s", typ, tok.Type))
		return tok
	}
	return p.advance()
}

func (p *Parser) isAtEnd() bool {
	return p.peek().Type == token.TOKEN_EOF
}

func (p *Parser) skipNewlines() {
	for p.check(token.TOKEN_NEWLINE) || p.check(token.TOKEN_SEMICOLON) {
		p.advance()
	}
}

func (p *Parser) addError(span token.Span, msg string) {
	p.errors.AddError(errors.PhaseParser, span, msg)
}

func (p *Parser) previous() token.Token {
	if p.pos > 0 {
		return p.tokens[p.pos-1]
	}
	return p.tokens[0]
}

func (p *Parser) synchronize() {
	for !p.isAtEnd() {
		if p.check(token.TOKEN_NEWLINE) || p.check(token.TOKEN_SEMICOLON) {
			p.advance()
			return
		}
		switch p.peek().Type {
		case token.TOKEN_LET, token.TOKEN_FN, token.TOKEN_IF, token.TOKEN_WHILE,
			token.TOKEN_FOR, token.TOKEN_RETURN, token.TOKEN_RBRACE:
			return
		}
		p.advance()
	}
}

// --- Statement Parsing ---

func (p *Parser) parseStatement() ast.Stmt {
	switch p.peek().Type {
	case token.TOKEN_LET:
		return p.parseLetStmt()
	case token.TOKEN_FN:
		return p.parseFnStmt()
	case token.TOKEN_RETURN:
		return p.parseReturnStmt()
	case token.TOKEN_WHILE:
		return p.parseWhileStmt()
	case token.TOKEN_FOR:
		return p.parseForStmt()
	case token.TOKEN_BREAK:
		return p.parseBreakStmt()
	case token.TOKEN_CONTINUE:
		return p.parseContinueStmt()
	case token.TOKEN_IF:
		return p.parseIfStmt()
	default:
		return p.parseExprStmt()
	}
}

func (p *Parser) parseLetStmt() *ast.LetStmt {
	letTok := p.advance()
	name := p.expect(token.TOKEN_IDENT)
	p.expect(token.TOKEN_ASSIGN)
	value := p.parseExpression()
	return &ast.LetStmt{
		Name:  name.Literal,
		Value: value,
		Pos:   token.Span{Start: letTok.Span.Start, End: value.Span().End, File: letTok.Span.File},
	}
}

func (p *Parser) parseFnStmt() *ast.ExprStmt {
	fnExpr := p.parseFnExpr()
	return &ast.ExprStmt{Expression: fnExpr, Pos: fnExpr.Span()}
}

func (p *Parser) parseFnExpr() *ast.FnExpr {
	fnTok := p.advance()
	name := ""
	if p.check(token.TOKEN_IDENT) {
		name = p.advance().Literal
	}
	p.expect(token.TOKEN_LPAREN)
	params := p.parseParamList()
	p.expect(token.TOKEN_RPAREN)
	body := p.parseBlock()
	return &ast.FnExpr{
		Name:   name,
		Params: params,
		Body:   body,
		Pos:    token.Span{Start: fnTok.Span.Start, End: body.Span().End, File: fnTok.Span.File},
	}
}

func (p *Parser) parseParamList() []string {
	params := make([]string, 0)
	if p.check(token.TOKEN_RPAREN) {
		return params
	}
	first := p.expect(token.TOKEN_IDENT)
	params = append(params, first.Literal)
	for p.match(token.TOKEN_COMMA) {
		param := p.expect(token.TOKEN_IDENT)
		params = append(params, param.Literal)
	}
	return params
}

func (p *Parser) parseReturnStmt() *ast.ReturnStmt {
	retTok := p.advance()
	var value ast.Expr
	if !p.check(token.TOKEN_NEWLINE) && !p.check(token.TOKEN_SEMICOLON) &&
		!p.check(token.TOKEN_RBRACE) && !p.isAtEnd() {
		value = p.parseExpression()
	}
	pos := retTok.Span
	if value != nil {
		pos.End = value.Span().End
	}
	return &ast.ReturnStmt{Value: value, Pos: pos}
}

func (p *Parser) parseWhileStmt() *ast.WhileStmt {
	whileTok := p.advance()
	p.loopDepth++
	defer func() { p.loopDepth-- }()
	condition := p.parseExpression()
	body := p.parseBlock()
	return &ast.WhileStmt{
		Condition: condition,
		Body:      body,
		Pos:       token.Span{Start: whileTok.Span.Start, End: body.Span().End, File: whileTok.Span.File},
	}
}

func (p *Parser) parseForStmt() *ast.ForStmt {
	forTok := p.advance()
	p.loopDepth++
	defer func() { p.loopDepth-- }()
	varName := p.expect(token.TOKEN_IDENT)
	p.expect(token.TOKEN_IN)
	iterable := p.parseExpression()
	body := p.parseBlock()
	return &ast.ForStmt{
		Variable: varName.Literal,
		Iterable: iterable,
		Body:     body,
		Pos:      token.Span{Start: forTok.Span.Start, End: body.Span().End, File: forTok.Span.File},
	}
}

func (p *Parser) parseBreakStmt() *ast.BreakStmt {
	tok := p.advance()
	if p.loopDepth == 0 {
		p.addError(tok.Span, "'break' outside of loop")
	}
	return &ast.BreakStmt{Pos: tok.Span}
}

func (p *Parser) parseContinueStmt() *ast.ContinueStmt {
	tok := p.advance()
	if p.loopDepth == 0 {
		p.addError(tok.Span, "'continue' outside of loop")
	}
	return &ast.ContinueStmt{Pos: tok.Span}
}

func (p *Parser) parseIfStmt() ast.Stmt {
	ifExpr := p.parseIfExpr()
	return &ast.ExprStmt{Expression: ifExpr, Pos: ifExpr.Span()}
}

func (p *Parser) parseIfExpr() *ast.IfExpr {
	ifTok := p.advance()
	condition := p.parseExpression()
	then := p.parseBlock()
	var elseBranch ast.Node
	p.skipNewlines()
	if p.match(token.TOKEN_ELSE) {
		p.skipNewlines()
		if p.check(token.TOKEN_IF) {
			elseBranch = p.parseIfExpr()
		} else {
			elseBranch = p.parseBlock()
		}
	}
	endPos := then.Span().End
	if elseBranch != nil {
		endPos = elseBranch.Span().End
	}
	return &ast.IfExpr{
		Condition: condition,
		Then:      then,
		Else:      elseBranch,
		Pos:       token.Span{Start: ifTok.Span.Start, End: endPos, File: ifTok.Span.File},
	}
}

func (p *Parser) parseExprStmt() *ast.ExprStmt {
	expr := p.parseExpression()
	return &ast.ExprStmt{Expression: expr, Pos: expr.Span()}
}

func (p *Parser) parseBlock() *ast.BlockStmt {
	start := p.expect(token.TOKEN_LBRACE)
	stmts := make([]ast.Stmt, 0)
	p.skipNewlines()
	for !p.check(token.TOKEN_RBRACE) && !p.isAtEnd() {
		stmt := p.parseStatement()
		if stmt != nil {
			stmts = append(stmts, stmt)
		}
		p.skipNewlines()
	}
	end := p.expect(token.TOKEN_RBRACE)
	return &ast.BlockStmt{
		Stmts: stmts,
		Pos:   token.Span{Start: start.Span.Start, End: end.Span.End, File: start.Span.File},
	}
}

// --- Expression Parsing (Pratt Parser) ---

type precedence int

const (
	precNone       precedence = iota
	precAssign                // = += -= *= /=
	precNilCoalesce           // ??
	precOr                    // or
	precAnd                   // and
	precEquality              // == !=
	precComparison            // < > <= >=
	precTerm                  // + -
	precFactor                // * / %
	precPower                 // **
	precUnary                 // - not !
	precCall                  // () [] .
)

func (p *Parser) parseExpression() ast.Expr {
	return p.parsePrecedence(precAssign)
}

func (p *Parser) parsePrecedence(minPrec precedence) ast.Expr {
	left := p.parseUnary()

	for {
		prec := p.infixPrecedence(p.peek().Type)
		if prec < minPrec {
			break
		}

		tok := p.peek()
		switch tok.Type {
		case token.TOKEN_ASSIGN, token.TOKEN_PLUS_ASSIGN, token.TOKEN_MINUS_ASSIGN,
			token.TOKEN_STAR_ASSIGN, token.TOKEN_SLASH_ASSIGN,
			token.TOKEN_PERCENT_ASSIGN, token.TOKEN_POWER_ASSIGN:
			op := p.advance()
			right := p.parsePrecedence(precAssign)
			left = &ast.AssignExpr{
				Target: left, Op: op.Type, Value: right,
				Pos: token.Span{Start: left.Span().Start, End: right.Span().End, File: op.Span.File},
			}
		case token.TOKEN_LPAREN:
			left = p.parseCallExpr(left)
		case token.TOKEN_LBRACKET:
			left = p.parseIndexExpr(left)
		case token.TOKEN_DOT:
			left = p.parseMemberExpr(left)
		default:
			op := p.advance()
			nextPrec := prec + 1
			if tok.Type == token.TOKEN_POWER {
				nextPrec = prec // right-associative
			}
			right := p.parsePrecedence(nextPrec)
			left = &ast.BinaryExpr{
				Op: op.Type, Left: left, Right: right,
				Pos: token.Span{Start: left.Span().Start, End: right.Span().End, File: op.Span.File},
			}
		}
	}

	return left
}

func (p *Parser) infixPrecedence(typ token.TokenType) precedence {
	switch typ {
	case token.TOKEN_ASSIGN, token.TOKEN_PLUS_ASSIGN, token.TOKEN_MINUS_ASSIGN,
		token.TOKEN_STAR_ASSIGN, token.TOKEN_SLASH_ASSIGN,
		token.TOKEN_PERCENT_ASSIGN, token.TOKEN_POWER_ASSIGN:
		return precAssign
	case token.TOKEN_QUESTION_QUESTION:
		return precNilCoalesce
	case token.TOKEN_OR:
		return precOr
	case token.TOKEN_AND:
		return precAnd
	case token.TOKEN_EQ, token.TOKEN_NEQ:
		return precEquality
	case token.TOKEN_LT, token.TOKEN_GT, token.TOKEN_LTE, token.TOKEN_GTE:
		return precComparison
	case token.TOKEN_PLUS, token.TOKEN_MINUS:
		return precTerm
	case token.TOKEN_STAR, token.TOKEN_SLASH, token.TOKEN_PERCENT:
		return precFactor
	case token.TOKEN_POWER:
		return precPower
	case token.TOKEN_LPAREN, token.TOKEN_LBRACKET, token.TOKEN_DOT:
		return precCall
	default:
		return precNone
	}
}

func (p *Parser) parseUnary() ast.Expr {
	if p.check(token.TOKEN_MINUS) || p.check(token.TOKEN_NOT) {
		op := p.advance()
		operand := p.parseUnary()
		return &ast.UnaryExpr{
			Op: op.Type, Operand: operand,
			Pos: token.Span{Start: op.Span.Start, End: operand.Span().End, File: op.Span.File},
		}
	}
	return p.parsePrimary()
}

func (p *Parser) parsePrimary() ast.Expr {
	tok := p.peek()
	switch tok.Type {
	case token.TOKEN_INT:
		return p.parseIntLiteral()
	case token.TOKEN_FLOAT:
		return p.parseFloatLiteral()
	case token.TOKEN_STRING:
		p.advance()
		return &ast.StringLiteral{Value: tok.Literal, Pos: tok.Span}
	case token.TOKEN_TRUE:
		p.advance()
		return &ast.BoolLiteral{Value: true, Pos: tok.Span}
	case token.TOKEN_FALSE:
		p.advance()
		return &ast.BoolLiteral{Value: false, Pos: tok.Span}
	case token.TOKEN_NIL:
		p.advance()
		return &ast.NilLiteral{Pos: tok.Span}
	case token.TOKEN_IDENT:
		p.advance()
		return &ast.Identifier{Name: tok.Literal, Pos: tok.Span}
	case token.TOKEN_LPAREN:
		return p.parseGrouped()
	case token.TOKEN_LBRACKET:
		return p.parseArrayLiteral()
	case token.TOKEN_LBRACE:
		return p.parseMapLiteral()
	case token.TOKEN_TEMPLATE_STR:
		return p.parseTemplateLiteral()
	case token.TOKEN_FN:
		return p.parseFnExpr()
	case token.TOKEN_IF:
		return p.parseIfExpr()
	default:
		p.addError(tok.Span, fmt.Sprintf("unexpected token %s", tok.Type))
		p.advance()
		return &ast.NilLiteral{Pos: tok.Span}
	}
}

func (p *Parser) parseIntLiteral() ast.Expr {
	tok := p.advance()
	literal := tok.Literal
	if strings.ContainsRune(literal, '_') {
		literal = strings.ReplaceAll(literal, "_", "")
	}
	var value int64
	var err error
	if strings.HasPrefix(literal, "0x") || strings.HasPrefix(literal, "0X") {
		value, err = strconv.ParseInt(literal[2:], 16, 64)
	} else if strings.HasPrefix(literal, "0b") || strings.HasPrefix(literal, "0B") {
		value, err = strconv.ParseInt(literal[2:], 2, 64)
	} else if strings.HasPrefix(literal, "0o") || strings.HasPrefix(literal, "0O") {
		value, err = strconv.ParseInt(literal[2:], 8, 64)
	} else {
		value, err = strconv.ParseInt(literal, 10, 64)
	}
	if err != nil {
		p.addError(tok.Span, fmt.Sprintf("invalid integer literal: %s", tok.Literal))
		value = 0
	}
	return &ast.IntLiteral{Value: value, Pos: tok.Span}
}

func (p *Parser) parseFloatLiteral() ast.Expr {
	tok := p.advance()
	literal := tok.Literal
	if strings.ContainsRune(literal, '_') {
		literal = strings.ReplaceAll(literal, "_", "")
	}
	value, err := strconv.ParseFloat(literal, 64)
	if err != nil {
		p.addError(tok.Span, fmt.Sprintf("invalid float literal: %s", tok.Literal))
		value = math.NaN()
	}
	return &ast.FloatLiteral{Value: value, Pos: tok.Span}
}

func (p *Parser) parseGrouped() ast.Expr {
	p.advance() // (
	expr := p.parseExpression()
	p.expect(token.TOKEN_RPAREN)
	return expr
}

func (p *Parser) parseArrayLiteral() *ast.ArrayLiteral {
	start := p.advance() // [
	elements := make([]ast.Expr, 0)
	p.skipNewlines()
	if !p.check(token.TOKEN_RBRACKET) {
		elements = append(elements, p.parseExpression())
		for p.match(token.TOKEN_COMMA) {
			p.skipNewlines()
			if p.check(token.TOKEN_RBRACKET) {
				break
			}
			elements = append(elements, p.parseExpression())
		}
	}
	p.skipNewlines()
	end := p.expect(token.TOKEN_RBRACKET)
	return &ast.ArrayLiteral{
		Elements: elements,
		Pos:      token.Span{Start: start.Span.Start, End: end.Span.End, File: start.Span.File},
	}
}

func (p *Parser) parseMapLiteral() *ast.MapLiteral {
	start := p.advance() // {
	keys := make([]ast.Expr, 0)
	values := make([]ast.Expr, 0)
	p.skipNewlines()
	if !p.check(token.TOKEN_RBRACE) {
		key := p.parseExpression()
		p.expect(token.TOKEN_COLON)
		value := p.parseExpression()
		keys = append(keys, key)
		values = append(values, value)
		for p.match(token.TOKEN_COMMA) {
			p.skipNewlines()
			if p.check(token.TOKEN_RBRACE) {
				break
			}
			key = p.parseExpression()
			p.expect(token.TOKEN_COLON)
			value = p.parseExpression()
			keys = append(keys, key)
			values = append(values, value)
		}
	}
	p.skipNewlines()
	end := p.expect(token.TOKEN_RBRACE)
	return &ast.MapLiteral{
		Keys: keys, Values: values,
		Pos: token.Span{Start: start.Span.Start, End: end.Span.End, File: start.Span.File},
	}
}

func (p *Parser) parseCallExpr(callee ast.Expr) *ast.CallExpr {
	p.advance() // (
	args := make([]ast.Expr, 0)
	p.skipNewlines()
	if !p.check(token.TOKEN_RPAREN) {
		args = append(args, p.parseExpression())
		for p.match(token.TOKEN_COMMA) {
			p.skipNewlines()
			args = append(args, p.parseExpression())
		}
	}
	end := p.expect(token.TOKEN_RPAREN)
	return &ast.CallExpr{
		Callee: callee, Args: args,
		Pos: token.Span{Start: callee.Span().Start, End: end.Span.End, File: callee.Span().File},
	}
}

func (p *Parser) parseIndexExpr(object ast.Expr) *ast.IndexExpr {
	p.advance() // [
	index := p.parseExpression()
	end := p.expect(token.TOKEN_RBRACKET)
	return &ast.IndexExpr{
		Object: object, Index: index,
		Pos: token.Span{Start: object.Span().Start, End: end.Span.End, File: object.Span().File},
	}
}

func (p *Parser) parseMemberExpr(object ast.Expr) *ast.MemberExpr {
	p.advance() // .
	member := p.expect(token.TOKEN_IDENT)
	return &ast.MemberExpr{
		Object: object, Member: member.Literal,
		Pos: token.Span{Start: object.Span().Start, End: member.Span.End, File: object.Span().File},
	}
}

func (p *Parser) parseTemplateLiteral() ast.Expr {
	tok := p.advance()
	raw := tok.Literal
	var parts []ast.Expr
	i := 0
	for i < len(raw) {
		dollarIdx := strings.Index(raw[i:], "${")
		if dollarIdx == -1 {
			parts = append(parts, &ast.StringLiteral{Value: raw[i:], Pos: tok.Span})
			break
		}
		if dollarIdx > 0 {
			parts = append(parts, &ast.StringLiteral{Value: raw[i : i+dollarIdx], Pos: tok.Span})
		}
		i += dollarIdx + 2
		braceDepth := 1
		exprStart := i
		for i < len(raw) && braceDepth > 0 {
			if raw[i] == '{' {
				braceDepth++
			} else if raw[i] == '}' {
				braceDepth--
			}
			if braceDepth > 0 {
				i++
			}
		}
		exprStr := raw[exprStart:i]
		i++ // skip closing }
		subProg, errs := ParseSource(exprStr, tok.Span.File)
		if errs.HasErrors() || len(subProg.Stmts) == 0 {
			parts = append(parts, &ast.StringLiteral{Value: "<error>", Pos: tok.Span})
		} else if es, ok := subProg.Stmts[0].(*ast.ExprStmt); ok {
			parts = append(parts, es.Expression)
		} else {
			parts = append(parts, &ast.StringLiteral{Value: "<expr>", Pos: tok.Span})
		}
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return &ast.TemplateLiteral{Parts: parts, Pos: tok.Span}
}

func ParseSource(source, filename string) (*ast.Program, *errors.ErrorList) {
	lexer := newInternalLexer(source, filename)
	tokens := lexer.Tokenize()
	allErrors := errors.NewErrorList()
	allErrors.Merge(lexer.Errors())

	p := New(tokens)
	program := p.Parse()
	allErrors.Merge(p.Errors())

	return program, allErrors
}