package optimizer

import (
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
)

func optimizeExpr(t *testing.T, input string) ast.Expr {
	t.Helper()
	prog, errs := parser.ParseSource(input, "test")
	if errs.HasErrors() {
		t.Fatalf("parse error: %s", errs.Format())
	}
	opt := New()
	result := opt.Optimize(prog)
	if len(result.Stmts) == 0 {
		t.Fatal("no statements after optimization")
	}
	exprStmt, ok := result.Stmts[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt, got %T", result.Stmts[0])
	}
	return exprStmt.Expression
}

func optimizeProg(t *testing.T, input string) *ast.Program {
	t.Helper()
	prog, errs := parser.ParseSource(input, "test")
	if errs.HasErrors() {
		t.Fatalf("parse error: %s", errs.Format())
	}
	opt := New()
	return opt.Optimize(prog)
}

// --- Constant Folding ---

func TestFoldIntAdd(t *testing.T) {
	expr := optimizeExpr(t, "2 + 3")
	lit, ok := expr.(*ast.IntLiteral)
	if !ok {
		t.Fatalf("expected IntLiteral, got %T", expr)
	}
	if lit.Value != 5 {
		t.Errorf("expected 5, got %d", lit.Value)
	}
}

func TestFoldIntSub(t *testing.T) {
	expr := optimizeExpr(t, "10 - 4")
	lit := expr.(*ast.IntLiteral)
	if lit.Value != 6 {
		t.Errorf("expected 6, got %d", lit.Value)
	}
}

func TestFoldIntMul(t *testing.T) {
	expr := optimizeExpr(t, "6 * 7")
	lit := expr.(*ast.IntLiteral)
	if lit.Value != 42 {
		t.Errorf("expected 42, got %d", lit.Value)
	}
}

func TestFoldIntDiv(t *testing.T) {
	expr := optimizeExpr(t, "20 / 4")
	lit := expr.(*ast.IntLiteral)
	if lit.Value != 5 {
		t.Errorf("expected 5, got %d", lit.Value)
	}
}

func TestFoldIntMod(t *testing.T) {
	expr := optimizeExpr(t, "17 % 5")
	lit := expr.(*ast.IntLiteral)
	if lit.Value != 2 {
		t.Errorf("expected 2, got %d", lit.Value)
	}
}

func TestFoldFloatAdd(t *testing.T) {
	expr := optimizeExpr(t, "1.5 + 2.5")
	lit, ok := expr.(*ast.FloatLiteral)
	if !ok {
		t.Fatalf("expected FloatLiteral, got %T", expr)
	}
	if lit.Value != 4.0 {
		t.Errorf("expected 4.0, got %f", lit.Value)
	}
}

func TestFoldMixedNumericAdd(t *testing.T) {
	expr := optimizeExpr(t, "1 + 2.5")
	lit, ok := expr.(*ast.FloatLiteral)
	if !ok {
		t.Fatalf("expected FloatLiteral, got %T", expr)
	}
	if lit.Value != 3.5 {
		t.Errorf("expected 3.5, got %f", lit.Value)
	}
}

func TestFoldStringConcat(t *testing.T) {
	expr := optimizeExpr(t, `"hello" + " world"`)
	lit, ok := expr.(*ast.StringLiteral)
	if !ok {
		t.Fatalf("expected StringLiteral, got %T", expr)
	}
	if lit.Value != "hello world" {
		t.Errorf("expected 'hello world', got %q", lit.Value)
	}
}

func TestFoldNeg(t *testing.T) {
	expr := optimizeExpr(t, "-42")
	lit, ok := expr.(*ast.IntLiteral)
	if !ok {
		t.Fatalf("expected IntLiteral, got %T", expr)
	}
	if lit.Value != -42 {
		t.Errorf("expected -42, got %d", lit.Value)
	}
}

func TestFoldNotTrue(t *testing.T) {
	expr := optimizeExpr(t, "not true")
	lit, ok := expr.(*ast.BoolLiteral)
	if !ok {
		t.Fatalf("expected BoolLiteral, got %T", expr)
	}
	if lit.Value != false {
		t.Error("expected false")
	}
}

func TestFoldNotFalse(t *testing.T) {
	expr := optimizeExpr(t, "not false")
	lit := expr.(*ast.BoolLiteral)
	if !lit.Value {
		t.Error("expected true")
	}
}

func TestFoldIntComparison(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"1 == 1", true},
		{"1 != 2", true},
		{"1 < 2", true},
		{"2 > 1", true},
		{"1 <= 1", true},
		{"3 >= 2", true},
		{"5 == 3", false},
	}
	for _, tt := range tests {
		expr := optimizeExpr(t, tt.input)
		lit, ok := expr.(*ast.BoolLiteral)
		if !ok {
			t.Errorf("input %q: expected BoolLiteral, got %T", tt.input, expr)
			continue
		}
		if lit.Value != tt.expected {
			t.Errorf("input %q: expected %t, got %t", tt.input, tt.expected, lit.Value)
		}
	}
}

func TestFoldBoolAnd(t *testing.T) {
	expr := optimizeExpr(t, "true and false")
	lit := expr.(*ast.BoolLiteral)
	if lit.Value {
		t.Error("expected false")
	}
}

func TestFoldBoolOr(t *testing.T) {
	expr := optimizeExpr(t, "false or true")
	lit := expr.(*ast.BoolLiteral)
	if !lit.Value {
		t.Error("expected true")
	}
}

func TestFoldDivByZeroNotFolded(t *testing.T) {
	expr := optimizeExpr(t, "10 / 0")
	_, ok := expr.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("expected BinaryExpr (not folded), got %T", expr)
	}
}

