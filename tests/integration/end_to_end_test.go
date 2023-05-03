package integration

import (
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/repl"
)

func eval(t *testing.T, source string) []string {
	t.Helper()
	output, err := repl.EvalSource(source)
	if err != nil {
		t.Fatalf("eval error: %s", err)
	}
	return output
}

func expectOutput(t *testing.T, source string, expected []string) {
	t.Helper()
	output := eval(t, source)
	if len(output) != len(expected) {
		t.Fatalf("expected %d outputs, got %d: %v\nsource: %s", len(expected), len(output), output, source)
	}
	for i, exp := range expected {
		if output[i] != exp {
			t.Errorf("output[%d]: expected %q, got %q", i, exp, output[i])
		}
	}
}

// --- End-to-end: Arithmetic ---

func TestE2EBasicArithmetic(t *testing.T) {
	expectOutput(t, "print(2 + 3)", []string{"5"})
	expectOutput(t, "print(10 - 7)", []string{"3"})
	expectOutput(t, "print(6 * 8)", []string{"48"})
	expectOutput(t, "print(15 / 3)", []string{"5"})
	expectOutput(t, "print(17 % 5)", []string{"2"})
}

func TestE2EPrecedence(t *testing.T) {
	expectOutput(t, "print(2 + 3 * 4)", []string{"14"})
	expectOutput(t, "print((2 + 3) * 4)", []string{"20"})
}

func TestE2EFloatArithmetic(t *testing.T) {
	expectOutput(t, "print(1.5 + 2.5)", []string{"4"})
	expectOutput(t, "print(3.14 * 2)", []string{"6.28"})
}

func TestE2ENegation(t *testing.T) {
	expectOutput(t, "print(-42)", []string{"-42"})
	expectOutput(t, "print(-(-5))", []string{"5"})
}

// --- End-to-end: Strings ---

func TestE2EStringConcat(t *testing.T) {
	expectOutput(t, `print("hello" + " " + "world")`, []string{"hello world"})
}

func TestE2EStringEscapes(t *testing.T) {
	expectOutput(t, `print("line1\nline2")`, []string{"line1\nline2"})
}

// --- End-to-end: Variables ---

func TestE2EVariables(t *testing.T) {
	expectOutput(t, "let x = 42\nprint(x)", []string{"42"})
	expectOutput(t, "let a = 1\nlet b = 2\nprint(a + b)", []string{"3"})
}

func TestE2EAssignment(t *testing.T) {
	expectOutput(t, "let x = 1\nx = 10\nprint(x)", []string{"10"})
}

func TestE2ECompoundAssign(t *testing.T) {
	expectOutput(t, "let x = 10\nx += 5\nprint(x)", []string{"15"})
	expectOutput(t, "let y = 20\ny -= 8\nprint(y)", []string{"12"})
	expectOutput(t, "let z = 3\nz *= 4\nprint(z)", []string{"12"})
}

// --- End-to-end: Functions ---

func TestE2ESimpleFunction(t *testing.T) {
	expectOutput(t, "fn double(x) { return x * 2 }\nprint(double(21))", []string{"42"})
}

func TestE2ERecursiveFactorial(t *testing.T) {
	expectOutput(t, `
fn fact(n) {
  if n <= 1 { return 1 }
  return n * fact(n - 1)
}
print(fact(10))
`, []string{"3628800"})
}

func TestE2EFibonacci(t *testing.T) {
	expectOutput(t, `
fn fib(n) {
  if n <= 1 { return n }
  return fib(n - 1) + fib(n - 2)
}
print(fib(15))
`, []string{"610"})
}

func TestE2EMultipleParams(t *testing.T) {
	expectOutput(t, `
fn add3(a, b, c) { return a + b + c }
print(add3(10, 20, 30))
`, []string{"60"})
}

// --- End-to-end: Control Flow ---

func TestE2EIfElse(t *testing.T) {
	expectOutput(t, `
fn sign(n) {
  if n > 0 { return "positive" }
  if n < 0 { return "negative" }
  return "zero"
}
print(sign(5))
print(sign(-3))
print(sign(0))
`, []string{"positive", "negative", "zero"})
}

func TestE2EWhileLoop(t *testing.T) {
	expectOutput(t, `
let sum = 0
let i = 1
while i <= 100 {
  sum += i
  i += 1
}
print(sum)
`, []string{"5050"})
}

func TestE2ENestedLoops(t *testing.T) {
	expectOutput(t, `
fn nested() {
  let count = 0
  let i = 0
  while i < 5 {
    let j = 0
    while j < 5 {
      count = count + 1
      j = j + 1
    }
    i = i + 1
  }
  return count
}
print(nested())
`, []string{"25"})
}

// --- End-to-end: Arrays ---

