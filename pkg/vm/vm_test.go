package vm

import (
	"strings"
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/compiler"
	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
)

func runSource(t *testing.T, input string) (Value, *VM) {
	t.Helper()
	prog, errs := parser.ParseSource(input, "test")
	if errs.HasErrors() {
		t.Fatalf("parse error: %s", errs.Format())
	}
	c := compiler.NewCompiler()
	fn := c.Compile(prog)
	if c.Errors().HasErrors() {
		t.Fatalf("compile error: %s", c.Errors().Format())
	}
	v := New()
	result, err := v.Run(fn)
	if err != nil {
		t.Fatalf("runtime error: %s", err)
	}
	return result, v
}

func expectInt(t *testing.T, input string, expected int64) {
	t.Helper()
	result, _ := runSource(t, input)
	if result.Type != ValInt || result.AsInt() != expected {
		t.Errorf("input %q: expected %d, got %s", input, expected, result)
	}
}

func expectFloat(t *testing.T, input string, expected float64) {
	t.Helper()
	result, _ := runSource(t, input)
	if result.Type != ValFloat || result.AsFloat() != expected {
		t.Errorf("input %q: expected %g, got %s", input, expected, result)
	}
}

func expectBool(t *testing.T, input string, expected bool) {
	t.Helper()
	result, _ := runSource(t, input)
	if result.Type != ValBool || result.AsBool() != expected {
		t.Errorf("input %q: expected %t, got %s", input, expected, result)
	}
}

func expectString(t *testing.T, input string, expected string) {
	t.Helper()
	result, _ := runSource(t, input)
	if result.Type != ValString || result.AsString() != expected {
		t.Errorf("input %q: expected %q, got %s", input, expected, result)
	}
}

func expectOutput(t *testing.T, input string, expected []string) {
	t.Helper()
	_, v := runSource(t, input)
	if len(v.Output()) != len(expected) {
		t.Fatalf("input %q: expected %d lines, got %d: %v", input, len(expected), len(v.Output()), v.Output())
	}
	for i, exp := range expected {
		if v.Output()[i] != exp {
			t.Errorf("output[%d]: expected %q, got %q", i, exp, v.Output()[i])
		}
	}
}

// --- Literal tests ---

func TestVMIntLiteral(t *testing.T)    { expectOutput(t, "print(42)", []string{"42"}) }
func TestVMFloatLiteral(t *testing.T)  { expectOutput(t, "print(3.14)", []string{"3.14"}) }
func TestVMStringLiteral(t *testing.T) { expectOutput(t, `print("hello")`, []string{"hello"}) }
func TestVMBoolTrue(t *testing.T)      { expectOutput(t, "print(true)", []string{"true"}) }
func TestVMBoolFalse(t *testing.T)     { expectOutput(t, "print(false)", []string{"false"}) }
func TestVMNil(t *testing.T)           { expectOutput(t, "print(nil)", []string{"nil"}) }

// --- Arithmetic tests ---

func TestVMAdd(t *testing.T)    { expectOutput(t, "print(1 + 2)", []string{"3"}) }
func TestVMSub(t *testing.T)    { expectOutput(t, "print(10 - 3)", []string{"7"}) }
func TestVMMul(t *testing.T)    { expectOutput(t, "print(6 * 7)", []string{"42"}) }
func TestVMDiv(t *testing.T)    { expectOutput(t, "print(20 / 4)", []string{"5"}) }
func TestVMMod(t *testing.T)    { expectOutput(t, "print(17 % 5)", []string{"2"}) }
func TestVMNeg(t *testing.T)    { expectOutput(t, "print(-42)", []string{"-42"}) }

func TestVMStringConcat(t *testing.T) {
	expectOutput(t, `print("hello" + " " + "world")`, []string{"hello world"})
}

// --- Comparison tests ---

func TestVMEq(t *testing.T)  { expectOutput(t, "print(1 == 1)", []string{"true"}) }
func TestVMNeq(t *testing.T) { expectOutput(t, "print(1 != 2)", []string{"true"}) }
func TestVMLt(t *testing.T)  { expectOutput(t, "print(1 < 2)", []string{"true"}) }
func TestVMGte(t *testing.T) { expectOutput(t, "print(5 >= 5)", []string{"true"}) }

// --- Variable tests ---

func TestVMLetAndUse(t *testing.T) {
	expectOutput(t, "let x = 10\nprint(x + 5)", []string{"15"})
}

func TestVMAssignment(t *testing.T) {
	expectOutput(t, "let x = 1\nx = 42\nprint(x)", []string{"42"})
}

// --- Function tests ---

