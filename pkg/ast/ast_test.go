package ast

import (
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

var testSpan = token.Span{
	Start: token.Position{Line: 1, Column: 1},
	End:   token.Position{Line: 1, Column: 5},
}

func TestIntLiteralString(t *testing.T) {
	n := &IntLiteral{Value: 42, Pos: testSpan}
	if n.String() != "42" {
		t.Errorf("got %q", n.String())
	}
	if n.Span() != testSpan {
		t.Error("span mismatch")
	}
}

func TestFloatLiteralString(t *testing.T) {
	n := &FloatLiteral{Value: 3.14, Pos: testSpan}
	if n.String() != "3.14" {
		t.Errorf("got %q", n.String())
	}
}

func TestBoolLiteralString(t *testing.T) {
	n := &BoolLiteral{Value: true, Pos: testSpan}
	if n.String() != "true" {
		t.Errorf("got %q", n.String())
	}
}

func TestStringLiteralString(t *testing.T) {
	n := &StringLiteral{Value: "hello", Pos: testSpan}
	if n.String() != `"hello"` {
		t.Errorf("got %q", n.String())
	}
}

func TestNilLiteralString(t *testing.T) {
	n := &NilLiteral{Pos: testSpan}
	if n.String() != "nil" {
		t.Errorf("got %q", n.String())
	}
}

func TestIdentifierString(t *testing.T) {
	n := &Identifier{Name: "foo", Pos: testSpan}
	if n.String() != "foo" {
		t.Errorf("got %q", n.String())
	}
}

func TestBinaryExprString(t *testing.T) {
	n := &BinaryExpr{
		Op:    token.TOKEN_PLUS,
		Left:  &IntLiteral{Value: 1, Pos: testSpan},
		Right: &IntLiteral{Value: 2, Pos: testSpan},
		Pos:   testSpan,
	}
	s := n.String()
	if s != "(1 PLUS 2)" {
		t.Errorf("got %q", s)
	}
}

func TestUnaryExprString(t *testing.T) {
	n := &UnaryExpr{
		Op:      token.TOKEN_MINUS,
		Operand: &IntLiteral{Value: 5, Pos: testSpan},
		Pos:     testSpan,
	}
	s := n.String()
	if s != "(MINUS 5)" {
		t.Errorf("got %q", s)
	}
}

func TestCallExprString(t *testing.T) {
	n := &CallExpr{
		Callee: &Identifier{Name: "add", Pos: testSpan},
		Args: []Expr{
			&IntLiteral{Value: 1, Pos: testSpan},
			&IntLiteral{Value: 2, Pos: testSpan},
		},
		Pos: testSpan,
	}
	s := n.String()
	if s != "add(1, 2)" {
		t.Errorf("got %q", s)
	}
}

func TestArrayLiteralString(t *testing.T) {
	n := &ArrayLiteral{
		Elements: []Expr{
			&IntLiteral{Value: 1, Pos: testSpan},
			&IntLiteral{Value: 2, Pos: testSpan},
		},
		Pos: testSpan,
	}
	if n.String() != "[1, 2]" {
		t.Errorf("got %q", n.String())
	}
}

func TestMapLiteralString(t *testing.T) {
	n := &MapLiteral{
		Keys:   []Expr{&StringLiteral{Value: "a", Pos: testSpan}},
		Values: []Expr{&IntLiteral{Value: 1, Pos: testSpan}},
		Pos:    testSpan,
	}
	s := n.String()
	if s != `{"a": 1}` {
		t.Errorf("got %q", s)
	}
}

func TestLetStmtString(t *testing.T) {
	n := &LetStmt{
		Name:  "x",
		Value: &IntLiteral{Value: 42, Pos: testSpan},
		Pos:   testSpan,
	}
	if n.String() != "let x = 42" {
		t.Errorf("got %q", n.String())
	}
}

func TestReturnStmtString(t *testing.T) {
	n := &ReturnStmt{Value: &IntLiteral{Value: 1, Pos: testSpan}, Pos: testSpan}
	if n.String() != "return 1" {
		t.Errorf("got %q", n.String())
	}
	n2 := &ReturnStmt{Pos: testSpan}
	if n2.String() != "return" {
		t.Errorf("got %q", n2.String())
	}
}

func TestBreakContinueString(t *testing.T) {
	if (&BreakStmt{Pos: testSpan}).String() != "break" {
		t.Error("break")
	}
	if (&ContinueStmt{Pos: testSpan}).String() != "continue" {
		t.Error("continue")
	}
}

func TestBlockStmtString(t *testing.T) {
	n := &BlockStmt{
		Stmts: []Stmt{
			&ExprStmt{Expression: &IntLiteral{Value: 1, Pos: testSpan}, Pos: testSpan},
			&ExprStmt{Expression: &IntLiteral{Value: 2, Pos: testSpan}, Pos: testSpan},
		},
		Pos: testSpan,
	}
	s := n.String()
	if s != "{ 1; 2 }" {
		t.Errorf("got %q", s)
	}
}

func TestProgramString(t *testing.T) {
	p := &Program{
		Stmts: []Stmt{
			&ExprStmt{Expression: &IntLiteral{Value: 1, Pos: testSpan}, Pos: testSpan},
		},
		Pos: testSpan,
	}
	if p.String() != "1" {
		t.Errorf("got %q", p.String())
	}
}

func TestWalk(t *testing.T) {
	prog := &Program{
		Stmts: []Stmt{
			&LetStmt{
				Name: "x",
				Value: &BinaryExpr{
					Op:    token.TOKEN_PLUS,
					Left:  &IntLiteral{Value: 1, Pos: testSpan},
					Right: &IntLiteral{Value: 2, Pos: testSpan},
					Pos:   testSpan,
				},
				Pos: testSpan,
			},
		},
		Pos: testSpan,
	}
	count := 0
	Walk(prog, func(n Node) bool {
		count++
		return true
	})
	if count != 5 {
		t.Errorf("walk count = %d, want 5 (program, let, binary, int, int)", count)
	}
}

func TestWalkStopsOnFalse(t *testing.T) {
	prog := &Program{
		Stmts: []Stmt{
			&LetStmt{
				Name:  "x",
				Value: &IntLiteral{Value: 1, Pos: testSpan},
				Pos:   testSpan,
			},
		},
		Pos: testSpan,
	}
	count := 0
	Walk(prog, func(n Node) bool {
		count++
		return false
	})
	if count != 1 {
		t.Errorf("walk count = %d, want 1 (stopped at root)", count)
	}
}

func TestCountNodes(t *testing.T) {
	prog := &Program{
		Stmts: []Stmt{
			&ExprStmt{
				Expression: &CallExpr{
					Callee: &Identifier{Name: "f", Pos: testSpan},
					Args:   []Expr{&IntLiteral{Value: 1, Pos: testSpan}},
					Pos:    testSpan,
				},
				Pos: testSpan,
			},
		},
		Pos: testSpan,
	}
	c := CountNodes(prog)
	if c < 4 {
		t.Errorf("count = %d, expected >= 4", c)
	}
}

func TestWalkAllNodeTypes(t *testing.T) {
	body := &BlockStmt{
		Stmts: []Stmt{
			&ReturnStmt{Value: &IntLiteral{Value: 1, Pos: testSpan}, Pos: testSpan},
		},
		Pos: testSpan,
	}
	prog := &Program{
		Stmts: []Stmt{
			&WhileStmt{
				Condition: &BoolLiteral{Value: true, Pos: testSpan},
				Body:      body,
				Pos:       testSpan,
			},
			&ForStmt{
				Variable: "i",
				Iterable: &ArrayLiteral{Elements: []Expr{}, Pos: testSpan},
				Body:     body,
				Pos:      testSpan,
			},
			&ExprStmt{
				Expression: &IfExpr{
					Condition: &BoolLiteral{Value: true, Pos: testSpan},
					Then:      body,
					Pos:       testSpan,
				},
				Pos: testSpan,
			},
			&ExprStmt{
				Expression: &FnExpr{
					Name: "f", Params: []string{"a"},
					Body: body, Pos: testSpan,
				},
				Pos: testSpan,
			},
			&ExprStmt{
				Expression: &AssignExpr{
					Target: &Identifier{Name: "x", Pos: testSpan},
					Op:     token.TOKEN_ASSIGN,
					Value:  &IntLiteral{Value: 1, Pos: testSpan},
					Pos:    testSpan,
				},
				Pos: testSpan,
			},
			&ExprStmt{
				Expression: &IndexExpr{
					Object: &Identifier{Name: "a", Pos: testSpan},
					Index:  &IntLiteral{Value: 0, Pos: testSpan},
					Pos:    testSpan,
				},
				Pos: testSpan,
			},
			&ExprStmt{
				Expression: &MemberExpr{
					Object: &Identifier{Name: "o", Pos: testSpan},
					Member: "x",
					Pos:    testSpan,
				},
				Pos: testSpan,
			},
			&ExprStmt{
				Expression: &MapLiteral{
					Keys:   []Expr{&StringLiteral{Value: "k", Pos: testSpan}},
					Values: []Expr{&IntLiteral{Value: 1, Pos: testSpan}},
					Pos:    testSpan,
				},
				Pos: testSpan,
			},
		},
		Pos: testSpan,
	}
	count := CountNodes(prog)
	if count < 20 {
		t.Errorf("expected >= 20 nodes, got %d", count)
	}
}