func TestE2EArrayOps(t *testing.T) {
	expectOutput(t, "print([1, 2, 3])", []string{"[1, 2, 3]"})
	expectOutput(t, "let a = [10, 20, 30]\nprint(a[1])", []string{"20"})
	expectOutput(t, "print(len([1, 2, 3, 4]))", []string{"4"})
}

func TestE2EArrayNegativeIndex(t *testing.T) {
	expectOutput(t, "let a = [10, 20, 30]\nprint(a[-1])", []string{"30"})
}

// --- End-to-end: Maps ---

func TestE2EMapOps(t *testing.T) {
	expectOutput(t, `let m = {"name": "Prism", "version": 1}
print(m["name"])`, []string{"Prism"})
}

// --- End-to-end: Builtins ---

func TestE2EBuiltinLen(t *testing.T) {
	expectOutput(t, `print(len("hello"))`, []string{"5"})
	expectOutput(t, `print(len([1,2,3]))`, []string{"3"})
}

func TestE2EBuiltinType(t *testing.T) {
	expectOutput(t, `print(type(42))`, []string{"int"})
	expectOutput(t, `print(type("hi"))`, []string{"string"})
	expectOutput(t, `print(type(true))`, []string{"bool"})
	expectOutput(t, `print(type(nil))`, []string{"nil"})
	expectOutput(t, `print(type([]))`, []string{"array"})
}

func TestE2EBuiltinSort(t *testing.T) {
	expectOutput(t, "print(sort([5, 3, 1, 4, 2]))", []string{"[1, 2, 3, 4, 5]"})
}

func TestE2EBuiltinReverse(t *testing.T) {
	expectOutput(t, "print(reverse([1, 2, 3]))", []string{"[3, 2, 1]"})
}

func TestE2EBuiltinContains(t *testing.T) {
	expectOutput(t, `print(contains("hello world", "world"))`, []string{"true"})
	expectOutput(t, `print(contains([1,2,3], 2))`, []string{"true"})
	expectOutput(t, `print(contains([1,2,3], 5))`, []string{"false"})
}

func TestE2EBuiltinRange(t *testing.T) {
	expectOutput(t, "print(range(5))", []string{"[0, 1, 2, 3, 4]"})
}

func TestE2EBuiltinAbs(t *testing.T) {
	expectOutput(t, "print(abs(-42))", []string{"42"})
	expectOutput(t, "print(abs(42))", []string{"42"})
}

func TestE2EBuiltinMaxMin(t *testing.T) {
	expectOutput(t, "print(max(3, 7))", []string{"7"})
	expectOutput(t, "print(min(3, 7))", []string{"3"})
}

// --- End-to-end: Complex Programs ---

func TestE2EAccumulate(t *testing.T) {
	expectOutput(t, `
fn accumulate(n) {
  let result = []
  let i = 1
  while i <= n {
    result = push(result, i * i)
    i += 1
  }
  return result
}
print(accumulate(5))
`, []string{"[1, 4, 9, 16, 25]"})
}

func TestE2ESumOfSquares(t *testing.T) {
	expectOutput(t, `
fn sumOfSquares(n) {
  let total = 0
  let i = 1
  while i <= n {
    total += i * i
    i += 1
  }
  return total
}
print(sumOfSquares(10))
`, []string{"385"})
}

func TestE2EStringBuilder(t *testing.T) {
	expectOutput(t, `
fn repeat(s, n) {
  let result = ""
  let i = 0
  while i < n {
    result = result + s
    i += 1
  }
  return result
}
print(repeat("ab", 4))
`, []string{"abababab"})
}

func TestE2EMultipleFunctions(t *testing.T) {
	expectOutput(t, `
fn isEven(n) { return n % 2 == 0 }
fn isOdd(n) { return not isEven(n) }
fn classify(n) {
  if isEven(n) { return "even" }
  return "odd"
}
print(classify(4))
print(classify(7))
`, []string{"even", "odd"})
}

func TestE2ECountDown(t *testing.T) {
	expectOutput(t, `
fn countdown(n) {
  let result = []
  while n > 0 {
    result = push(result, n)
    n -= 1
  }
  return result
}
print(countdown(5))
`, []string{"[5, 4, 3, 2, 1]"})
}

func TestE2ENestedIfElse(t *testing.T) {
	expectOutput(t, `
fn grade(score) {
  if score >= 90 { return "A" }
  if score >= 80 { return "B" }
  if score >= 70 { return "C" }
  if score >= 60 { return "D" }
  return "F"
}
print(grade(95))
print(grade(85))
print(grade(75))
print(grade(55))
`, []string{"A", "B", "C", "F"})
}

func TestE2ECollatzConjecture(t *testing.T) {
	expectOutput(t, `
fn collatz(n) {
  let steps = 0
  while n != 1 {
    if n % 2 == 0 {
      n = n / 2
    } else {
      n = n * 3 + 1
    }
    steps += 1
  }
  return steps
}
print(collatz(27))
`, []string{"111"})
}