# Contributing to PrismLang

## Development Setup

```bash
git clone https://github.com/Mustafa4ngin/PrismLang.git
cd PrismLang
go test ./...
```

## Running Tests

```bash
make test        # Run all tests
make bench       # Run benchmarks
make check       # Run go vet
```

## Code Structure

See [DEVNOTES.md](DEVNOTES.md) for detailed architecture documentation.

## Adding a New Feature

1. **New token type**: Update `pkg/token/token.go`, add to lexer, parser, compiler, VM
2. **New AST node**: Add to `pkg/ast/ast.go`, update parser, typechecker, compiler, optimizer
3. **New opcode**: Add to `pkg/compiler/opcode.go`, implement in compiler and VM
4. **New builtin**: Add to compiler's `builtinNames`, typechecker's `NewChecker`, VM's `registerBuiltins`

## Commit Convention

Use conventional commits: `feat:`, `fix:`, `docs:`, `chore:`, `test:`