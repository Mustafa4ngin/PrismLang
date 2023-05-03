package integration

import (
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/compiler"
	"github.com/Mustafa4ngin/PrismLang/pkg/lexer"
	"github.com/Mustafa4ngin/PrismLang/pkg/optimizer"
	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
	"github.com/Mustafa4ngin/PrismLang/pkg/vm"
)

var benchSource = `
fn fib(n) {
  if n <= 1 { return n }
  return fib(n - 1) + fib(n - 2)
}
fib(20)
`

func BenchmarkLexer(b *testing.B) {
	for i := 0; i < b.N; i++ {
		l := lexer.New(benchSource, "bench")
		l.Tokenize()
	}
}

func BenchmarkParser(b *testing.B) {
	for i := 0; i < b.N; i++ {
		parser.ParseSource(benchSource, "bench")
	}
}

func BenchmarkCompiler(b *testing.B) {
	prog, _ := parser.ParseSource(benchSource, "bench")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c := compiler.NewCompiler()
		c.Compile(prog)
	}
}

func BenchmarkOptimizer(b *testing.B) {
	prog, _ := parser.ParseSource(benchSource, "bench")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		opt := optimizer.New()
		opt.Optimize(prog)
	}
}

func BenchmarkVM(b *testing.B) {
	prog, _ := parser.ParseSource(benchSource, "bench")
	c := compiler.NewCompiler()
	fn := c.Compile(prog)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vm.New()
		v.Run(fn)
	}
}

func BenchmarkFullPipeline(b *testing.B) {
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

var arithmeticSource = `
let sum = 0
let i = 0
while i < 1000 {
  sum += i * i
  i += 1
}
`

func BenchmarkArithmeticLoop(b *testing.B) {
	prog, _ := parser.ParseSource(arithmeticSource, "bench")
	c := compiler.NewCompiler()
	fn := c.Compile(prog)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		v := vm.New()
		v.Run(fn)
	}
}