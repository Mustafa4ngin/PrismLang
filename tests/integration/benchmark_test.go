package integration

import (
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/compiler"
	"github.com/Mustafa4ngin/PrismLang/pkg/lexer"
	"github.com/Mustafa4ngin/PrismLang/pkg/optimizer"
	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
	"github.com/Mustafa4ngin/PrismLang/pkg/vm"
)

// ---------------------------------------------------------------------------
// Shared source snippets
// ---------------------------------------------------------------------------

const benchSource = `
fn fibonacci(n) {
  if n <= 1 { return n }
  return fibonacci(n - 1) + fibonacci(n - 2)
}
fn sum_range(limit) {
  let total = 0
  let i = 0
  while i < limit {
    total = total + i
    i = i + 1
  }
  return total
}
let result = fibonacci(10) + sum_range(100)
`

const fibonacciSource = `
fn fibonacci(n) {
  if n <= 1 { return n }
  return fibonacci(n - 1) + fibonacci(n - 2)
}
fibonacci(20)
`

const arithmeticSource = `
let sum = 1 + 2 + 3 + 4 + 5 + 6 + 7 + 8 + 9 + 10
let product = 2 * 3 * 4 * 5
let mixed = (sum + product) * 2 - 100
`

const loopSource = `
let total = 0
let i = 0
while i < 1000 {
  total = total + i
  i = i + 1
}
`

const arraySource = `
let a = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
let first = a[0]
let last = a[-1]
let mid = a[4]
let length = len(a)
let b = push(a, 11)
`

const mapSource = `
let m = {"name": "PrismLang", "version": 1, "active": true}
let n = m["name"]
let v = m["version"]
let a = m["active"]
`

const functionCallSource = `
fn add(a, b) { return a + b }
fn square(x) { return x * x }
let total = 0
let i = 0
while i < 500 {
  total = total + add(i, square(i))
  i = i + 1
}
`

const stringConcatSource = `
let s = ""
let i = 0
while i < 100 {
  s = s + "x"
  i = i + 1
}
`

// ---------------------------------------------------------------------------
// Helper: compile a source string into a ready-to-run FunctionObj
// ---------------------------------------------------------------------------

func compileBench(source string) *compiler.FunctionObj {
	prog, _ := parser.ParseSource(source, "bench")
	c := compiler.NewCompiler()
	return c.Compile(prog)
}

// ===========================================================================
// 1. BenchmarkLexer — tokenize the medium-sized source
// ===========================================================================

func BenchmarkLexer(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l := lexer.New(benchSource, "bench")
		l.Tokenize()
	}
}

// ===========================================================================
// 2. BenchmarkParser — parse the medium-sized source
// ===========================================================================

func BenchmarkParser(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parser.ParseSource(benchSource, "bench")
	}
}

// ===========================================================================
// 3. BenchmarkCompiler — compile a pre-parsed program
// ===========================================================================

func BenchmarkCompiler(b *testing.B) {
	prog, _ := parser.ParseSource(benchSource, "bench")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c := compiler.NewCompiler()
		c.Compile(prog)
	}
}

// ===========================================================================
// 4. BenchmarkOptimizer — optimize a pre-parsed program
// ===========================================================================

func BenchmarkOptimizer(b *testing.B) {
	prog, _ := parser.ParseSource(benchSource, "bench")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		opt := optimizer.New()
		opt.Optimize(prog)
	}
}

// ===========================================================================
// 5. BenchmarkVMArithmetic — simple arithmetic expressions
// ===========================================================================

func BenchmarkVMArithmetic(b *testing.B) {
	fn := compileBench(arithmeticSource)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vm.New()
		v.Run(fn)
	}
}

// ===========================================================================
// 6. BenchmarkVMFibonacci — recursive fibonacci(20)
// ===========================================================================

func BenchmarkVMFibonacci(b *testing.B) {
	fn := compileBench(fibonacciSource)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vm.New()
		v.Run(fn)
	}
}

// ===========================================================================
// 7. BenchmarkVMLoop — while loop summing 1..1000
// ===========================================================================

func BenchmarkVMLoop(b *testing.B) {
	fn := compileBench(loopSource)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vm.New()
		v.Run(fn)
	}
}

// ===========================================================================
// 8. BenchmarkVMArrayOps — create arrays, index, push, len
// ===========================================================================

func BenchmarkVMArrayOps(b *testing.B) {
	fn := compileBench(arraySource)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vm.New()
		v.Run(fn)
	}
}

// ===========================================================================
// 9. BenchmarkVMMapOps — create a map and access keys
// ===========================================================================

func BenchmarkVMMapOps(b *testing.B) {
	fn := compileBench(mapSource)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vm.New()
		v.Run(fn)
	}
}

// ===========================================================================
// 10. BenchmarkVMFunctionCall — repeated function calls in a loop
// ===========================================================================

func BenchmarkVMFunctionCall(b *testing.B) {
	fn := compileBench(functionCallSource)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vm.New()
		v.Run(fn)
	}
}

// ===========================================================================
// 11. BenchmarkFullPipeline — lex + parse + optimize + compile + run
// ===========================================================================

func BenchmarkFullPipeline(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		prog, _ := parser.ParseSource(benchSource, "bench")
		opt := optimizer.New()
		prog = opt.Optimize(prog)
		c := compiler.NewCompiler()
		fn := c.Compile(prog)
		v := vm.New()
		v.Run(fn)
	}
}

// ===========================================================================
// 12. BenchmarkVMStringConcat — string concatenation in a loop
// ===========================================================================

func BenchmarkVMStringConcat(b *testing.B) {
	fn := compileBench(stringConcatSource)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vm.New()
		v.Run(fn)
	}
}