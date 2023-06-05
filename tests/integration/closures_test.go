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
fn makeCounter() {
  let count = 0
  return fn() {
    count = count + 1
    return count
  }
}
let c = makeCounter()
print(c())
print(c())
print(c())
`, []string{"1", "2", "3"})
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

func TestNestedClosures(t *testing.T) {
	runExpect(t, `
fn outer(x) {
  fn middle(y) {
    fn inner(z) {
      return x + y + z
    }
    return inner
  }
  return middle
}
let f = outer(1)(2)(3)
print(f)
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
fn doubleAll(arr) {
  let result = []
  for item in arr {
    result = push(result, item * 2)
  }
  return result
}
print(doubleAll([1, 2, 3, 4, 5]))
`, []string{"[2, 4, 6, 8, 10]"})
}

func TestManualFilter(t *testing.T) {
	runExpect(t, `
fn filterEven(arr) {
  let result = []
  for item in arr {
    if item % 2 == 0 {
      result = push(result, item)
    }
  }
  return result
}
print(filterEven([1,2,3,4,5,6]))
`, []string{"[2, 4, 6]"})
}

func TestManualReduce(t *testing.T) {
	runExpect(t, `
fn sumAll(arr) {
  let acc = 0
  for item in arr {
    acc = acc + item
  }
  return acc
}
print(sumAll([1,2,3,4,5]))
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