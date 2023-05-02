package parser

import (
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
)

func parseOK(t *testing.T, input string) *ast.Program {
	t.Helper()
	prog, errs := ParseSource(input, "test")
	if errs.HasErrors() {
		t.Fatalf("parse errors: %s", errs.Format())
	}
	return prog
}

func parseExpr(t *testing.T, input string) ast.Expr {
	t.Helper()
	prog := parseOK(t, input)
	if len(prog.Stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(prog.Stmts))
	}
	exprStmt, ok := prog.Stmts[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("expected ExprStmt, got %T", prog.Stmts[0])
	}
	return exprStmt.Expression
}

func TestParseIntLiteral(t *testing.T) {
	expr := parseExpr(t, "42")
	lit, ok := expr.(*ast.IntLiteral)
	if !ok {
		t.Fatalf("expected IntLiteral, got %T", expr)
	}
	if lit.Value != 42 {
		t.Errorf("expected 42, got %d", lit.Value)
	}
}

func TestParseHexLiteral(t *testing.T) {
	expr := parseExpr(t, "0xFF")
	lit := expr.(*ast.IntLiteral)
	if lit.Value != 255 {
		t.Errorf("expected 255, got %d", lit.Value)
	}
}

func TestParseBinaryLiteral(t *testing.T) {
	expr := parseExpr(t, "0b1010")
	lit := expr.(*ast.IntLiteral)
	if lit.Value != 10 {
		t.Errorf("expected 10, got %d", lit.Value)
	}
}

func TestParseOctalLiteral(t *testing.T) {
	expr := parseExpr(t, "0o77")
	lit := expr.(*ast.IntLiteral)
	if lit.Value != 63 {
		t.Errorf("expected 63, got %d", lit.Value)
	}
}

func TestParseFloatLiteral(t *testing.T) {
	expr := parseExpr(t, "3.14")
	lit, ok := expr.(*ast.FloatLiteral)
	if !ok {
		t.Fatalf("expected FloatLiteral, got %T", expr)
	}
	if lit.Value != 3.14 {
		t.Errorf("expected 3.14, got %f", lit.Value)
	}
}

func TestParseStringLiteral(t *testing.T) {
	expr := parseExpr(t, `"hello"`)
	lit, ok := expr.(*ast.StringLiteral)
	if !ok {
		t.Fatalf("expected StringLiteral, got %T", expr)
	}
	if lit.Value != "hello" {
		t.Errorf("expected 'hello', got %q", lit.Value)
	}
}

func TestParseBoolLiterals(t *testing.T) {
	e1 := parseExpr(t, "true")
	if b, ok := e1.(*ast.BoolLiteral); !ok || !b.Value {
		t.Error("expected true")
	}
	e2 := parseExpr(t, "false")
	if b, ok := e2.(*ast.BoolLiteral); !ok || b.Value {
		t.Error("expected false")
	}
}

func TestParseNilLiteral(t *testing.T) {
	expr := parseExpr(t, "nil")
	if _, ok := expr.(*ast.NilLiteral); !ok {
		t.Fatalf("expected NilLiteral, got %T", expr)
	}
}

func TestParseIdentifier(t *testing.T) {
	expr := parseExpr(t, "foo")
	id, ok := expr.(*ast.Identifier)
	if !ok {
		t.Fatalf("expected Identifier, got %T", expr)
	}
	if id.Name != "foo" {
		t.Errorf("expected 'foo', got %q", id.Name)
	}
}

func TestParseBinaryArithmetic(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"1 + 2", "(1 PLUS 2)"},
		{"3 - 4", "(3 MINUS 4)"},
		{"5 * 6", "(5 STAR 6)"},
		{"8 / 4", "(8 SLASH 4)"},
		{"10 % 3", "(10 PERCENT 3)"},
	}
	for _, tt := range tests {
		expr := parseExpr(t, tt.input)
		if expr.String() != tt.expected {
			t.Errorf("input %q: expected %q, got %q", tt.input, tt.expected, expr.String())
		}
	}
}

func TestParsePrecedence(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"1 + 2 * 3", "(1 PLUS (2 STAR 3))"},
		{"1 * 2 + 3", "((1 STAR 2) PLUS 3)"},
		{"2 ** 3 ** 2", "(2 POWER (3 POWER 2))"},
	}
	for _, tt := range tests {
		expr := parseExpr(t, tt.input)
		if expr.String() != tt.expected {
			t.Errorf("input %q:\n  expected: %s\n  got:      %s", tt.input, tt.expected, expr.String())
		}
	}
}

func TestParseUnaryMinus(t *testing.T) {
	expr := parseExpr(t, "-42")
	unary, ok := expr.(*ast.UnaryExpr)
	if !ok {
		t.Fatalf("expected UnaryExpr, got %T", expr)
	}
	if unary.Operand.(*ast.IntLiteral).Value != 42 {
		t.Error("expected operand 42")
	}
}