func TestFoldNestedArithmetic(t *testing.T) {
	expr := optimizeExpr(t, "2 + 3 * 4")
	lit, ok := expr.(*ast.IntLiteral)
	if !ok {
		t.Fatalf("expected IntLiteral, got %T", expr)
	}
	if lit.Value != 14 {
		t.Errorf("expected 14, got %d", lit.Value)
	}
}

// --- Strength Reduction ---

func TestStrengthMulByZero(t *testing.T) {
	expr := optimizeExpr(t, "x * 0")
	lit, ok := expr.(*ast.IntLiteral)
	if !ok {
		t.Fatalf("expected IntLiteral, got %T", expr)
	}
	if lit.Value != 0 {
		t.Errorf("expected 0, got %d", lit.Value)
	}
}

func TestStrengthMulByOne(t *testing.T) {
	expr := optimizeExpr(t, "x * 1")
	id, ok := expr.(*ast.Identifier)
	if !ok {
		t.Fatalf("expected Identifier, got %T", expr)
	}
	if id.Name != "x" {
		t.Errorf("expected 'x', got %q", id.Name)
	}
}

func TestStrengthMulByTwo(t *testing.T) {
	expr := optimizeExpr(t, "x * 2")
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("expected BinaryExpr (x+x), got %T", expr)
	}
	if bin.Op.String() != "PLUS" {
		t.Errorf("expected PLUS, got %s", bin.Op)
	}
}

func TestStrengthAddZero(t *testing.T) {
	expr := optimizeExpr(t, "x + 0")
	id, ok := expr.(*ast.Identifier)
	if !ok {
		t.Fatalf("expected Identifier, got %T", expr)
	}
	if id.Name != "x" {
		t.Errorf("expected 'x', got %q", id.Name)
	}
}

func TestStrengthSubZero(t *testing.T) {
	expr := optimizeExpr(t, "x - 0")
	id, ok := expr.(*ast.Identifier)
	if !ok {
		t.Fatalf("expected Identifier, got %T", expr)
	}
	if id.Name != "x" {
		t.Errorf("expected 'x', got %q", id.Name)
	}
}

func TestStrengthDivByOne(t *testing.T) {
	expr := optimizeExpr(t, "x / 1")
	if _, ok := expr.(*ast.Identifier); !ok {
		t.Fatalf("expected Identifier, got %T", expr)
	}
}

func TestStrengthPowerZero(t *testing.T) {
	expr := optimizeExpr(t, "x ** 0")
	lit := expr.(*ast.IntLiteral)
	if lit.Value != 1 {
		t.Errorf("expected 1, got %d", lit.Value)
	}
}

func TestStrengthPowerOne(t *testing.T) {
	expr := optimizeExpr(t, "x ** 1")
	if _, ok := expr.(*ast.Identifier); !ok {
		t.Fatalf("expected Identifier, got %T", expr)
	}
}

func TestStrengthPowerTwo(t *testing.T) {
	expr := optimizeExpr(t, "x ** 2")
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("expected BinaryExpr (x*x), got %T", expr)
	}
	if bin.Op.String() != "STAR" {
		t.Errorf("expected STAR, got %s", bin.Op)
	}
}

// --- Dead Code Elimination ---

func TestDeadWhileFalse(t *testing.T) {
	prog := optimizeProg(t, "while false { print(1) }")
	if len(prog.Stmts) != 0 {
		t.Errorf("expected 0 statements, got %d", len(prog.Stmts))
	}
}

// --- Bool Simplification ---

func TestDoubleNegation(t *testing.T) {
	expr := optimizeExpr(t, "not not x")
	id, ok := expr.(*ast.Identifier)
	if !ok {
		t.Fatalf("expected Identifier, got %T", expr)
	}
	if id.Name != "x" {
		t.Errorf("expected 'x', got %q", id.Name)
	}
}

func TestDoubleMinus(t *testing.T) {
	expr := optimizeExpr(t, "- -x")
	if _, ok := expr.(*ast.Identifier); !ok {
		t.Fatalf("expected Identifier, got %T", expr)
	}
}

// --- Stats ---

func TestOptimizerStats(t *testing.T) {
	prog, _ := parser.ParseSource("2 + 3\nx * 0\nnot not y", "test")
	opt := New()
	opt.Optimize(prog)
	stats := opt.Stats()
	if stats.TotalOptimizations == 0 {
		t.Error("expected some optimizations")
	}
}

func TestOptimizerNoChange(t *testing.T) {
	prog, _ := parser.ParseSource("x + y", "test")
	opt := New()
	result := opt.Optimize(prog)
	if len(result.Stmts) != 1 {
		t.Errorf("expected 1 statement, got %d", len(result.Stmts))
	}
}

func TestOptimizeFunctionBody(t *testing.T) {
	prog := optimizeProg(t, "fn f() { return 2 + 3 }")
	exprStmt := prog.Stmts[0].(*ast.ExprStmt)
	fnExpr := exprStmt.Expression.(*ast.FnExpr)
	retStmt := fnExpr.Body.Stmts[0].(*ast.ReturnStmt)
	lit, ok := retStmt.Value.(*ast.IntLiteral)
	if !ok {
		t.Fatalf("expected folded IntLiteral in return, got %T", retStmt.Value)
	}
	if lit.Value != 5 {
		t.Errorf("expected 5, got %d", lit.Value)
	}
}

func TestOptimizeLetValue(t *testing.T) {
	prog := optimizeProg(t, "let x = 10 * 20")
	letStmt := prog.Stmts[0].(*ast.LetStmt)
	lit, ok := letStmt.Value.(*ast.IntLiteral)
	if !ok {
		t.Fatalf("expected IntLiteral, got %T", letStmt.Value)
	}
	if lit.Value != 200 {
		t.Errorf("expected 200, got %d", lit.Value)
	}
}