package optimizer

import (
	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

type StrengthReducePass struct{}

func (p *StrengthReducePass) Name() PassName { return PassStrengthReduce }

func (p *StrengthReducePass) OptimizeStmt(stmt ast.Stmt) (ast.Stmt, bool) {
	return stmt, false
}

func (p *StrengthReducePass) OptimizeExpr(expr ast.Expr) (ast.Expr, bool) {
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok {
		return expr, false
	}

	leftInt, leftIsInt := bin.Left.(*ast.IntLiteral)
	rightInt, rightIsInt := bin.Right.(*ast.IntLiteral)

	switch bin.Op {
	case token.TOKEN_STAR:
		if rightIsInt && rightInt.Value == 0 {
			return &ast.IntLiteral{Value: 0, Pos: bin.Pos}, true
		}
		if leftIsInt && leftInt.Value == 0 {
			return &ast.IntLiteral{Value: 0, Pos: bin.Pos}, true
		}
		if rightIsInt && rightInt.Value == 1 {
			return bin.Left, true
		}
		if leftIsInt && leftInt.Value == 1 {
			return bin.Right, true
		}
		if rightIsInt && rightInt.Value == 2 {
			return &ast.BinaryExpr{
				Op: token.TOKEN_PLUS, Left: bin.Left, Right: bin.Left, Pos: bin.Pos,
			}, true
		}

	case token.TOKEN_PLUS:
		if rightIsInt && rightInt.Value == 0 {
			return bin.Left, true
		}
		if leftIsInt && leftInt.Value == 0 {
			return bin.Right, true
		}

	case token.TOKEN_MINUS:
		if rightIsInt && rightInt.Value == 0 {
			return bin.Left, true
		}

	case token.TOKEN_SLASH:
		if rightIsInt && rightInt.Value == 1 {
			return bin.Left, true
		}

	case token.TOKEN_POWER:
		if rightIsInt && rightInt.Value == 0 {
			return &ast.IntLiteral{Value: 1, Pos: bin.Pos}, true
		}
		if rightIsInt && rightInt.Value == 1 {
			return bin.Left, true
		}
		if rightIsInt && rightInt.Value == 2 {
			return &ast.BinaryExpr{
				Op: token.TOKEN_STAR, Left: bin.Left, Right: bin.Left, Pos: bin.Pos,
			}, true
		}
	}

	return expr, false
}