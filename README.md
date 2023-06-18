# PrismLang

A bytecode-compiled expression language with a stack-based virtual machine, written in Go.

## Features

- **Full compilation pipeline**: Lexer → Parser → Type Checker → Optimizer → Compiler → VM
- **57 builtin functions**: I/O, type checking, conversions, arrays, strings, math, maps
- **Template string interpolation**: `` `hello ${name}` ``
- **Nil coalescing operator**: `x ?? default`
- **Closures and first-class functions**
- **Multi-pass optimizer**: constant folding, dead code elimination, strength reduction, algebraic simplification, string folding, peephole bytecode optimization
- **Runtime diagnostics**: stack traces, instruction profiler, execution limits
- **Development tools**: linter (unused vars, unreachable code, shadowing), formatter, AST printer
- **Interactive REPL** with history, tab completion, syntax highlighting
- **Bytecode serialization**: save and load compiled programs
- **Standard library**: sorting (quicksort, mergesort, etc.), random, functional programming, data structures (stack, queue, heap), type conversions
- **CI/CD**: GitHub Actions with multi-version Go testing

## Quick Start

```bash
# Build
go build -o prism ./cmd/prism

# Run a file
./prism run examples/hello.prism

# Start REPL
./prism repl

# Check syntax
./prism check file.prism

# Show bytecode
./prism dis file.prism
```

## Language Overview

```prism
// Variables and functions
let name = "World"
let greeting = `Hello, ${name}!`

fn fibonacci(n) {
  if n <= 1 { return n }
  return fibonacci(n - 1) + fibonacci(n - 2)
}

print(greeting)
print(fibonacci(10))

// Arrays, maps, and builtins
let data = [3, 1, 4, 1, 5, 9]
let sorted = sort(data)
print(sorted.first)      // 1
print(sorted.last)       // 9
print(isArray(data))     // true

// Nil coalescing
let config = {"port": 8080}
let host = config["host"] ?? "localhost"

// String operations
let text = "Hello, World!"
print(upper(text))       // HELLO, WORLD!
print(split(text, ", ")) // ["Hello", "World!"]
print(text.reversed)     // !dlroW ,olleH
```

## Architecture

```
Source → Lexer → Parser → Type Checker → Optimizer → Compiler → VM
                                           ↓
                              Constant Folding, Dead Code,
                              Strength Reduction, String Folding,
                              Algebraic Simplification, Peephole
```

| Module | Description |
|---|---|
| `pkg/token` | Token types and keywords |
| `pkg/lexer` | UTF-8 aware tokenizer with template strings |
| `pkg/ast` | AST node types with visitor pattern and pretty-printer |
| `pkg/parser` | Pratt recursive descent parser |
| `pkg/typechecker` | Type inference and checking |
| `pkg/optimizer` | 6-pass AST optimizer |
| `pkg/compiler` | Bytecode compiler with closures, serialization, peephole |
| `pkg/vm` | Stack-based VM with profiler, stack traces, value pool |
| `pkg/stdlib` | Math, strings, collections, sorting, random, functional, data structures |
| `pkg/runtime` | Memory pool and mark-sweep GC |
| `pkg/repl` | REPL with history, completion, highlighting |
| `pkg/linter` | Static analysis: unused vars, unreachable code, shadowing |
| `pkg/formatter` | Parse-and-reprint code formatter |
| `pkg/errors` | Structured error handling with source context |

## Builtin Functions (57)

**I/O**: `print`, `println`, `type`, `len`
**Type Checking**: `isInt`, `isFloat`, `isString`, `isBool`, `isNil`, `isArray`, `isMap`, `isFunction`
**Conversion**: `int`, `float`, `str`, `toInt`, `toFloat`, `toString`
**Arrays**: `push`, `pop`, `sort`, `reverse`, `contains`, `range`, `slice`, `find`, `indexOf`, `every`, `some`, `flat`, `map`, `filter`, `reduce`
**Strings**: `join`, `split`, `replace`, `trim`, `upper`, `lower`, `charAt`, `startsWith`, `endsWith`
**Math**: `abs`, `max`, `min`, `floor`, `ceil`, `round`, `sqrt`, `pow`, `log`
**Maps**: `keys`, `values`, `hasKey`, `merge`, `entries`
**Error**: `assert`, `panic`

## Documentation

- [Language Specification](docs/LANGUAGE_SPEC.md)
- [Getting Started Tutorial](docs/TUTORIAL.md)
- [API Reference](docs/API_REFERENCE.md)
- [Changelog](CHANGELOG.md)
- [Contributing](CONTRIBUTING.md)

## Testing

```bash
# Run all tests
go test ./...

# Run benchmarks
go test ./tests/integration/ -bench=. -benchtime=1s

# Run specific package tests
go test ./pkg/vm/ -v

# Run linter on PrismLang source
go run ./cmd/prism check file.prism
```

## Examples

See the `examples/` directory for sample programs:
- `hello.prism` — Hello World
- `fibonacci.prism` — Fibonacci sequence
- `sorting.prism` — Bubble sort implementation
- `calculator.prism` — Dispatch-based calculator
- `closures.prism` — Closure patterns
- `recursion.prism` — Recursive algorithms
- `data_processing.prism` — Array operations
- `string_processing.prism` — Text manipulation
- `linked_list.prism` — Data structure with maps
- `matrix.prism` — 2D array operations
- `binary_search.prism` — Efficient searching
- `game_of_life.prism` — Cellular automaton

## License

MIT