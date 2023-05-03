# PrismLang

A bytecode-compiled expression language with a stack-based virtual machine, written in Go.

## Features

- Custom lexer with full UTF-8 support
- Recursive descent parser with error recovery
- Hindley-Milner inspired type checker
- Bytecode compiler targeting a custom instruction set
- Stack-based virtual machine with garbage collection
- Multi-pass optimizer (constant folding, dead code elimination, strength reduction)
- Rich standard library (math, strings, collections)
- Interactive REPL

## Quick Start

```bash
# Build
go build -o prism ./cmd/prism

# Run a file
./prism run examples/hello.prism

# Start REPL
./prism repl
```

## Language Overview

```
let x = 42
let name = "PrismLang"
let items = [1, 2, 3, 4, 5]

fn factorial(n) {
  if n <= 1 { return 1 }
  return n * factorial(n - 1)
}

print(factorial(10))
```

## Architecture

PrismLang uses a multi-stage compilation pipeline:

```
Source → Lexer → Parser → Type Checker → Optimizer → Compiler → VM
```

| Module | Description |
|---|---|
| `pkg/token` | Token types and keywords |
| `pkg/lexer` | UTF-8 aware tokenizer |
| `pkg/ast` | AST node types with visitor pattern |
| `pkg/parser` | Pratt recursive descent parser |
| `pkg/typechecker` | Type inference and checking |
| `pkg/optimizer` | Multi-pass AST optimizer |
| `pkg/compiler` | Bytecode compiler with closures |
| `pkg/vm` | Stack-based virtual machine |
| `pkg/stdlib` | Math, strings, collections library |
| `pkg/runtime` | Memory pool and mark-sweep GC |
| `pkg/repl` | Interactive REPL |

## Built-in Functions

`print`, `println`, `len`, `str`, `int`, `float`, `type`, `push`, `pop`,
`keys`, `values`, `contains`, `sort`, `reverse`, `abs`, `max`, `min`, `range`, `slice`

## Testing

```bash
# Run all tests (384 tests)
go test ./...

# Run benchmarks
go test ./tests/integration/ -bench=.

# Run with verbose output
go test ./... -v
```

## License

MIT