func TestVMFunctionCall(t *testing.T) {
	expectOutput(t, "fn add(a, b) { return a + b }\nprint(add(3, 4))", []string{"7"})
}

func TestVMRecursion(t *testing.T) {
	expectOutput(t, `
fn factorial(n) {
  if n <= 1 { return 1 }
  return n * factorial(n - 1)
}
print(factorial(5))
`, []string{"120"})
}

func TestVMFibonacci(t *testing.T) {
	expectOutput(t, `
fn fib(n) {
  if n <= 1 { return n }
  return fib(n - 1) + fib(n - 2)
}
print(fib(10))
`, []string{"55"})
}

// --- Control flow tests ---

func TestVMIfTrue(t *testing.T) {
	expectOutput(t, `
fn f() {
  if true { return 1 }
  return 2
}
print(f())
`, []string{"1"})
}

func TestVMIfFalse(t *testing.T) {
	expectOutput(t, `
fn f() {
  if false { return 1 }
  return 2
}
print(f())
`, []string{"2"})
}

func TestVMWhileLoop(t *testing.T) {
	expectOutput(t, `
fn f() {
  let sum = 0
  let i = 1
  while i <= 10 {
    sum = sum + i
    i = i + 1
  }
  return sum
}
print(f())
`, []string{"55"})
}

// --- Array tests ---

func TestVMArrayLiteral(t *testing.T) {
	expectOutput(t, "print([1, 2, 3])", []string{"[1, 2, 3]"})
}

func TestVMArrayIndex(t *testing.T) {
	expectOutput(t, "let a = [10, 20, 30]\nprint(a[1])", []string{"20"})
}

func TestVMArrayNegativeIndex(t *testing.T) {
	expectOutput(t, "let a = [10, 20, 30]\nprint(a[-1])", []string{"30"})
}

// --- Map tests ---

func TestVMMapLiteral(t *testing.T) {
	expectOutput(t, `print({"a": 1})`, []string{"{a: 1}"})
}

func TestVMMapIndex(t *testing.T) {
	expectOutput(t, "let m = {\"x\": 42}\nprint(m[\"x\"])", []string{"42"})
}

// --- Builtin tests ---

func TestVMPrint(t *testing.T) {
	expectOutput(t, `print("hello")`, []string{"hello"})
}

func TestVMLen(t *testing.T) {
	expectOutput(t, "print(len([1,2,3]))", []string{"3"})
}

func TestVMType(t *testing.T) {
	expectOutput(t, "print(type(42))", []string{"int"})
}

func TestVMRange(t *testing.T) {
	expectOutput(t, "print(len(range(5)))", []string{"5"})
}

func TestVMAbs(t *testing.T) {
	expectOutput(t, "print(abs(-42))", []string{"42"})
}

func TestVMContains(t *testing.T) {
	expectOutput(t, "print(contains([1,2,3], 2))", []string{"true"})
}

func TestVMSort(t *testing.T) {
	expectOutput(t, "print(sort([3, 1, 2]))", []string{"[1, 2, 3]"})
}

func TestVMReverse(t *testing.T) {
	expectOutput(t, "print(reverse([1, 2, 3]))", []string{"[3, 2, 1]"})
}

// --- Value type tests ---

func TestValueTruthy(t *testing.T) {
	tests := []struct {
		val    Value
		expect bool
	}{
		{NilValue, false},
		{BoolVal(true), true},
		{BoolVal(false), false},
		{IntVal(0), false},
		{IntVal(1), true},
		{StringVal(""), false},
		{StringVal("a"), true},
	}
	for _, tt := range tests {
		if tt.val.IsTruthy() != tt.expect {
			t.Errorf("value %s: expected truthy=%t", tt.val, tt.expect)
		}
	}
}

func TestValueEquals(t *testing.T) {
	if !IntVal(42).Equals(IntVal(42)) {
		t.Error("42 == 42")
	}
	if IntVal(1).Equals(IntVal(2)) {
		t.Error("1 != 2")
	}
	if !StringVal("a").Equals(StringVal("a")) {
		t.Error("'a' == 'a'")
	}
	if !NilValue.Equals(NilValue) {
		t.Error("nil == nil")
	}
}

func TestValueString(t *testing.T) {
	if IntVal(42).String() != "42" {
		t.Error("int string")
	}
	if StringVal("hi").String() != "hi" {
		t.Error("string string")
	}
	if NilValue.String() != "nil" {
		t.Error("nil string")
	}
}

