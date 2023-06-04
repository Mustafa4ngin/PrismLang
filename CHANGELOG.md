# Changelog

All notable changes to PrismLang are documented in this file.

## [0.3.0] - 2025-08-15

### Added
- 35 new builtin functions: type checking, conversions, array/string/math/map ops
- Template string interpolation with `${expr}` syntax
- Nil coalescing operator `??` for default value fallback
- Compound assignment operators `%=` and `**=`
- Rich member access: `.first`, `.last`, `.reversed`, `.chars`, `.isEmpty`
- Bytecode serialization — save and load compiled programs
- Instruction profiler for VM performance analysis
- Stack trace on runtime errors showing function call chain
- Source code linter with 4 rules: unused-var, unreachable, empty-block, shadowing
- Code formatter with configurable style
- AST pretty-printer for readable source output
- REPL persistent command history with search
- Sorting algorithms library: quicksort, mergesort, insertion, selection, bubble
- Random number generation library
- Comprehensive benchmark suite (12 benchmarks)
- Language specification document
- 5 example programs: sorting, calculator, data processing, closures, recursion

### Changed
- OrderedMap uses hash-indexed lookup (O(1) vs O(n))
- VM stack is dynamic slice (192KB vs 1.5MB default)
- GC references stored as map (O(1) add/remove vs O(n))
- MemoryPool cleans up freed allocations immediately
- Compiler uses hash map for local variable resolution
- Constant pool deduplicates identical values
- Line info uses run-length encoding (8x memory reduction)
- ErrorList uses O(1) HasErrors flag and pre-classified lists
- Type factory functions return cached singletons

## [0.2.0] - 2025-04-20

### Added
- Optimizer: constant folding, dead code elimination, strength reduction
- Type checker with basic type inference
- For-in loops for array iteration
- Break and continue statements
- Array and map literal syntax
- Member access (`.length`, `.upper`, `.lower`, `.trim`)
- Compound assignment operators (`+=`, `-=`, `*=`, `/=`)
- REPL with multi-line editing and command system
- Standard library: collections, math, strings
- Integration test suite
- Benchmark test suite

## [0.1.0] - 2024-11-10

### Added
- Initial release
- Lexer with full token support (keywords, operators, literals)
- Parser with Pratt parsing for operator precedence
- AST node types for all language constructs
- Bytecode compiler targeting stack-based VM
- Virtual machine with 34 opcodes
- Functions as first-class values with closures
- If/else expressions and while loops
- Array and map data types
- 22 builtin functions (print, len, push, pop, sort, etc.)
- REPL (Read-Eval-Print Loop)
- Error reporting with source location
- Example programs
- Comprehensive documentation