func TestParseUnaryNot(t *testing.T) {
	expr := parseExpr(t, "not true")
	unary, ok := expr.(*ast.UnaryExpr)
	if !ok {
		t.Fatalf("expected UnaryExpr, got %T", expr)
	}
	if _, ok := unary.Operand.(*ast.BoolLiteral); !ok {
		t.Error("expected BoolLiteral operand")
	}
}

func TestParseComparisons(t *testing.T) {
	tests := []string{"a == b", "a != b", "a < b", "a > b", "a <= b", "a >= b"}
	for _, input := range tests {
		expr := parseExpr(t, input)
		if _, ok := expr.(*ast.BinaryExpr); !ok {
			t.Errorf("input %q: expected BinaryExpr, got %T", input, expr)
		}
	}
}

func TestParseLogical(t *testing.T) {
	expr := parseExpr(t, "a and b or c")
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("expected BinaryExpr, got %T", expr)
	}
	if _, ok := bin.Left.(*ast.BinaryExpr); !ok {
		t.Error("expected left to be BinaryExpr (a and b)")
	}
}

func TestParseGroupedExpr(t *testing.T) {
	expr := parseExpr(t, "(1 + 2) * 3")
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("expected BinaryExpr, got %T", expr)
	}
	left, ok := bin.Left.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("expected grouped BinaryExpr, got %T", bin.Left)
	}
	if left.Left.(*ast.IntLiteral).Value != 1 {
		t.Error("expected left of group to be 1")
	}
}

func TestParseLetStatement(t *testing.T) {
	prog := parseOK(t, "let x = 42")
	if len(prog.Stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(prog.Stmts))
	}
	letStmt, ok := prog.Stmts[0].(*ast.LetStmt)
	if !ok {
		t.Fatalf("expected LetStmt, got %T", prog.Stmts[0])
	}
	if letStmt.Name != "x" {
		t.Errorf("expected name 'x', got %q", letStmt.Name)
	}
}

func TestParseLetWithExpression(t *testing.T) {
	prog := parseOK(t, "let result = 1 + 2 * 3")
	letStmt := prog.Stmts[0].(*ast.LetStmt)
	if letStmt.Name != "result" {
		t.Errorf("expected name 'result', got %q", letStmt.Name)
	}
}

func TestParseFunctionDefinition(t *testing.T) {
	prog := parseOK(t, `fn add(a, b) { return a + b }`)
	if len(prog.Stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(prog.Stmts))
	}
	exprStmt := prog.Stmts[0].(*ast.ExprStmt)
	fnExpr, ok := exprStmt.Expression.(*ast.FnExpr)
	if !ok {
		t.Fatalf("expected FnExpr, got %T", exprStmt.Expression)
	}
	if fnExpr.Name != "add" {
		t.Errorf("expected name 'add', got %q", fnExpr.Name)
	}
	if len(fnExpr.Params) != 2 {
		t.Errorf("expected 2 params, got %d", len(fnExpr.Params))
	}
}

func TestParseFunctionNoParams(t *testing.T) {
	prog := parseOK(t, `fn greet() { return "hello" }`)
	exprStmt := prog.Stmts[0].(*ast.ExprStmt)
	fnExpr := exprStmt.Expression.(*ast.FnExpr)
	if len(fnExpr.Params) != 0 {
		t.Errorf("expected 0 params, got %d", len(fnExpr.Params))
	}
}

func TestParseAnonymousFunction(t *testing.T) {
	expr := parseExpr(t, `fn(x) { return x * 2 }`)
	fnExpr, ok := expr.(*ast.FnExpr)
	if !ok {
		t.Fatalf("expected FnExpr, got %T", expr)
	}
	if fnExpr.Name != "" {
		t.Errorf("expected empty name, got %q", fnExpr.Name)
	}
}

func TestParseReturnStatement(t *testing.T) {
	prog := parseOK(t, `fn f() { return 42 }`)
	exprStmt := prog.Stmts[0].(*ast.ExprStmt)
	fnExpr := exprStmt.Expression.(*ast.FnExpr)
	retStmt, ok := fnExpr.Body.Stmts[0].(*ast.ReturnStmt)
	if !ok {
		t.Fatalf("expected ReturnStmt, got %T", fnExpr.Body.Stmts[0])
	}
	if retStmt.Value == nil {
		t.Error("expected return value")
	}
}

func TestParseReturnNoValue(t *testing.T) {
	prog := parseOK(t, `fn f() { return }`)
	exprStmt := prog.Stmts[0].(*ast.ExprStmt)
	fnExpr := exprStmt.Expression.(*ast.FnExpr)
	retStmt := fnExpr.Body.Stmts[0].(*ast.ReturnStmt)
	if retStmt.Value != nil {
		t.Error("expected nil return value")
	}
}

