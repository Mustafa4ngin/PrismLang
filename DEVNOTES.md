# PrismLang - Developer Notes

## Overview

PrismLang is a bytecode-compiled expression language with a stack-based virtual machine, written entirely in Go. It features a complete compilation pipeline: lexer → parser → type checker → optimizer → bytecode compiler → VM execution.

**Language**: Go 1.22+  
**LOC**: ~14,700  
**Tests**: 500+ passing across 15 packages  
**Source files**: 69  
**Modules**: 12 packages  

## Build & Test

```bash
# Run all tests
go test ./...

# Build CLI
go build -o prism ./cmd/prism

# Run a file
./prism run examples/hello.prism

# Start REPL
./prism repl

# Check syntax
./prism check file.prism

# Disassemble
./prism dis file.prism
```

## Project Structure

### `pkg/token/` — Token types (192 LOC)
- `token.go`: Token types (60+ types), keywords, span tracking, utility functions

### `pkg/errors/` — Error reporting (245 LOC)
- `errors.go`: PrismError with severity/phase/span, ErrorList aggregation, source formatting

### `pkg/lexer/` — Tokenizer (942 LOC)
- `lexer.go`: UTF-8 aware lexer with position tracking
  - Integer literals (decimal, hex, binary, octal, underscored)
  - Float literals (decimal, scientific notation)
  - String literals (single/double quotes, escape sequences, hex/unicode)
  - All operators and delimiters
  - Line and block comments (with nesting)
- `lexer_test.go`: 24 tests

### `pkg/ast/` — Abstract syntax tree (418 LOC)
- `ast.go`: 20+ node types (expressions + statements), Walk visitor, CountNodes

### `pkg/parser/` — Recursive descent parser (1191 LOC)
- `parser.go`: Pratt parser with 9 precedence levels
  - All expressions: literals, binary, unary, call, index, member, array, map, if, fn, assign
  - All statements: let, return, while, for, break, continue, block
  - Error recovery via synchronize()
- `lexer_bridge.go`: Newline filtering adapter
- `parser_test.go`: 45 tests

### `pkg/typechecker/` — Type system (1004 LOC)
- `types.go`: Type kinds (int, float, bool, string, nil, array, map, function, any, void)
  - Parameterized types, structural equality, numeric promotion
  - Scope chain with parent lookup
- `checker.go`: AST type checking with 21 built-in function registrations
- `checker_test.go`: 52 tests

### `pkg/compiler/` — Bytecode compiler (1247 LOC)
- `opcode.go`: 48 opcodes, Chunk format, FunctionObj, disassembler
- `compiler.go`: AST → bytecode, local/global/upvalue resolution, scope management
  - Loop context with break/continue patching
  - Short-circuit AND/OR
  - Closure compilation with upvalue capture
  - Pre-registered builtin name → global index mapping
- `bridge.go`: Parser integration
- `compiler_test.go`: 37 tests

### `pkg/vm/` — Virtual machine (1279 LOC)
- `value.go`: Tagged value union (nil, bool, int, float, string, array, map, closure, native)
  - OrderedMap with insertion-order preservation
  - Truthiness, equality, string conversion
- `vm.go`: Stack-based execution engine (64K stack, 256 call frames)
  - 19 built-in native functions
  - Array indexing (negative), string indexing, map operations
  - Member access (length, upper, lower, trim)
- `vm_test.go`: 45 tests

### `pkg/optimizer/` — AST optimizer (890 LOC)
- `optimizer.go`: Multi-pass optimization framework with stats tracking
- `constant_fold.go`: Int/float/string/bool constant folding, unary folding
- `strength_reduce.go`: x*0→0, x*1→x, x+0→x, x**2→x*x, etc.
- `dead_code.go`: while(false) elimination, double negation simplification
- `optimizer_test.go`: 37 tests

### `pkg/stdlib/` — Standard library (700 LOC)
- `math.go`: 25+ math functions (trig, GCD/LCM, isPrime, fibonacci, factorial)
- `strings.go`: 25+ string operations (pad, center, truncate, palindrome, etc.)
- `collections.go`: Slice operations (sort, filter, map, reduce, chunk, zip, binarySearch), StringSet
- `stdlib_test.go`: 74 tests

### `pkg/runtime/` — Memory management (582 LOC)
- `memory.go`: Thread-safe MemoryPool with alloc/free/stats/peak tracking
- `gc.go`: Mark-sweep garbage collector with root set, reference graph, cyclic ref handling
- `runtime_test.go`: 30 tests

### `pkg/repl/` — Interactive REPL (297 LOC)
- `repl.go`: REPL with commands (:help, :quit, :clear, :history), multi-line input, EvalSource
- `repl_test.go`: 12 tests

### `cmd/prism/` — CLI (144 LOC)
- `main.go`: run, repl, check, dis, version, help subcommands

### `tests/integration/` — Integration tests (421 LOC)
- `end_to_end_test.go`: 40 end-to-end tests (arithmetic through complex programs)
- `benchmark_test.go`: 7 benchmarks (lexer, parser, compiler, optimizer, VM, pipeline)

## Module Dependencies

```
token ← errors ← lexer ← parser ← typechecker
                              ↓
                          compiler ← vm ← repl ← cmd/prism
                              ↓
                          optimizer (AST-level, pre-compiler)

stdlib: standalone utility functions
runtime: standalone memory/GC subsystem
```

**Cross-cutting changes:**
- Adding a new token type → token, lexer, parser, compiler, VM
- Adding a new AST node → ast, parser, typechecker, compiler, optimizer
- Adding a new opcode → compiler/opcode, compiler, VM
- Adding a new builtin → compiler (builtinNames), typechecker, VM (registerBuiltins)

## Dockerfile

`environment/Dockerfile` uses `golang:1.22.3-bookworm`, copies source, builds binary.

## Key Design Decisions

1. **Pratt parser** for clean precedence handling (9 levels, right-associative **)
2. **Tagged value union** instead of interface{} for VM performance
3. **Pre-registered builtins** ensure consistent global indices between compiler and VM
4. **AST-level optimizer** runs before compilation for maximum impact
5. **OrderedMap** preserves insertion order (Go maps don't)
6. **Mark-sweep GC** with reference counting as separate subsystem