package ast

import (
	"strings"
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

var ps = token.Span{Start: token.Position{Line: 1, Column: 1}, End: token.Position{Line: 1, Column: 2}}

func TestPrintIntLiteral(t *testing.T) {
	p := NewPrinter()
	s := p.Print(&IntLiteral{Value: 42, Pos: ps})
	if strings.TrimSpace(s) != "42" {
		t.Errorf("got %q", s)
	}
}

func TestPrintLetStmt(t *testing.T) {
	p := NewPrinter()
	s := p.Print(&LetStmt{Name: "x", Value: &IntLiteral{Value: 10, Pos: ps}, Pos: ps})
	if !strings.Contains(s, "let x =") {
		t.Errorf("got %q", s)
	}
}

func TestPrintFnExpr(t *testing.T) {
	p := NewPrinter()
	s := p.Print(&FnExpr{
		Name:   "add",
		Params: []string{"a", "b"},
		Body: &BlockStmt{
			Stmts: []Stmt{
				&ReturnStmt{
					Value: &BinaryExpr{
						Op:    token.TOKEN_PLUS,
						Left:  &Identifier{Name: "a", Pos: ps},
						Right: &Identifier{Name: "b", Pos: ps},
						Pos:   ps,
					},
					Pos: ps,
				},
			},
			Pos: ps,
		},
		Pos: ps,
	})
	if !strings.Contains(s, "fn add(a, b)") {
		t.Errorf("got %q", s)
	}
	if !strings.Contains(s, "return") {
		t.Errorf("missing return in %q", s)
	}
}

func TestPrintProgram(t *testing.T) {
	p := NewPrinter()
	prog := &Program{
		Stmts: []Stmt{
			&LetStmt{Name: "x", Value: &IntLiteral{Value: 1, Pos: ps}, Pos: ps},
			&LetStmt{Name: "y", Value: &IntLiteral{Value: 2, Pos: ps}, Pos: ps},
		},
		Pos: ps,
	}
	s := p.Print(prog)
	if !strings.Contains(s, "let x =") || !strings.Contains(s, "let y =") {
		t.Errorf("got %q", s)
	}
}

func TestPrintArray(t *testing.T) {
	p := NewPrinter()
	s := p.Print(&ArrayLiteral{
		Elements: []Expr{
			&IntLiteral{Value: 1, Pos: ps},
			&IntLiteral{Value: 2, Pos: ps},
		},
		Pos: ps,
	})
	if !strings.Contains(s, "[") || !strings.Contains(s, "]") {
		t.Errorf("got %q", s)
	}
}

func TestPrintIfExpr(t *testing.T) {
	p := NewPrinter()
	s := p.Print(&IfExpr{
		Condition: &BoolLiteral{Value: true, Pos: ps},
		Then:      &BlockStmt{Stmts: []Stmt{}, Pos: ps},
		Pos:       ps,
	})
	if !strings.Contains(s, "if") {
		t.Errorf("got %q", s)
	}
}

func TestPrintWhile(t *testing.T) {
	p := NewPrinter()
	s := p.Print(&WhileStmt{
		Condition: &BoolLiteral{Value: true, Pos: ps},
		Body:      &BlockStmt{Stmts: []Stmt{}, Pos: ps},
		Pos:       ps,
	})
	if !strings.Contains(s, "while") {
		t.Errorf("got %q", s)
	}
}

func TestPrintFor(t *testing.T) {
	p := NewPrinter()
	s := p.Print(&ForStmt{
		Variable: "i",
		Iterable: &Identifier{Name: "arr", Pos: ps},
		Body:     &BlockStmt{Stmts: []Stmt{}, Pos: ps},
		Pos:      ps,
	})
	if !strings.Contains(s, "for i in") {
		t.Errorf("got %q", s)
	}
}