package typechecker

import (
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
)

func checkSource(t *testing.T, input string) *Checker {
	t.Helper()
	prog, parseErrs := parser.ParseSource(input, "test")
	if parseErrs.HasErrors() {
		t.Fatalf("parse error: %s", parseErrs.Format())
	}
	c := NewChecker()
	c.Check(prog)
	return c
}

func expectNoErrors(t *testing.T, input string) {
	t.Helper()
	c := checkSource(t, input)
	if c.Errors().HasErrors() {
		t.Errorf("unexpected errors:\n%s", c.Errors().Format())
	}
}

func expectError(t *testing.T, input string) {
	t.Helper()
	c := checkSource(t, input)
	if !c.Errors().HasErrors() {
		t.Error("expected type error, got none")
	}
}

func TestTypeIntLiteral(t *testing.T)    { expectNoErrors(t, "42") }
func TestTypeFloatLiteral(t *testing.T)  { expectNoErrors(t, "3.14") }
func TestTypeBoolLiteral(t *testing.T)   { expectNoErrors(t, "true") }
func TestTypeStringLiteral(t *testing.T) { expectNoErrors(t, `"hello"`) }
func TestTypeNilLiteral(t *testing.T)    { expectNoErrors(t, "nil") }

func TestTypeAddInts(t *testing.T)     { expectNoErrors(t, "1 + 2") }
func TestTypeAddFloats(t *testing.T)   { expectNoErrors(t, "1.0 + 2.0") }
func TestTypeAddMixed(t *testing.T)    { expectNoErrors(t, "1 + 2.0") }
func TestTypeAddStrings(t *testing.T)  { expectNoErrors(t, `"a" + "b"`) }
func TestTypeSubtract(t *testing.T)    { expectNoErrors(t, "10 - 5") }
func TestTypeMultiply(t *testing.T)    { expectNoErrors(t, "3 * 4") }
func TestTypeDivide(t *testing.T)      { expectNoErrors(t, "10 / 2") }
func TestTypeModulo(t *testing.T)      { expectNoErrors(t, "10 % 3") }
func TestTypePower(t *testing.T)       { expectNoErrors(t, "2 ** 10") }

func TestTypeAddBoolError(t *testing.T) {
	expectError(t, "true + false")
}

func TestTypeSubBoolError(t *testing.T) {
	expectError(t, "true - 1")
}

func TestTypeComparisons(t *testing.T) {
	tests := []string{"1 == 2", "1 != 2", "1 < 2", "1 > 2", "1 <= 2", "1 >= 2"}
	for _, test := range tests {
		expectNoErrors(t, test)
	}
}

func TestTypeLogical(t *testing.T) {
	expectNoErrors(t, "true and false")
	expectNoErrors(t, "true or false")
}

func TestTypeUnaryMinus(t *testing.T) {
	expectNoErrors(t, "-42")
}

func TestTypeUnaryNot(t *testing.T) {
	expectNoErrors(t, "not true")
}

func TestTypeUnaryMinusBoolError(t *testing.T) {
	expectError(t, "-true")
}

func TestTypeLetDeclaration(t *testing.T) {
	expectNoErrors(t, "let x = 42")
}

func TestTypeLetAndUse(t *testing.T) {
	expectNoErrors(t, "let x = 42\nx + 1")
}

func TestTypeUndefinedVariable(t *testing.T) {
	expectError(t, "x + 1")
}

func TestTypeFunctionDef(t *testing.T) {
	expectNoErrors(t, "fn add(a, b) { return a + b }")
}

func TestTypeFunctionCall(t *testing.T) {
	expectNoErrors(t, "fn add(a, b) { return a + b }\nadd(1, 2)")
}

func TestTypeCallNonFunction(t *testing.T) {
	expectError(t, "let x = 42\nx()")
}

func TestTypeBuiltinPrint(t *testing.T) {
	expectNoErrors(t, `print("hello")`)
}

func TestTypeBuiltinLen(t *testing.T) {
	expectNoErrors(t, `len("hello")`)
}

func TestTypeArrayLiteral(t *testing.T) {
	expectNoErrors(t, "[1, 2, 3]")
}

func TestTypeEmptyArray(t *testing.T) {
	expectNoErrors(t, "[]")
}

func TestTypeArrayIndex(t *testing.T) {
	expectNoErrors(t, "let arr = [1, 2, 3]\narr[0]")
}

func TestTypeStringIndex(t *testing.T) {
	expectNoErrors(t, `"hello"[0]`)
}

func TestTypeMapLiteral(t *testing.T) {
	expectNoErrors(t, `{"a": 1, "b": 2}`)
}

func TestTypeIfExpr(t *testing.T) {
	expectNoErrors(t, "if true { 1 }")
}

func TestTypeIfElse(t *testing.T) {
	expectNoErrors(t, "if true { 1 } else { 2 }")
}

func TestTypeWhileLoop(t *testing.T) {
	expectNoErrors(t, "let x = 10\nwhile x > 0 { x = x - 1 }")
}

func TestTypeForLoop(t *testing.T) {
	expectNoErrors(t, "for item in [1, 2, 3] { print(item) }")
}

