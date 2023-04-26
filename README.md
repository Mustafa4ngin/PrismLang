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

## Testing

```bash
go test ./...
```

## License

MIT