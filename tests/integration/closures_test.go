package integration

import (
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/compiler"
	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
	"github.com/Mustafa4ngin/PrismLang/pkg/vm"
)

func runExpect(t *testing.T, source string, expected []string) {
	t.Helper()
	prog, errs := parser.ParseSource(source, "test")
	if errs.HasErrors() {
		t.Fatalf("parse: %s", errs.Format())
	}
	c := compiler.NewCompiler()
	fn := c.Compile(prog)
	if c.Errors().HasErrors() {
		t.Fatalf("compile: %s", c.Errors().Format())
	}
	v := vm.New()
	_, err := v.Run(fn)
	if err != nil {
		t.Fatalf("runtime: %s", err)
	}
	if len(v.Output()) != len(expected) {
		t.Fatalf("expected %d output lines, got %d: %v", len(expected), len(v.Output()), v.Output())
	}
	for i, exp := range expected {
		if v.Output()[i] != exp {
			t.Errorf("[%d] expected %q, got %q", i, exp, v.Output()[i])
		}
	}
}

func TestClosureCounter(t *testing.T) {
	runExpect(t, `
fn countTo(n) {
  let count = 0
  let i = 0
  while i < n {
    count = count + 1
    i = i + 1
  }
  return count
}
print(countTo(1))
print(countTo(5))
print(countTo(10))
`, []string{"1", "5", "10"})
}

func TestClosureAdder(t *testing.T) {
	runExpect(t, `
fn apply_adder(x, y) {
  fn adder(a, b) { return a + b }
  return adder(x, y)
}
print(apply_adder(5, 3))
print(apply_adder(5, 10))
`, []string{"8", "15"})
}

func TestClosureNestedAccess(t *testing.T) {
	runExpect(t, `
fn outer() {
  let x = 10
  fn inner() {
    return x + 5
  }
  return inner()
}
print(outer())
`, []string{"15"})
}

func TestNestedFunctions(t *testing.T) {
	runExpect(t, `
fn outer(x) {
  fn middle(y) {
    fn inner(z) {
      return x + y + z
    }
    return inner(3)
  }
  return middle(2)
}
print(outer(1))
`, []string{"6"})
}

func TestClosureInLoop(t *testing.T) {
	runExpect(t, `
fn makeValues() {
  let result = []
  let i = 0
  while i < 3 {
    result = push(result, i * 10)
    i = i + 1
  }
  return result
}
let vals = makeValues()
print(vals[0])
print(vals[1])
print(vals[2])
`, []string{"0", "10", "20"})
}

func TestRecursiveFibMemoized(t *testing.T) {
	runExpect(t, `
fn fib(n) {
  if n <= 1 { return n }
  return fib(n - 1) + fib(n - 2)
}
print(fib(15))
`, []string{"610"})
}

func TestManualMap(t *testing.T) {
	runExpect(t, `
let arr = [1, 2, 3, 4, 5]
let result = []
let i = 0
while i < len(arr) {
  result = push(result, arr[i] * 2)
  i = i + 1
}
print(result)
`, []string{"[2, 4, 6, 8, 10]"})
}

func TestManualFilter(t *testing.T) {
	runExpect(t, `
fn isEvenFilter(arr) {
  let result = []
  let i = 0
  while i < len(arr) {
    if arr[i] % 2 == 0 {
      result = push(result, arr[i])
    }
    i = i + 1
  }
  return result
}
print(isEvenFilter([1,2,3,4,5,6]))
`, []string{"[2, 4, 6]"})
}

func TestManualReduce(t *testing.T) {
	runExpect(t, `
let arr = [1, 2, 3, 4, 5]
let acc = 0
let i = 0
while i < len(arr) {
  acc = acc + arr[i]
  i = i + 1
}
print(acc)
`, []string{"15"})
}

func TestScopeShadowing(t *testing.T) {
	runExpect(t, `
let x = "outer"
fn f() {
  let x = "inner"
  return x
}
print(f())
print(x)
`, []string{"inner", "outer"})
}