func TestTypeForIterateNonIterable(t *testing.T) {
	expectError(t, "for x in 42 { print(x) }")
}

func TestTypeAssignment(t *testing.T) {
	expectNoErrors(t, "let x = 1\nx = 2")
}

func TestTypeAssignUndefined(t *testing.T) {
	expectError(t, "x = 42")
}

func TestTypeNestedScope(t *testing.T) {
	expectNoErrors(t, `
let x = 1
fn foo() {
  let y = x + 1
  return y
}
`)
}

func TestTypeReturnOutsideFunction(t *testing.T) {
	expectError(t, "return 42")
}

func TestTypeRecursiveFunction(t *testing.T) {
	expectNoErrors(t, `
fn factorial(n) {
  if n <= 1 { return 1 }
  return n * factorial(n - 1)
}
factorial(5)
`)
}

func TestTypeEquals(t *testing.T) {
	if !IntType().Equals(IntType()) {
		t.Error("int == int should be true")
	}
	if IntType().Equals(StringType()) {
		t.Error("int == string should be false")
	}
	if !AnyType().Equals(IntType()) {
		t.Error("any == int should be true")
	}
}

func TestTypeFunctionEquals(t *testing.T) {
	f1 := FunctionType([]*Type{IntType()}, IntType())
	f2 := FunctionType([]*Type{IntType()}, IntType())
	if !f1.Equals(f2) {
		t.Error("identical function types should be equal")
	}
}

func TestTypeArrayEquals(t *testing.T) {
	a1 := ArrayType(IntType())
	a2 := ArrayType(IntType())
	if !a1.Equals(a2) {
		t.Error("array<int> == array<int> should be true")
	}
}

func TestTypeMapEquals(t *testing.T) {
	m1 := MapType(StringType(), IntType())
	m2 := MapType(StringType(), IntType())
	if !m1.Equals(m2) {
		t.Error("map<string,int> == map<string,int> should be true")
	}
}

func TestIsNumeric(t *testing.T) {
	if !IsNumeric(IntType()) {
		t.Error("int should be numeric")
	}
	if !IsNumeric(FloatType()) {
		t.Error("float should be numeric")
	}
	if IsNumeric(StringType()) {
		t.Error("string should not be numeric")
	}
}

func TestIsComparable(t *testing.T) {
	if !IsComparable(IntType()) {
		t.Error("int should be comparable")
	}
	if !IsComparable(StringType()) {
		t.Error("string should be comparable")
	}
}

func TestIsIterable(t *testing.T) {
	if !IsIterable(ArrayType(IntType())) {
		t.Error("array should be iterable")
	}
	if !IsIterable(StringType()) {
		t.Error("string should be iterable")
	}
	if IsIterable(IntType()) {
		t.Error("int should not be iterable")
	}
}

func TestPromoteNumeric(t *testing.T) {
	result := PromoteNumeric(IntType(), FloatType())
	if result.Kind != TypeFloat {
		t.Errorf("expected float, got %s", result)
	}
	result = PromoteNumeric(IntType(), IntType())
	if result.Kind != TypeInt {
		t.Errorf("expected int, got %s", result)
	}
}

func TestScopeDefineAndLookup(t *testing.T) {
	s := NewScope(nil)
	s.Define("x", IntType())
	typ, ok := s.Lookup("x")
	if !ok {
		t.Fatal("expected to find 'x'")
	}
	if typ.Kind != TypeInt {
		t.Errorf("expected int, got %s", typ)
	}
}

func TestScopeNested(t *testing.T) {
	parent := NewScope(nil)
	parent.Define("x", IntType())
	child := NewScope(parent)
	child.Define("y", StringType())

	if _, ok := child.Lookup("x"); !ok {
		t.Error("child should see parent's 'x'")
	}
	if _, ok := parent.Lookup("y"); ok {
		t.Error("parent should not see child's 'y'")
	}
}

func TestScopeDepth(t *testing.T) {
	s0 := NewScope(nil)
	s1 := NewScope(s0)
	s2 := NewScope(s1)
	if s0.Depth() != 0 || s1.Depth() != 1 || s2.Depth() != 2 {
		t.Errorf("depths: %d, %d, %d", s0.Depth(), s1.Depth(), s2.Depth())
	}
}

func TestTypeString(t *testing.T) {
	tests := []struct {
		typ      *Type
		expected string
	}{
		{IntType(), "int"},
		{FloatType(), "float"},
		{BoolType(), "bool"},
		{StringType(), "string"},
		{ArrayType(IntType()), "array<int>"},
		{MapType(StringType(), IntType()), "map<string, int>"},
	}
	for _, tt := range tests {
		if tt.typ.String() != tt.expected {
			t.Errorf("expected %q, got %q", tt.expected, tt.typ.String())
		}
	}
}

func TestComplexProgram(t *testing.T) {
	input := `
let data = [10, 20, 30, 40, 50]
fn average(arr) {
  let total = 0
  let count = len(arr)
  for item in arr {
    total = total + item
  }
  if count == 0 { return 0 }
  return total / count
}
let avg = average(data)
print(avg)
`
	expectNoErrors(t, input)
}