func TestOrderedMap(t *testing.T) {
	m := NewOrderedMap()
	m.Set(StringVal("a"), IntVal(1))
	m.Set(StringVal("b"), IntVal(2))

	v, ok := m.Get(StringVal("a"))
	if !ok || v.AsInt() != 1 {
		t.Error("expected a=1")
	}

	if m.Len() != 2 {
		t.Errorf("expected len 2, got %d", m.Len())
	}

	m.Set(StringVal("a"), IntVal(10))
	v, _ = m.Get(StringVal("a"))
	if v.AsInt() != 10 {
		t.Error("expected a=10 after update")
	}

	if !m.Contains(StringVal("b")) {
		t.Error("expected contains b")
	}

	m.Delete(StringVal("a"))
	if m.Len() != 1 {
		t.Error("expected len 1 after delete")
	}
}

func TestVMComplexProgram(t *testing.T) {
	_, v := runSource(t, `
fn sum(arr) {
  let total = 0
  let i = 0
  while i < len(arr) {
    total = total + arr[i]
    i = i + 1
  }
  return total
}
let data = [1, 2, 3, 4, 5]
let result = sum(data)
print(result)
`)
	if len(v.Output()) != 1 || v.Output()[0] != "15" {
		t.Errorf("expected output '15', got %v", v.Output())
	}
}

func TestVMNestedFunctionCall(t *testing.T) {
	expectOutput(t, `
fn outer(x) {
  fn inner(y) {
    return y * 2
  }
  return inner(x) + 1
}
print(outer(5))
`, []string{"11"})
}

func TestVMMultipleReturns(t *testing.T) {
	expectOutput(t, `
fn classify(n) {
  if n > 0 { return "positive" }
  if n < 0 { return "negative" }
  return "zero"
}
print(classify(5))
print(classify(-3))
print(classify(0))
`, []string{"positive", "negative", "zero"})
}

func TestVMDivByZero(t *testing.T) {
	expectOutput(t, "print(10 / 0)", []string{"nil"})
}

func TestVMMultiplePrint(t *testing.T) {
	expectOutput(t, "print(1)\nprint(2)\nprint(3)", []string{"1", "2", "3"})
}

func TestVMCompoundAssign(t *testing.T) {
	expectOutput(t, "let x = 10\nx += 5\nprint(x)", []string{"15"})
}

// --- Stack trace and profiling tests ---

func runSourceExpectError(t *testing.T, input string) error {
	t.Helper()
	prog, errs := parser.ParseSource(input, "test")
	if errs.HasErrors() {
		t.Fatalf("parse error: %s", errs.Format())
	}
	c := compiler.NewCompiler()
	fn := c.Compile(prog)
	if c.Errors().HasErrors() {
		t.Fatalf("compile error: %s", c.Errors().Format())
	}
	v := New()
	_, err := v.Run(fn)
	return err
}

func TestVMStackTrace(t *testing.T) {
	// Call a non-callable value (an integer) from inside a function
	// so the stack trace includes at least one frame.
	src := `
fn foo() {
  let x = 42
  x()
}
foo()
`
	err := runSourceExpectError(t, src)
	if err == nil {
		t.Fatal("expected a runtime error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "cannot call value of type") {
		t.Errorf("expected 'cannot call value of type' in error, got: %s", msg)
	}
	if !strings.Contains(msg, "Stack trace:") {
		t.Errorf("expected 'Stack trace:' in error, got: %s", msg)
	}
	if !strings.Contains(msg, "at ") {
		t.Errorf("expected 'at ' frame entry in stack trace, got: %s", msg)
	}
}

func TestVMInstructionProfile(t *testing.T) {
	prog, errs := parser.ParseSource("let x = 1 + 2\nprint(x)", "test")
	if errs.HasErrors() {
		t.Fatalf("parse error: %s", errs.Format())
	}
	c := compiler.NewCompiler()
	fn := c.Compile(prog)
	if c.Errors().HasErrors() {
		t.Fatalf("compile error: %s", c.Errors().Format())
	}

	v := New()
	v.EnableProfiling()
	_, err := v.Run(fn)
	if err != nil {
		t.Fatalf("runtime error: %s", err)
	}

	p := v.Profile()
	if p == nil {
		t.Fatal("expected non-nil profile after EnableProfiling")
	}
	if p.TotalOps == 0 {
		t.Error("expected TotalOps > 0")
	}
	// OpConstant must have been used (for the literals 1 and 2)
	if p.OpCounts[compiler.OpConstant] == 0 {
		t.Error("expected OpConstant count > 0")
	}
	// OpAdd must have been used for 1 + 2
	if p.OpCounts[compiler.OpAdd] == 0 {
		t.Error("expected OpAdd count > 0")
	}
	// String() should produce readable output
	s := p.String()
	if !strings.Contains(s, "Total instructions:") {
		t.Errorf("expected 'Total instructions:' in profile string, got: %s", s)
	}
}