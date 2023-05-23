package optimizer

import (
	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

type StringFoldPass struct{}

func (p *StringFoldPass) Name() PassName { return PassConstantFold }

func (p *StringFoldPass) OptimizeStmt(stmt ast.Stmt) (ast.Stmt, bool) {
	return stmt, false
}

func (p *StringFoldPass) OptimizeExpr(expr ast.Expr) (ast.Expr, bool) {
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok || bin.Op != token.TOKEN_PLUS {
		return expr, false
	}

	leftStr, leftIsStr := bin.Left.(*ast.StringLiteral)
	rightStr, rightIsStr := bin.Right.(*ast.StringLiteral)

	if leftIsStr && rightIsStr {
		return &ast.StringLiteral{
			Value: leftStr.Value + rightStr.Value,
			Pos:   bin.Pos,
		}, true
	}

	if leftIsStr && leftStr.Value == "" {
		return bin.Right, true
	}
	if rightIsStr && rightStr.Value == "" {
		return bin.Left, true
	}

	return expr, false
}

type AlgebraicSimplifyPass struct{}

func (p *AlgebraicSimplifyPass) Name() PassName { return PassStrengthReduce }

func (p *AlgebraicSimplifyPass) OptimizeStmt(stmt ast.Stmt) (ast.Stmt, bool) {
	return stmt, false
}

func (p *AlgebraicSimplifyPass) OptimizeExpr(expr ast.Expr) (ast.Expr, bool) {
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok {
		return expr, false
	}

	switch bin.Op {
	case token.TOKEN_MINUS:
		if isSameIdentifier(bin.Left, bin.Right) {
			return &ast.IntLiteral{Value: 0, Pos: bin.Pos}, true
		}
	case token.TOKEN_SLASH:
		if isSameIdentifier(bin.Left, bin.Right) {
			return &ast.IntLiteral{Value: 1, Pos: bin.Pos}, true
		}
	case token.TOKEN_AND:
		if boolLit, ok := bin.Left.(*ast.BoolLiteral); ok {
			if !boolLit.Value {
				return &ast.BoolLiteral{Value: false, Pos: bin.Pos}, true
			}
			return bin.Right, true
		}
	case token.TOKEN_OR:
		if boolLit, ok := bin.Left.(*ast.BoolLiteral); ok {
			if boolLit.Value {
				return &ast.BoolLiteral{Value: true, Pos: bin.Pos}, true
			}
			return bin.Right, true
		}
	}

	return expr, false
}

func isSameIdentifier(a, b ast.Expr) bool {
	idA, okA := a.(*ast.Identifier)
	idB, okB := b.(*ast.Identifier)
	return okA && okB && idA.Name == idB.Name
}