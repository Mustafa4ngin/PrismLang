package integration

import (
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/compiler"
	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
	"github.com/Mustafa4ngin/PrismLang/pkg/vm"
)

func runAndExpect(t *testing.T, source string, expected []string) {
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
		t.Fatalf("expected %d lines, got %d: %v", len(expected), len(v.Output()), v.Output())
	}
	for i, exp := range expected {
		if v.Output()[i] != exp {
			t.Errorf("[%d] expected %q, got %q", i, exp, v.Output()[i])
		}
	}
}

// ========== Type Checking Builtins ==========

func TestBuiltinIsInt(t *testing.T) {
	runAndExpect(t, `print(isInt(42))`, []string{"true"})
	runAndExpect(t, `print(isInt("hello"))`, []string{"false"})
	runAndExpect(t, `print(isInt(3.14))`, []string{"false"})
	runAndExpect(t, `print(isInt(true))`, []string{"false"})
}

func TestBuiltinIsFloat(t *testing.T) {
	runAndExpect(t, `print(isFloat(3.14))`, []string{"true"})
	runAndExpect(t, `print(isFloat(42))`, []string{"false"})
	runAndExpect(t, `print(isFloat("hello"))`, []string{"false"})
}

func TestBuiltinIsString(t *testing.T) {
	runAndExpect(t, `print(isString("hello"))`, []string{"true"})
	runAndExpect(t, `print(isString(42))`, []string{"false"})
	runAndExpect(t, `print(isString(nil))`, []string{"false"})
}

func TestBuiltinIsBool(t *testing.T) {
	runAndExpect(t, `print(isBool(true))`, []string{"true"})
	runAndExpect(t, `print(isBool(false))`, []string{"true"})
	runAndExpect(t, `print(isBool(42))`, []string{"false"})
	runAndExpect(t, `print(isBool("true"))`, []string{"false"})
}

func TestBuiltinIsNil(t *testing.T) {
	runAndExpect(t, `print(isNil(nil))`, []string{"true"})
	runAndExpect(t, `print(isNil(0))`, []string{"false"})
	runAndExpect(t, `print(isNil(""))`, []string{"false"})
	runAndExpect(t, `print(isNil(false))`, []string{"false"})
}

func TestBuiltinIsArray(t *testing.T) {
	runAndExpect(t, `print(isArray([1, 2, 3]))`, []string{"true"})
	runAndExpect(t, `print(isArray([]))`, []string{"true"})
	runAndExpect(t, `print(isArray(42))`, []string{"false"})
	runAndExpect(t, `print(isArray("hello"))`, []string{"false"})
}

func TestBuiltinIsMap(t *testing.T) {
	runAndExpect(t, `print(isMap({"a": 1}))`, []string{"true"})
	runAndExpect(t, `print(isMap(42))`, []string{"false"})
	runAndExpect(t, `print(isMap([1, 2]))`, []string{"false"})
}

func TestBuiltinIsFunction(t *testing.T) {
	runAndExpect(t, `
fn foo() { return 1 }
print(isFunction(foo))
`, []string{"true"})
	runAndExpect(t, `print(isFunction(42))`, []string{"false"})
	runAndExpect(t, `print(isFunction("hello"))`, []string{"false"})
}

// ========== Conversion Builtins ==========

func TestBuiltinToInt(t *testing.T) {
	runAndExpect(t, `print(toInt(3.9))`, []string{"3"})
	runAndExpect(t, `print(toInt(42))`, []string{"42"})
	runAndExpect(t, `print(toInt(0.5))`, []string{"0"})
}

func TestBuiltinToFloat(t *testing.T) {
	runAndExpect(t, `print(toFloat(42))`, []string{"42"})
	runAndExpect(t, `print(toFloat(3.14))`, []string{"3.14"})
}

func TestBuiltinToString(t *testing.T) {
	runAndExpect(t, `print(toString(42))`, []string{"42"})
	runAndExpect(t, `print(toString(true))`, []string{"true"})
	runAndExpect(t, `print(toString(nil))`, []string{"nil"})
	runAndExpect(t, `print(toString(3.14))`, []string{"3.14"})
}

// ========== Array Builtins ==========

func TestBuiltinIndexOf(t *testing.T) {
	runAndExpect(t, `print(indexOf([10, 20, 30], 20))`, []string{"1"})
	runAndExpect(t, `print(indexOf([10, 20, 30], 99))`, []string{"-1"})
	runAndExpect(t, `print(indexOf([10, 20, 30], 10))`, []string{"0"})
}

func TestBuiltinFlat(t *testing.T) {
	runAndExpect(t, `print(flat([[1, 2], [3, 4]]))`, []string{"[1, 2, 3, 4]"})
	runAndExpect(t, `print(flat([[1], [2], [3]]))`, []string{"[1, 2, 3]"})
	runAndExpect(t, `print(flat([1, [2, 3], 4]))`, []string{"[1, 2, 3, 4]"})
}

// ========== String Builtins ==========

func TestBuiltinJoin(t *testing.T) {
	runAndExpect(t, `print(join(["a", "b", "c"], "-"))`, []string{"a-b-c"})
	runAndExpect(t, `print(join(["hello", "world"], " "))`, []string{"hello world"})
	runAndExpect(t, `print(join([1, 2, 3], ", "))`, []string{"1, 2, 3"})
}

func TestBuiltinSplit(t *testing.T) {
	runAndExpect(t, `print(split("a-b-c", "-"))`, []string{"[a, b, c]"})
	runAndExpect(t, `print(split("hello world", " "))`, []string{"[hello, world]"})
}

