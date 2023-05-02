package optimizer

import (
	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
)

type DeadCodePass struct{}

func (p *DeadCodePass) Name() PassName { return PassDeadCode }

func (p *DeadCodePass) OptimizeExpr(expr ast.Expr) (ast.Expr, bool) {
	ifExpr, ok := expr.(*ast.IfExpr)
	if !ok {
		return expr, false
	}

	cond, isBool := ifExpr.Condition.(*ast.BoolLiteral)
	if !isBool {
		return expr, false
	}

	if cond.Value {
		if len(ifExpr.Then.Stmts) == 1 {
			if es, ok := ifExpr.Then.Stmts[0].(*ast.ExprStmt); ok {
				return es.Expression, true
			}
		}
	} else if ifExpr.Else != nil {
		if block, ok := ifExpr.Else.(*ast.BlockStmt); ok {
			if len(block.Stmts) == 1 {
				if es, ok := block.Stmts[0].(*ast.ExprStmt); ok {
					return es.Expression, true
				}
			}
		}
	}

	return expr, false
}

func (p *DeadCodePass) OptimizeStmt(stmt ast.Stmt) (ast.Stmt, bool) {
	whileStmt, ok := stmt.(*ast.WhileStmt)
	if !ok {
		return stmt, false
	}

	cond, isBool := whileStmt.Condition.(*ast.BoolLiteral)
	if isBool && !cond.Value {
		return nil, true
	}

	return stmt, false
}

type BoolSimplifyPass struct{}

func (p *BoolSimplifyPass) Name() PassName { return PassBoolSimplify }

func (p *BoolSimplifyPass) OptimizeStmt(stmt ast.Stmt) (ast.Stmt, bool) {
	return stmt, false
}

func (p *BoolSimplifyPass) OptimizeExpr(expr ast.Expr) (ast.Expr, bool) {
	unary, ok := expr.(*ast.UnaryExpr)
	if !ok {
		return expr, false
	}

	inner, isUnary := unary.Operand.(*ast.UnaryExpr)
	if !isUnary {
		return expr, false
	}

	if unary.Op == inner.Op {
		return inner.Operand, true
	}

	return expr, false
}