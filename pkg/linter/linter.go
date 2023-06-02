package linter

import (
	"fmt"

	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

type Issue struct {
	Span    token.Span
	Message string
	Rule    string
	Level   string // "warning" or "error"
}

type Linter struct {
	issues []Issue
}

func New() *Linter {
	return &Linter{}
}

func (l *Linter) Lint(program *ast.Program) []Issue {
	l.issues = nil
	l.checkUnusedVariables(program)
	l.checkUnreachableCode(program)
	l.checkEmptyBlocks(program)
	l.checkShadowing(program)
	return l.issues
}

func (l *Linter) addIssue(span token.Span, rule, level, msg string) {
	l.issues = append(l.issues, Issue{Span: span, Rule: rule, Level: level, Message: msg})
}

func (l *Linter) checkUnusedVariables(program *ast.Program) {
	defined := make(map[string]token.Span)
	used := make(map[string]bool)

	ast.Walk(program, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.LetStmt:
			defined[node.Name] = node.Pos
		case *ast.Identifier:
			used[node.Name] = true
		}
		return true
	})

	for name, span := range defined {
		if !used[name] {
			l.addIssue(span, "unused-var", "warning",
				fmt.Sprintf("variable '%s' is defined but never used", name))
		}
	}
}

func (l *Linter) checkUnreachableCode(program *ast.Program) {
	for _, stmt := range program.Stmts {
		l.checkBlockUnreachable(stmt)
	}
}

func (l *Linter) checkBlockUnreachable(stmt ast.Stmt) {
	block, ok := stmt.(*ast.BlockStmt)
	if !ok {
		if es, ok := stmt.(*ast.ExprStmt); ok {
			if fn, ok := es.Expression.(*ast.FnExpr); ok {
				l.checkStmtsUnreachable(fn.Body.Stmts)
			}
		}
		return
	}
	l.checkStmtsUnreachable(block.Stmts)
}

func (l *Linter) checkStmtsUnreachable(stmts []ast.Stmt) {
	for i, stmt := range stmts {
		if _, ok := stmt.(*ast.ReturnStmt); ok {
			if i < len(stmts)-1 {
				l.addIssue(stmts[i+1].Span(), "unreachable", "warning",
					"unreachable code after return statement")
			}
		}
		if es, ok := stmt.(*ast.ExprStmt); ok {
			if fn, ok := es.Expression.(*ast.FnExpr); ok {
				l.checkStmtsUnreachable(fn.Body.Stmts)
			}
			if ifExpr, ok := es.Expression.(*ast.IfExpr); ok {
				l.checkStmtsUnreachable(ifExpr.Then.Stmts)
			}
		}
		if ws, ok := stmt.(*ast.WhileStmt); ok {
			l.checkStmtsUnreachable(ws.Body.Stmts)
		}
		if fs, ok := stmt.(*ast.ForStmt); ok {
			l.checkStmtsUnreachable(fs.Body.Stmts)
		}
	}
}

func (l *Linter) checkEmptyBlocks(program *ast.Program) {
	ast.Walk(program, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.WhileStmt:
			if len(node.Body.Stmts) == 0 {
				l.addIssue(node.Pos, "empty-block", "warning", "empty while loop body")
			}
		case *ast.ForStmt:
			if len(node.Body.Stmts) == 0 {
				l.addIssue(node.Pos, "empty-block", "warning", "empty for loop body")
			}
		case *ast.FnExpr:
			if len(node.Body.Stmts) == 0 && node.Name != "" {
				l.addIssue(node.Pos, "empty-block", "warning",
					fmt.Sprintf("function '%s' has empty body", node.Name))
			}
		}
		return true
	})
}

func (l *Linter) checkShadowing(program *ast.Program) {
	scopes := []map[string]bool{make(map[string]bool)}

	ast.Walk(program, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FnExpr:
			scopes = append(scopes, make(map[string]bool))
			for _, p := range node.Params {
				scopes[len(scopes)-1][p] = true
			}
		case *ast.LetStmt:
			for i := len(scopes) - 2; i >= 0; i-- {
				if scopes[i][node.Name] {
					l.addIssue(node.Pos, "shadowing", "warning",
						fmt.Sprintf("variable '%s' shadows outer scope binding", node.Name))
					break
				}
			}
			scopes[len(scopes)-1][node.Name] = true
		}
		return true
	})
}