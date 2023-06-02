# PrismLang API Reference

Complete reference for PrismLang's Go packages. Import paths are relative to the module root `github.com/Mustafa4ngin/PrismLang`.

---

## Table of Contents

- [pkg/token](#pkgtoken)
- [pkg/lexer](#pkglexer)
- [pkg/ast](#pkgast)
- [pkg/parser](#pkgparser)
- [pkg/optimizer](#pkgoptimizer)
- [pkg/compiler](#pkgcompiler)
- [pkg/vm](#pkgvm)
- [pkg/errors](#pkgerrors)

---

## pkg/token

Token definitions and source-location types used throughout the compiler pipeline.

### Types

| Type | Description |
|------|-------------|
| `TokenType` | Integer enum identifying every token kind (literals, keywords, operators, delimiters, special). |
| `Token` | A single lexical token: `Type`, `Literal` string, and `Span`. |
| `Position` | Source position with `Line`, `Column`, and byte `Offset`. |
| `Span` | A range in source code: `Start Position`, `End Position`, `File` name. |

### Constants (TokenType)

**Literals:** `TOKEN_INT`, `TOKEN_FLOAT`, `TOKEN_STRING`, `TOKEN_TRUE`, `TOKEN_FALSE`, `TOKEN_NIL`

**Keywords:** `TOKEN_IDENT`, `TOKEN_LET`, `TOKEN_FN`, `TOKEN_RETURN`, `TOKEN_IF`, `TOKEN_ELSE`, `TOKEN_WHILE`, `TOKEN_FOR`, `TOKEN_BREAK`, `TOKEN_CONTINUE`, `TOKEN_AND`, `TOKEN_OR`, `TOKEN_NOT`, `TOKEN_IN`, `TOKEN_IMPORT`

**Operators:** `TOKEN_PLUS`, `TOKEN_MINUS`, `TOKEN_STAR`, `TOKEN_SLASH`, `TOKEN_PERCENT`, `TOKEN_POWER`, `TOKEN_ASSIGN`, `TOKEN_PLUS_ASSIGN`, `TOKEN_MINUS_ASSIGN`, `TOKEN_STAR_ASSIGN`, `TOKEN_SLASH_ASSIGN`, `TOKEN_PERCENT_ASSIGN`, `TOKEN_POWER_ASSIGN`

**Comparison:** `TOKEN_EQ`, `TOKEN_NEQ`, `TOKEN_LT`, `TOKEN_GT`, `TOKEN_LTE`, `TOKEN_GTE`

**Delimiters:** `TOKEN_LPAREN`, `TOKEN_RPAREN`, `TOKEN_LBRACE`, `TOKEN_RBRACE`, `TOKEN_LBRACKET`, `TOKEN_RBRACKET`, `TOKEN_COMMA`, `TOKEN_DOT`, `TOKEN_COLON`, `TOKEN_SEMICOLON`, `TOKEN_ARROW`, `TOKEN_FAT_ARROW`, `TOKEN_PIPE`

**Template Strings:** `TOKEN_INTERP_START`, `TOKEN_INTERP_MID`, `TOKEN_INTERP_END`, `TOKEN_TEMPLATE_STR`

**Special:** `TOKEN_EOF`, `TOKEN_NEWLINE`, `TOKEN_ILLEGAL`

### Functions

| Function | Signature | Description |
|----------|-----------|-------------|
| `NewToken` | `(typ TokenType, literal string, span Span) Token` | Constructs a new Token value. |
| `LookupIdent` | `(ident string) TokenType` | Returns the keyword token type for `ident`, or `TOKEN_IDENT` if it is not a keyword. |
| `IsKeyword` | `(s string) bool` | Reports whether `s` is a reserved keyword. |
| `IsOperator` | `(t TokenType) bool` | Reports whether `t` is an operator token. |
| `IsComparison` | `(t TokenType) bool` | Reports whether `t` is a comparison operator. |
| `IsLiteral` | `(t TokenType) bool` | Reports whether `t` is a literal token. |
| `Keywords` | `() map[string]TokenType` | Returns a copy of the keyword table. |

---

## pkg/lexer

Converts PrismLang source code into a stream of tokens.

### Types

| Type | Description |
|------|-------------|
| `Lexer` | The lexer. Holds the source string, current position, and accumulated tokens/errors. |

### Functions

| Function | Signature | Description |
|----------|-----------|-------------|
| `New` | `(source, filename string) *Lexer` | Creates a new Lexer for the given source text. |

### Methods on `*Lexer`

| Method | Signature | Description |
|--------|-----------|-------------|
| `Tokenize` | `() []token.Token` | Scans the entire source and returns the complete token slice (ending with `TOKEN_EOF`). |
| `Errors` | `() *errors.ErrorList` | Returns all lexer errors (unterminated strings, invalid characters, etc.). |

### Supported Lexical Features

- Single-line (`//`) and nested block (`/* */`) comments
- String literals with escape sequences (`\n`, `\t`, `\x`, `\u`, etc.)
- Template strings with interpolation (`` `hello ${name}` ``)
- Integer literals: decimal, hex (`0x`), binary (`0b`), octal (`0o`), with `_` separators
- Float literals with optional exponent (`1.5e10`)
- All PrismLang operators including compound assignment (`+=`, `-=`, `*=`, `/=`, `%=`, `**=`)

---

## pkg/ast

Abstract Syntax Tree node types and tree-walking utilities.

### Interfaces

| Interface | Description |
|-----------|-------------|
| `Node` | Base interface: `Span() token.Span`, `String() string`, `nodeMarker()`. |
| `Expr` | Expression node. Embeds `Node` and adds `exprMarker()`. |
| `Stmt` | Statement node. Embeds `Node` and adds `stmtMarker()`. |

### Expression Nodes

| Type | Fields | Description |
|------|--------|-------------|
| `IntLiteral` | `Value int64` | Integer literal. |
| `FloatLiteral` | `Value float64` | Floating-point literal. |
| `BoolLiteral` | `Value bool` | Boolean literal (`true`/`false`). |
| `StringLiteral` | `Value string` | String literal. |
| `NilLiteral` | — | The `nil` literal. |
| `Identifier` | `Name string` | A variable or function name reference. |
| `UnaryExpr` | `Op TokenType`, `Operand Expr` | Unary operation (`-x`, `not x`). |
| `BinaryExpr` | `Op TokenType`, `Left Expr`, `Right Expr` | Binary operation (`a + b`, `x and y`). |
| `CallExpr` | `Callee Expr`, `Args []Expr` | Function call. |
| `IndexExpr` | `Object Expr`, `Index Expr` | Index access (`arr[0]`). |
| `MemberExpr` | `Object Expr`, `Member string` | Member access (`obj.field`). |
| `ArrayLiteral` | `Elements []Expr` | Array literal (`[1, 2, 3]`). |
| `MapLiteral` | `Keys []Expr`, `Values []Expr` | Map literal (`{"a": 1}`). |
| `IfExpr` | `Condition Expr`, `Then *BlockStmt`, `Else Node` | If/else expression. `Else` is `*BlockStmt` or `*IfExpr`. |
| `FnExpr` | `Name string`, `Params []string`, `Body *BlockStmt` | Function expression (named or anonymous). |
| `AssignExpr` | `Target Expr`, `Op TokenType`, `Value Expr` | Assignment (`x = 1`, `x += 2`). |
| `TemplateLiteral` | `Parts []Expr` | Template string with interpolated expressions. |

### Statement Nodes

| Type | Fields | Description |
|------|--------|-------------|
| `LetStmt` | `Name string`, `Value Expr` | Variable declaration (`let x = ...`). |
| `ReturnStmt` | `Value Expr` (nullable) | Return statement. |
| `WhileStmt` | `Condition Expr`, `Body *BlockStmt` | While loop. |
| `ForStmt` | `Variable string`, `Iterable Expr`, `Body *BlockStmt` | For-in loop. |
| `BreakStmt` | — | Break out of a loop. |
| `ContinueStmt` | — | Continue to next loop iteration. |
| `ExprStmt` | `Expression Expr` | Expression used as a statement. |
| `BlockStmt` | `Stmts []Stmt` | Brace-delimited block. |

### Top-Level

| Type | Fields | Description |
|------|--------|-------------|
| `Program` | `Stmts []Stmt` | Root node representing a complete program. |

### Tree Utilities

| Function | Signature | Description |
|----------|-----------|-------------|
| `Walk` | `(node Node, visit func(Node) bool)` | Depth-first walk of the AST. Stops descending when `visit` returns `false`. |
| `CountNodes` | `(node Node) int` | Returns the total number of nodes in the tree. |

### Pretty Printer

| Type / Function | Signature | Description |
|-----------------|-----------|-------------|
| `Printer` | (struct) | Converts an AST back into indented PrismLang source. |
| `NewPrinter` | `() *Printer` | Creates a new Printer. |
| `Printer.Print` | `(node Node) string` | Serialises any AST node to formatted source code with 2-space indentation. |

---

## pkg/parser

Pratt-style recursive-descent parser that converts a token stream into an AST.

### Types

| Type | Description |
|------|-------------|
| `Parser` | The parser. Holds the token slice, cursor, error list, and loop-depth tracker. |

### Functions

| Function | Signature | Description |
|----------|-----------|-------------|
| `New` | `(tokens []token.Token) *Parser` | Creates a new Parser from a pre-lexed token slice. |
| `ParseSource` | `(source, filename string) (*ast.Program, *errors.ErrorList)` | Convenience: lexes + parses source code in one call, returning the AST and merged error list. |

### Methods on `*Parser`

| Method | Signature | Description |
|--------|-----------|-------------|
| `Parse` | `() *ast.Program` | Parses the token stream and returns the program AST. |
| `Errors` | `() *errors.ErrorList` | Returns parse errors (unexpected tokens, missing delimiters, etc.). |

### Parsing Details

- Pratt parser with 10 precedence levels (assign → call).
- Right-associative `**` (power) operator.
- Short-circuit `and`/`or` via specialised binary compilation.
- Supports trailing commas in arrays, maps, and argument lists.
- Automatic error recovery via `synchronize()`.

---

## pkg/optimizer

Multi-pass AST optimizer that runs before compilation.

### Types

| Type | Description |
|------|-------------|
| `Optimizer` | Holds the ordered pass list and cumulative statistics. |
| `Pass` | Interface for an optimisation pass: `Name() PassName`, `OptimizeExpr(Expr) (Expr, bool)`, `OptimizeStmt(Stmt) (Stmt, bool)`. |
| `PassName` | String alias identifying a pass (`"constant_fold"`, `"dead_code"`, `"strength_reduce"`, `"bool_simplify"`). |
| `Stats` | Counters: `ConstantsFolded`, `DeadCodeRemoved`, `StrengthReduced`, `BoolsSimplified`, `TotalOptimizations`. |

### Built-in Passes

| Pass Type | PassName | Description |
|-----------|----------|-------------|
| `ConstantFoldPass` | `constant_fold` | Evaluates constant integer, float, string, and boolean binary/unary expressions at compile time. |
| `StringFoldPass` | `constant_fold` | Folds string concatenation and eliminates empty-string additions. |
| `StrengthReducePass` | `strength_reduce` | Replaces expensive operations with cheaper equivalents (e.g. `x * 2` → `x + x`, `x ** 2` → `x * x`). |
| `AlgebraicSimplifyPass` | `strength_reduce` | Simplifies algebraic identities (`x - x` → `0`, `x / x` → `1`, short-circuit `and`/`or` with known booleans). |
| `DeadCodePass` | `dead_code` | Removes unreachable code (e.g. `while false { ... }`, constant-condition if branches). |
| `BoolSimplifyPass` | `bool_simplify` | Cancels double negation (`not not x` → `x`). |

### Functions

| Function | Signature | Description |
|----------|-----------|-------------|
| `New` | `() *Optimizer` | Creates an Optimizer with all built-in passes enabled. |
| `NewWithPasses` | `(passes ...Pass) *Optimizer` | Creates an Optimizer with only the specified passes. |

### Methods on `*Optimizer`

| Method | Signature | Description |
|--------|-----------|-------------|
| `Optimize` | `(program *ast.Program) *ast.Program` | Runs all passes over the AST and returns the optimised tree. |
| `Stats` | `() Stats` | Returns cumulative optimisation statistics. |

---

## pkg/compiler

Compiles an AST into bytecode for the PrismLang VM.

### Types

| Type | Description |
|------|-------------|
| `Compiler` | The bytecode compiler. Manages scopes, locals, upvalues, globals, and loop contexts. |
| `Opcode` | Byte-sized instruction opcode. |
| `Chunk` | Bytecode container: `Code []byte`, `Constants []interface{}`, `Lines []LineRun`, `Name`. |
| `FunctionObj` | Compiled function: `Chunk`, `Name`, `Arity`, `UpvalueCount`. |
| `UpvalueRef` | Upvalue reference: `Index int`, `IsLocal bool`. |
| `LineRun` | Run-length-encoded line info: `StartOffset`, `Line`. |

### Opcodes

| Category | Opcodes |
|----------|---------|
| Constants | `OpConstant`, `OpNil`, `OpTrue`, `OpFalse` |
| Arithmetic | `OpAdd`, `OpSub`, `OpMul`, `OpDiv`, `OpMod`, `OpPow`, `OpNeg` |
| Logic/Comparison | `OpNot`, `OpEq`, `OpNeq`, `OpLt`, `OpGt`, `OpLte`, `OpGte`, `OpAnd`, `OpOr` |
| Strings | `OpConcat` |
| Variables | `OpGetLocal`, `OpSetLocal`, `OpGetGlobal`, `OpSetGlobal` |
| Control Flow | `OpJump`, `OpJumpIfFalse`, `OpLoop` |
| Functions | `OpCall`, `OpReturn`, `OpReturnNil`, `OpClosure`, `OpGetUpvalue`, `OpSetUpvalue`, `OpCloseUpvalue` |
| Collections | `OpArray`, `OpMap`, `OpIndex`, `OpSetIndex`, `OpGetMember`, `OpSetMember` |
| Stack | `OpPop`, `OpDup` |
| I/O | `OpPrint` |
| Termination | `OpHalt` |

### Functions

| Function | Signature | Description |
|----------|-----------|-------------|
| `NewCompiler` | `() *Compiler` | Creates a compiler with builtins pre-registered in the global table. |
| `NewFunctionObj` | `(name string, arity int) *FunctionObj` | Creates a new compiled function object. |
| `NewChunk` | `(name string) *Chunk` | Creates a new empty bytecode chunk. |
| `CompileSource` | `(source, filename string) (*FunctionObj, *errors.ErrorList)` | Convenience: parse + compile in one call. |
| `BuiltinNames` | `() []string` | Returns the list of built-in function names. |
| `OpcodeOperandWidth` | `(op Opcode) int` | Returns the operand byte width (0 or 2) for an opcode. |

### Methods on `*Compiler`

| Method | Signature | Description |
|--------|-----------|-------------|
| `Compile` | `(program *ast.Program) *FunctionObj` | Compiles the AST into a top-level function. |
| `Errors` | `() *errors.ErrorList` | Returns compilation errors. |
| `Globals` | `() map[string]int` | Returns the global name → slot index mapping. |

### Methods on `*Chunk`

| Method | Signature | Description |
|--------|-----------|-------------|
| `Write` | `(b byte, line int) int` | Appends a raw byte. Returns the offset. |
| `WriteOp` | `(op Opcode, line int) int` | Appends an opcode byte. |
| `WriteOperand` | `(val uint16, line int)` | Appends a 16-bit big-endian operand. |
| `AddConstant` | `(val interface{}) int` | Adds a constant (deduplicating). Returns its index. |
| `ReadOperand` | `(offset int) uint16` | Reads a 16-bit operand at the given offset. |
| `PatchJump` | `(offset int)` | Back-patches a jump target at `offset`. |
| `GetLine` | `(offset int) int` | Returns the source line for a bytecode offset. |
| `Disassemble` | `() string` | Returns a human-readable disassembly of the chunk. |

---

## pkg/vm

Stack-based virtual machine that executes compiled PrismLang bytecode.

### Types

| Type | Description |
|------|-------------|
| `VM` | The virtual machine. Holds the value stack, call frames, globals, output buffer, and optional profiler. |
| `Value` | Tagged union representing any PrismLang runtime value. |
| `ValueType` | Integer enum: `ValNil`, `ValBool`, `ValInt`, `ValFloat`, `ValString`, `ValArray`, `ValMap`, `ValFunction`, `ValNativeFunc`, `ValClosure`. |
| `Closure` | A function object paired with its captured upvalues. |
| `Upvalue` | Captured variable reference (open or closed). |
| `NativeFunction` | `func(args []Value) Value` — signature for built-in functions. |
| `OrderedMap` | Insertion-ordered map used for PrismLang map values. |
| `CallFrame` | A single activation record: closure, instruction pointer, stack base. |
| `InstructionProfile` | Per-opcode execution counts and timing. |

### Constants

| Constant | Value | Description |
|----------|-------|-------------|
| `MaxStackSize` | 65536 | Hard stack limit. |
| `MaxCallFrames` | 256 | Maximum call depth. |
| `InitialStackSize` | 8192 | Pre-allocated stack slots. |

### Value Constructors

| Function | Signature | Description |
|----------|-----------|-------------|
| `IntVal` | `(v int64) Value` | Creates an integer value. |
| `FloatVal` | `(v float64) Value` | Creates a float value. |
| `StringVal` | `(v string) Value` | Creates a string value. |
| `BoolVal` | `(v bool) Value` | Creates a boolean value. |
| `ArrayVal` | `(elems []Value) Value` | Creates an array value. |
| `MapVal` | `(m *OrderedMap) Value` | Creates a map value. |
| `FunctionVal` | `(fn *compiler.FunctionObj) Value` | Wraps a compiled function. |
| `NativeFuncVal` | `(fn NativeFunction) Value` | Wraps a native Go function. |
| `ClosureVal` | `(cl *Closure) Value` | Wraps a closure. |

### Singleton Values

`NilValue`, `TrueValue`, `FalseValue`

### Methods on `Value`

| Method | Signature | Description |
|--------|-----------|-------------|
| `AsInt` | `() int64` | Extracts the int64 payload. |
| `AsFloat` | `() float64` | Extracts the float64 payload. |
| `AsBool` | `() bool` | Extracts the bool payload. |
| `AsString` | `() string` | Extracts the string payload. |
| `AsNumber` | `() float64` | Converts int or float to float64. |
| `AsArray` | `() []Value` | Extracts the array slice. |
| `AsMap` | `() *OrderedMap` | Extracts the ordered map. |
| `AsClosure` | `() *Closure` | Extracts the closure. |
| `AsNativeFunc` | `() NativeFunction` | Extracts the native function. |
| `IsTruthy` | `() bool` | PrismLang truthiness (nil, false, 0, empty string/array are falsy). |
| `Equals` | `(other Value) bool` | Structural equality with numeric coercion. |
| `String` | `() string` | Human-readable representation. |

### VM Functions

| Function | Signature | Description |
|----------|-----------|-------------|
| `New` | `() *VM` | Creates a new VM with default stack and frame sizes. |

### Methods on `*VM`

| Method | Signature | Description |
|--------|-----------|-------------|
| `Run` | `(fn *compiler.FunctionObj) (Value, error)` | Executes a compiled function and returns the result. |
| `Output` | `() []string` | Returns all strings produced by `print`/`println` calls. |
| `EnableProfiling` | `()` | Turns on per-opcode timing. |
| `Profile` | `() *InstructionProfile` | Returns the profiling data (nil if profiling is disabled). |

### Methods on `*OrderedMap`

| Method | Signature | Description |
|--------|-----------|-------------|
| `Set` | `(key, value Value)` | Inserts or updates a key-value pair. |
| `Get` | `(key Value) (Value, bool)` | Looks up a key. Returns `(value, true)` or `(NilValue, false)`. |
| `Delete` | `(key Value) bool` | Removes a key. Returns whether it existed. |
| `Len` | `() int` | Returns the number of entries. |
| `Keys` | `() []Value` | Returns a copy of all keys in insertion order. |
| `Values` | `() []Value` | Returns a copy of all values in insertion order. |
| `Contains` | `(key Value) bool` | Reports whether the key exists. |

### Built-in Functions (50+)

The VM registers the following builtins automatically:

**I/O:** `print`, `println`

**Core:** `len`, `str`, `int`, `float`, `type`

**Collections:** `push`, `pop`, `keys`, `values`, `contains`, `sort`, `reverse`, `range`, `slice`

**Higher-Order:** `map`, `filter`, `reduce`, `find`, `indexOf`, `every`, `some`, `flat`

**Type Checking:** `isInt`, `isFloat`, `isString`, `isBool`, `isNil`, `isArray`, `isMap`, `isFunction`

**Conversion:** `toInt`, `toFloat`, `toString`

**String:** `join`, `split`, `replace`, `trim`, `upper`, `lower`, `charAt`, `startsWith`, `endsWith`

**Math:** `abs`, `max`, `min`, `floor`, `ceil`, `round`, `sqrt`, `pow`, `log`

**Map:** `hasKey`, `merge`, `entries`

**Control:** `assert`, `panic`

---

## pkg/errors

Structured error handling with severity levels, compilation phases, and source-location formatting.

### Types

| Type | Description |
|------|-------------|
| `PrismError` | A single error: `Message`, `Span`, `Severity`, `Phase`, optional `Hint` and wrapped `cause`. |
| `ErrorList` | An ordered collection of errors and warnings with query/filter helpers. |
| `Severity` | `SeverityError`, `SeverityWarning`, `SeverityHint`. |
| `Phase` | `PhaseLexer`, `PhaseParser`, `PhaseTypeChecker`, `PhaseCompiler`, `PhaseRuntime`, `PhaseOptimizer`. |

### Functions

| Function | Signature | Description |
|----------|-----------|-------------|
| `NewError` | `(phase Phase, span token.Span, msg string) *PrismError` | Creates an error-severity diagnostic. |
| `NewWarning` | `(phase Phase, span token.Span, msg string) *PrismError` | Creates a warning-severity diagnostic. |
| `Errorf` | `(phase Phase, span token.Span, format string, args ...interface{}) *PrismError` | Printf-style error constructor. |
| `NewErrorList` | `() *ErrorList` | Creates an empty error list. |
| `FormatSourceError` | `(source string, err *PrismError) string` | Renders an error with the offending source line and caret underline. |
| `FormatSourceErrorLines` | `(lines []string, err *PrismError) string` | Same as above but accepts pre-split lines. |

### Methods on `*PrismError`

| Method | Signature | Description |
|--------|-----------|-------------|
| `Error` | `() string` | Implements the `error` interface. |
| `Unwrap` | `() error` | Returns the wrapped cause (for `errors.Is`/`As`). |
| `WithHint` | `(hint string) *PrismError` | Attaches a hint message. |
| `WithCause` | `(cause error) *PrismError` | Wraps an underlying error. |

### Methods on `*ErrorList`

| Method | Signature | Description |
|--------|-----------|-------------|
| `Add` | `(err *PrismError)` | Appends a diagnostic. |
| `AddError` | `(phase Phase, span token.Span, msg string)` | Shorthand for adding an error. |
| `AddWarning` | `(phase Phase, span token.Span, msg string)` | Shorthand for adding a warning. |
| `HasErrors` | `() bool` | Reports whether any error-severity entries exist. |
| `Errors` | `() []*PrismError` | Returns only error-severity entries. |
| `Warnings` | `() []*PrismError` | Returns only warning-severity entries. |
| `All` | `() []*PrismError` | Returns all entries regardless of severity. |
| `Len` | `() int` | Total number of diagnostics. |
| `ErrorCount` | `() int` | Number of errors. |
| `WarningCount` | `() int` | Number of warnings. |
| `Clear` | `()` | Removes all entries. |
| `Merge` | `(other *ErrorList)` | Copies all entries from another list. |
| `Format` | `() string` | Multi-line string of all diagnostics. |

---

## Quick Start Example

```go
package main

import (
    "fmt"
    "github.com/Mustafa4ngin/PrismLang/pkg/compiler"
    "github.com/Mustafa4ngin/PrismLang/pkg/vm"
)

func main() {
    source := `let x = 10 + 20
println(x)`

    fn, errs := compiler.CompileSource(source, "example.prism")
    if errs.HasErrors() {
        fmt.Println(errs.Format())
        return
    }

    machine := vm.New()
    result, err := machine.Run(fn)
    if err != nil {
        fmt.Println("Runtime error:", err)
        return
    }

    fmt.Println("Result:", result)
    fmt.Println("Output:", machine.Output())
}
```