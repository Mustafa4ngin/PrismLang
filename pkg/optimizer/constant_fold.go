package optimizer

import (
	"math"

	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

type ConstantFoldPass struct{}

func (p *ConstantFoldPass) Name() PassName { return PassConstantFold }

func (p *ConstantFoldPass) OptimizeStmt(stmt ast.Stmt) (ast.Stmt, bool) {
	return stmt, false
}

func (p *ConstantFoldPass) OptimizeExpr(expr ast.Expr) (ast.Expr, bool) {
	switch e := expr.(type) {
	case *ast.BinaryExpr:
		return p.foldBinary(e)
	case *ast.UnaryExpr:
		return p.foldUnary(e)
	}
	return expr, false
}

func (p *ConstantFoldPass) foldBinary(expr *ast.BinaryExpr) (ast.Expr, bool) {
	leftInt, leftIsInt := expr.Left.(*ast.IntLiteral)
	rightInt, rightIsInt := expr.Right.(*ast.IntLiteral)
	leftFloat, leftIsFloat := expr.Left.(*ast.FloatLiteral)
	rightFloat, rightIsFloat := expr.Right.(*ast.FloatLiteral)
	leftStr, leftIsStr := expr.Left.(*ast.StringLiteral)
	rightStr, rightIsStr := expr.Right.(*ast.StringLiteral)
	leftBool, leftIsBool := expr.Left.(*ast.BoolLiteral)
	rightBool, rightIsBool := expr.Right.(*ast.BoolLiteral)

	if leftIsInt && rightIsInt {
		result, ok := p.foldIntOp(leftInt.Value, rightInt.Value, expr.Op)
		if ok {
			return &ast.IntLiteral{Value: result, Pos: expr.Pos}, true
		}
		boolResult, ok := p.foldIntCmp(leftInt.Value, rightInt.Value, expr.Op)
		if ok {
			return &ast.BoolLiteral{Value: boolResult, Pos: expr.Pos}, true
		}
	}

	if (leftIsFloat || leftIsInt) && (rightIsFloat || rightIsInt) {
		lv := floatValue(leftInt, leftFloat, leftIsInt)
		rv := floatValue(rightInt, rightFloat, rightIsInt)
		if leftIsFloat || rightIsFloat {
			result, ok := p.foldFloatOp(lv, rv, expr.Op)
			if ok {
				return &ast.FloatLiteral{Value: result, Pos: expr.Pos}, true
			}
		}
		boolResult, ok := p.foldFloatCmp(lv, rv, expr.Op)
		if ok {
			return &ast.BoolLiteral{Value: boolResult, Pos: expr.Pos}, true
		}
	}

	if leftIsStr && rightIsStr && expr.Op == token.TOKEN_PLUS {
		return &ast.StringLiteral{Value: leftStr.Value + rightStr.Value, Pos: expr.Pos}, true
	}

	if leftIsBool && rightIsBool {
		switch expr.Op {
		case token.TOKEN_AND:
			return &ast.BoolLiteral{Value: leftBool.Value && rightBool.Value, Pos: expr.Pos}, true
		case token.TOKEN_OR:
			return &ast.BoolLiteral{Value: leftBool.Value || rightBool.Value, Pos: expr.Pos}, true
		case token.TOKEN_EQ:
			return &ast.BoolLiteral{Value: leftBool.Value == rightBool.Value, Pos: expr.Pos}, true
		case token.TOKEN_NEQ:
			return &ast.BoolLiteral{Value: leftBool.Value != rightBool.Value, Pos: expr.Pos}, true
		}
	}

	return expr, false
}

func (p *ConstantFoldPass) foldIntOp(a, b int64, op token.TokenType) (int64, bool) {
	switch op {
	case token.TOKEN_PLUS:
		return a + b, true
	case token.TOKEN_MINUS:
		return a - b, true
	case token.TOKEN_STAR:
		return a * b, true
	case token.TOKEN_SLASH:
		if b == 0 {
			return 0, false
		}
		return a / b, true
	case token.TOKEN_PERCENT:
		if b == 0 {
			return 0, false
		}
		return a % b, true
	default:
		return 0, false
	}
}

func (p *ConstantFoldPass) foldIntCmp(a, b int64, op token.TokenType) (bool, bool) {
	switch op {
	case token.TOKEN_EQ:
		return a == b, true
	case token.TOKEN_NEQ:
		return a != b, true
	case token.TOKEN_LT:
		return a < b, true
	case token.TOKEN_GT:
		return a > b, true
	case token.TOKEN_LTE:
		return a <= b, true
	case token.TOKEN_GTE:
		return a >= b, true
	default:
		return false, false
	}
}

func (p *ConstantFoldPass) foldFloatOp(a, b float64, op token.TokenType) (float64, bool) {
	switch op {
	case token.TOKEN_PLUS:
		return a + b, true
	case token.TOKEN_MINUS:
		return a - b, true
	case token.TOKEN_STAR:
		return a * b, true
	case token.TOKEN_SLASH:
		if b == 0 {
			return 0, false
		}
		return a / b, true
	case token.TOKEN_POWER:
		return math.Pow(a, b), true
	default:
		return 0, false
	}
}

func (p *ConstantFoldPass) foldFloatCmp(a, b float64, op token.TokenType) (bool, bool) {
	switch op {
	case token.TOKEN_EQ:
		return a == b, true
	case token.TOKEN_NEQ:
		return a != b, true
	case token.TOKEN_LT:
		return a < b, true
	case token.TOKEN_GT:
		return a > b, true
	case token.TOKEN_LTE:
		return a <= b, true
	case token.TOKEN_GTE:
		return a >= b, true
	default:
		return false, false
	}
}

func (p *ConstantFoldPass) foldUnary(expr *ast.UnaryExpr) (ast.Expr, bool) {
	switch expr.Op {
	case token.TOKEN_MINUS:
		if intLit, ok := expr.Operand.(*ast.IntLiteral); ok {
			return &ast.IntLiteral{Value: -intLit.Value, Pos: expr.Pos}, true
		}
		if floatLit, ok := expr.Operand.(*ast.FloatLiteral); ok {
			return &ast.FloatLiteral{Value: -floatLit.Value, Pos: expr.Pos}, true
		}
	case token.TOKEN_NOT:
		if boolLit, ok := expr.Operand.(*ast.BoolLiteral); ok {
			return &ast.BoolLiteral{Value: !boolLit.Value, Pos: expr.Pos}, true
		}
	}
	return expr, false
}

func floatValue(intLit *ast.IntLiteral, floatLit *ast.FloatLiteral, isInt bool) float64 {
	if isInt {
		return float64(intLit.Value)
	}
	return floatLit.Value
}