package optimizer

import (
	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
)

type PassName string

const (
	PassConstantFold     PassName = "constant_fold"
	PassDeadCode         PassName = "dead_code"
	PassStrengthReduce   PassName = "strength_reduce"
	PassBoolSimplify     PassName = "bool_simplify"
)

type Stats struct {
	ConstantsFolded   int
	DeadCodeRemoved   int
	StrengthReduced   int
	BoolsSimplified   int
	TotalOptimizations int
}

type Optimizer struct {
	passes []Pass
	stats  Stats
}

type Pass interface {
	Name() PassName
	OptimizeExpr(expr ast.Expr) (ast.Expr, bool)
	OptimizeStmt(stmt ast.Stmt) (ast.Stmt, bool)
}

func New() *Optimizer {
	return &Optimizer{
		passes: []Pass{
			&ConstantFoldPass{},
			&StringFoldPass{},
			&StrengthReducePass{},
			&AlgebraicSimplifyPass{},
			&BoolSimplifyPass{},
			&DeadCodePass{},
		},
	}
}

func NewWithPasses(passes ...Pass) *Optimizer {
	return &Optimizer{passes: passes}
}

func (o *Optimizer) Stats() Stats {
	return o.stats
}

func (o *Optimizer) Optimize(program *ast.Program) *ast.Program {
	optimized := make([]ast.Stmt, 0, len(program.Stmts))
	for _, stmt := range program.Stmts {
		result := o.optimizeStmt(stmt)
		if result != nil {
			optimized = append(optimized, result)
		}
	}
	o.stats.TotalOptimizations = o.stats.ConstantsFolded + o.stats.DeadCodeRemoved +
		o.stats.StrengthReduced + o.stats.BoolsSimplified
	return &ast.Program{Stmts: optimized, Pos: program.Pos}
}

func (o *Optimizer) optimizeStmt(stmt ast.Stmt) ast.Stmt {
	for _, pass := range o.passes {
		newStmt, changed := pass.OptimizeStmt(stmt)
		if changed {
			stmt = newStmt
			if stmt == nil {
				o.stats.DeadCodeRemoved++
				return nil
			}
		}
	}

	switch s := stmt.(type) {
	case *ast.ExprStmt:
		s.Expression = o.optimizeExpr(s.Expression)
		return s
	case *ast.LetStmt:
		s.Value = o.optimizeExpr(s.Value)
		return s
	case *ast.ReturnStmt:
		if s.Value != nil {
			s.Value = o.optimizeExpr(s.Value)
		}
		return s
	case *ast.WhileStmt:
		s.Condition = o.optimizeExpr(s.Condition)
		s.Body = o.optimizeBlock(s.Body)
		return s
	case *ast.ForStmt:
		s.Iterable = o.optimizeExpr(s.Iterable)
		s.Body = o.optimizeBlock(s.Body)
		return s
	case *ast.BlockStmt:
		return o.optimizeBlock(s)
	default:
		return stmt
	}
}

func (o *Optimizer) optimizeExpr(expr ast.Expr) ast.Expr {
	switch e := expr.(type) {
	case *ast.BinaryExpr:
		e.Left = o.optimizeExpr(e.Left)
		e.Right = o.optimizeExpr(e.Right)
		expr = e
	case *ast.UnaryExpr:
		e.Operand = o.optimizeExpr(e.Operand)
		expr = e
	case *ast.CallExpr:
		e.Callee = o.optimizeExpr(e.Callee)
		for i, arg := range e.Args {
			e.Args[i] = o.optimizeExpr(arg)
		}
		return e
	case *ast.IndexExpr:
		e.Object = o.optimizeExpr(e.Object)
		e.Index = o.optimizeExpr(e.Index)
		return e
	case *ast.ArrayLiteral:
		for i, elem := range e.Elements {
			e.Elements[i] = o.optimizeExpr(elem)
		}
		return e
	case *ast.MapLiteral:
		for i := range e.Keys {
			e.Keys[i] = o.optimizeExpr(e.Keys[i])
			e.Values[i] = o.optimizeExpr(e.Values[i])
		}
		return e
	case *ast.IfExpr:
		e.Condition = o.optimizeExpr(e.Condition)
		e.Then = o.optimizeBlock(e.Then)
		if e.Else != nil {
			if block, ok := e.Else.(*ast.BlockStmt); ok {
				e.Else = o.optimizeBlock(block)
			}
		}
		return e
	case *ast.FnExpr:
		e.Body = o.optimizeBlock(e.Body)
		return e
	case *ast.AssignExpr:
		e.Value = o.optimizeExpr(e.Value)
		return e
	}

	for _, pass := range o.passes {
		newExpr, changed := pass.OptimizeExpr(expr)
		if changed {
			switch pass.Name() {
			case PassConstantFold:
				o.stats.ConstantsFolded++
			case PassStrengthReduce:
				o.stats.StrengthReduced++
			case PassBoolSimplify:
				o.stats.BoolsSimplified++
			}
			expr = newExpr
		}
	}

	return expr
}

func (o *Optimizer) optimizeBlock(block *ast.BlockStmt) *ast.BlockStmt {
	optimized := make([]ast.Stmt, 0, len(block.Stmts))
	for _, stmt := range block.Stmts {
		result := o.optimizeStmt(stmt)
		if result != nil {
			optimized = append(optimized, result)
		}
	}
	return &ast.BlockStmt{Stmts: optimized, Pos: block.Pos}
}