func TestParseIfExpr(t *testing.T) {
	expr := parseExpr(t, `if x > 0 { 1 }`)
	ifExpr, ok := expr.(*ast.IfExpr)
	if !ok {
		t.Fatalf("expected IfExpr, got %T", expr)
	}
	if ifExpr.Else != nil {
		t.Error("expected no else branch")
	}
}

func TestParseIfElse(t *testing.T) {
	expr := parseExpr(t, `if x > 0 { 1 } else { 2 }`)
	ifExpr := expr.(*ast.IfExpr)
	if ifExpr.Else == nil {
		t.Error("expected else branch")
	}
}

func TestParseIfElseIf(t *testing.T) {
	expr := parseExpr(t, `if x > 0 { 1 } else if x < 0 { -1 } else { 0 }`)
	ifExpr := expr.(*ast.IfExpr)
	elseIf, ok := ifExpr.Else.(*ast.IfExpr)
	if !ok {
		t.Fatalf("expected else-if IfExpr, got %T", ifExpr.Else)
	}
	if elseIf.Else == nil {
		t.Error("expected final else branch")
	}
}

func TestParseWhileLoop(t *testing.T) {
	prog := parseOK(t, `while x > 0 { x = x - 1 }`)
	whileStmt, ok := prog.Stmts[0].(*ast.WhileStmt)
	if !ok {
		t.Fatalf("expected WhileStmt, got %T", prog.Stmts[0])
	}
	if len(whileStmt.Body.Stmts) != 1 {
		t.Errorf("expected 1 body stmt, got %d", len(whileStmt.Body.Stmts))
	}
}

func TestParseForLoop(t *testing.T) {
	prog := parseOK(t, `for item in items { print(item) }`)
	forStmt, ok := prog.Stmts[0].(*ast.ForStmt)
	if !ok {
		t.Fatalf("expected ForStmt, got %T", prog.Stmts[0])
	}
	if forStmt.Variable != "item" {
		t.Errorf("expected variable 'item', got %q", forStmt.Variable)
	}
}

func TestParseBreakInLoop(t *testing.T) {
	prog := parseOK(t, `while true { break }`)
	whileStmt := prog.Stmts[0].(*ast.WhileStmt)
	if _, ok := whileStmt.Body.Stmts[0].(*ast.BreakStmt); !ok {
		t.Fatalf("expected BreakStmt, got %T", whileStmt.Body.Stmts[0])
	}
}

func TestParseContinueInLoop(t *testing.T) {
	prog := parseOK(t, `while true { continue }`)
	whileStmt := prog.Stmts[0].(*ast.WhileStmt)
	if _, ok := whileStmt.Body.Stmts[0].(*ast.ContinueStmt); !ok {
		t.Fatalf("expected ContinueStmt, got %T", whileStmt.Body.Stmts[0])
	}
}

func TestParseBreakOutsideLoop(t *testing.T) {
	_, errs := ParseSource("break", "test")
	if !errs.HasErrors() {
		t.Error("expected error for break outside loop")
	}
}

func TestParseContinueOutsideLoop(t *testing.T) {
	_, errs := ParseSource("continue", "test")
	if !errs.HasErrors() {
		t.Error("expected error for continue outside loop")
	}
}

func TestParseCallExpr(t *testing.T) {
	expr := parseExpr(t, "foo(1, 2, 3)")
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		t.Fatalf("expected CallExpr, got %T", expr)
	}
	if len(call.Args) != 3 {
		t.Errorf("expected 3 args, got %d", len(call.Args))
	}
}

func TestParseCallNoArgs(t *testing.T) {
	expr := parseExpr(t, "foo()")
	call := expr.(*ast.CallExpr)
	if len(call.Args) != 0 {
		t.Errorf("expected 0 args, got %d", len(call.Args))
	}
}

func TestParseChainedCalls(t *testing.T) {
	expr := parseExpr(t, "a()()")
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		t.Fatalf("expected CallExpr, got %T", expr)
	}
	inner, ok := call.Callee.(*ast.CallExpr)
	if !ok {
		t.Fatalf("expected inner CallExpr, got %T", call.Callee)
	}
	if _, ok := inner.Callee.(*ast.Identifier); !ok {
		t.Fatalf("expected Identifier, got %T", inner.Callee)
	}
}

func TestParseIndexExpr(t *testing.T) {
	expr := parseExpr(t, "arr[0]")
	idx, ok := expr.(*ast.IndexExpr)
	if !ok {
		t.Fatalf("expected IndexExpr, got %T", expr)
	}
	if idx.Object.(*ast.Identifier).Name != "arr" {
		t.Error("expected object 'arr'")
	}
}