func TestBuiltinReplace(t *testing.T) {
	runAndExpect(t, `print(replace("hello world", "world", "prism"))`, []string{"hello prism"})
	runAndExpect(t, `print(replace("aaa", "a", "b"))`, []string{"bbb"})
}

func TestBuiltinTrim(t *testing.T) {
	runAndExpect(t, `print(trim("  hello  "))`, []string{"hello"})
	runAndExpect(t, `print(trim("no spaces"))`, []string{"no spaces"})
}

func TestBuiltinUpper(t *testing.T) {
	runAndExpect(t, `print(upper("hello"))`, []string{"HELLO"})
	runAndExpect(t, `print(upper("PrismLang"))`, []string{"PRISMLANG"})
}

func TestBuiltinLower(t *testing.T) {
	runAndExpect(t, `print(lower("HELLO"))`, []string{"hello"})
	runAndExpect(t, `print(lower("PrismLang"))`, []string{"prismlang"})
}

func TestBuiltinCharAt(t *testing.T) {
	runAndExpect(t, `print(charAt("hello", 0))`, []string{"h"})
	runAndExpect(t, `print(charAt("hello", 4))`, []string{"o"})
	runAndExpect(t, `print(charAt("hello", -1))`, []string{"o"})
}

func TestBuiltinStartsWith(t *testing.T) {
	runAndExpect(t, `print(startsWith("hello", "hel"))`, []string{"true"})
	runAndExpect(t, `print(startsWith("hello", "world"))`, []string{"false"})
	runAndExpect(t, `print(startsWith("hello", ""))`, []string{"true"})
}

func TestBuiltinEndsWith(t *testing.T) {
	runAndExpect(t, `print(endsWith("hello", "llo"))`, []string{"true"})
	runAndExpect(t, `print(endsWith("hello", "world"))`, []string{"false"})
	runAndExpect(t, `print(endsWith("hello", ""))`, []string{"true"})
}

// ========== Math Builtins ==========

func TestBuiltinFloor(t *testing.T) {
	runAndExpect(t, `print(floor(3.7))`, []string{"3"})
	runAndExpect(t, `print(floor(3.2))`, []string{"3"})
	runAndExpect(t, `print(floor(-1.5))`, []string{"-2"})
}

func TestBuiltinCeil(t *testing.T) {
	runAndExpect(t, `print(ceil(3.2))`, []string{"4"})
	runAndExpect(t, `print(ceil(3.0))`, []string{"3"})
	runAndExpect(t, `print(ceil(-1.5))`, []string{"-1"})
}

func TestBuiltinRound(t *testing.T) {
	runAndExpect(t, `print(round(3.5))`, []string{"4"})
	runAndExpect(t, `print(round(3.4))`, []string{"3"})
	runAndExpect(t, `print(round(-2.5))`, []string{"-3"})
}

func TestBuiltinSqrt(t *testing.T) {
	runAndExpect(t, `print(sqrt(16))`, []string{"4"})
	runAndExpect(t, `print(sqrt(9))`, []string{"3"})
	runAndExpect(t, `print(sqrt(0))`, []string{"0"})
}

func TestBuiltinPow(t *testing.T) {
	runAndExpect(t, `print(pow(2, 10))`, []string{"1024"})
	runAndExpect(t, `print(pow(3, 3))`, []string{"27"})
	runAndExpect(t, `print(pow(5, 0))`, []string{"1"})
}

func TestBuiltinLog(t *testing.T) {
	runAndExpect(t, `print(log(1))`, []string{"0"})
}

// ========== Map Builtins ==========

func TestBuiltinHasKey(t *testing.T) {
	runAndExpect(t, `print(hasKey({"name": "Prism", "version": 1}, "name"))`, []string{"true"})
	runAndExpect(t, `print(hasKey({"name": "Prism"}, "missing"))`, []string{"false"})
}

func TestBuiltinMerge(t *testing.T) {
	runAndExpect(t, `print(merge({"a": 1}, {"b": 2}))`, []string{"{a: 1, b: 2}"})
	runAndExpect(t, `print(merge({"a": 1}, {"a": 99}))`, []string{"{a: 99}"})
}

func TestBuiltinEntries(t *testing.T) {
	runAndExpect(t, `print(entries({"x": 10}))`, []string{"[[x, 10]]"})
	runAndExpect(t, `print(entries({"a": 1, "b": 2}))`, []string{"[[a, 1], [b, 2]]"})
}

// ========== Combined Builtin Tests ==========

func TestBuiltinChainedStringOps(t *testing.T) {
	runAndExpect(t, `print(upper(trim("  hello  ")))`, []string{"HELLO"})
	runAndExpect(t, `print(lower(replace("Hello World", "World", "Prism")))`, []string{"hello prism"})
}

func TestBuiltinChainedArrayOps(t *testing.T) {
	runAndExpect(t, `print(join(sort([3, 1, 2]), "-"))`, []string{"1-2-3"})
	runAndExpect(t, `print(indexOf(flat([[1, 2], [3, 4]]), 3))`, []string{"2"})
}

func TestBuiltinMathCombined(t *testing.T) {
	runAndExpect(t, `print(floor(sqrt(50)))`, []string{"7"})
	runAndExpect(t, `print(ceil(pow(2, 0.5)))`, []string{"2"})
}

func TestBuiltinTypeCheckAll(t *testing.T) {
	runAndExpect(t, `
print(isInt(1))
print(isFloat(1.0))
print(isString("x"))
print(isBool(true))
print(isNil(nil))
print(isArray([]))
print(isMap({"k": 1}))
`, []string{"true", "true", "true", "true", "true", "true", "true"})
}