func TestParseMemberExpr(t *testing.T) {
	expr := parseExpr(t, "obj.field")
	mem, ok := expr.(*ast.MemberExpr)
	if !ok {
		t.Fatalf("expected MemberExpr, got %T", expr)
	}
	if mem.Member != "field" {
		t.Errorf("expected member 'field', got %q", mem.Member)
	}
}

func TestParseArrayLiteral(t *testing.T) {
	expr := parseExpr(t, "[1, 2, 3]")
	arr, ok := expr.(*ast.ArrayLiteral)
	if !ok {
		t.Fatalf("expected ArrayLiteral, got %T", expr)
	}
	if len(arr.Elements) != 3 {
		t.Errorf("expected 3 elements, got %d", len(arr.Elements))
	}
}

func TestParseEmptyArray(t *testing.T) {
	expr := parseExpr(t, "[]")
	arr := expr.(*ast.ArrayLiteral)
	if len(arr.Elements) != 0 {
		t.Errorf("expected 0 elements, got %d", len(arr.Elements))
	}
}

func TestParseTrailingCommaArray(t *testing.T) {
	expr := parseExpr(t, "[1, 2, 3,]")
	arr := expr.(*ast.ArrayLiteral)
	if len(arr.Elements) != 3 {
		t.Errorf("expected 3 elements, got %d", len(arr.Elements))
	}
}

func TestParseMapLiteral(t *testing.T) {
	expr := parseExpr(t, `{"a": 1, "b": 2}`)
	m, ok := expr.(*ast.MapLiteral)
	if !ok {
		t.Fatalf("expected MapLiteral, got %T", expr)
	}
	if len(m.Keys) != 2 {
		t.Errorf("expected 2 pairs, got %d", len(m.Keys))
	}
}

func TestParseAssignment(t *testing.T) {
	expr := parseExpr(t, "x = 42")
	assign, ok := expr.(*ast.AssignExpr)
	if !ok {
		t.Fatalf("expected AssignExpr, got %T", expr)
	}
	if assign.Target.(*ast.Identifier).Name != "x" {
		t.Error("expected target 'x'")
	}
}

func TestParseCompoundAssignment(t *testing.T) {
	tests := []string{"x += 1", "x -= 2", "x *= 3", "x /= 4"}
	for _, input := range tests {
		expr := parseExpr(t, input)
		if _, ok := expr.(*ast.AssignExpr); !ok {
			t.Errorf("input %q: expected AssignExpr, got %T", input, expr)
		}
	}
}

func TestParseMultipleStatements(t *testing.T) {
	prog := parseOK(t, "let x = 1\nlet y = 2\nlet z = x + y")
	if len(prog.Stmts) != 3 {
		t.Fatalf("expected 3 statements, got %d", len(prog.Stmts))
	}
}

func TestParseComplexProgram(t *testing.T) {
	input := `
let items = [10, 20, 30]
fn sum(arr) {
  let total = 0
  for item in arr {
    total = total + item
  }
  return total
}
let result = sum(items)
`
	prog := parseOK(t, input)
	if len(prog.Stmts) != 3 {
		t.Fatalf("expected 3 statements, got %d", len(prog.Stmts))
	}
}

func TestParseNestedFunctions(t *testing.T) {
	input := `
fn outer(x) {
  fn inner(y) {
    return x + y
  }
  return inner(10)
}
`
	prog := parseOK(t, input)
	if len(prog.Stmts) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(prog.Stmts))
	}
}

func TestParseChainedMemberAccess(t *testing.T) {
	expr := parseExpr(t, "a.b.c")
	mem := expr.(*ast.MemberExpr)
	if mem.Member != "c" {
		t.Errorf("expected member 'c', got %q", mem.Member)
	}
	inner := mem.Object.(*ast.MemberExpr)
	if inner.Member != "b" {
		t.Errorf("expected member 'b', got %q", inner.Member)
	}
}

func TestASTWalk(t *testing.T) {
	prog := parseOK(t, "let x = 1 + 2")
	count := ast.CountNodes(prog)
	if count < 4 {
		t.Errorf("expected at least 4 nodes, got %d", count)
	}
}

func TestParserErrorRecovery(t *testing.T) {
	_, errs := ParseSource("let = 42", "test")
	if !errs.HasErrors() {
		t.Error("expected parse error")
	}
}

func TestParsePowerRightAssociative(t *testing.T) {
	expr := parseExpr(t, "2 ** 3 ** 2")
	bin := expr.(*ast.BinaryExpr)
	right, ok := bin.Right.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("expected right-associative: right should be BinaryExpr")
	}
	if right.Left.(*ast.IntLiteral).Value != 3 {
		t.Error("expected 3 ** 2 on the right")
	}
}