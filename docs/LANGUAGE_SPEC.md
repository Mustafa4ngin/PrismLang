# PrismLang Language Specification

## 1. Lexical Structure

### 1.1 Comments
```
// single line comment
/* block comment */
/* nested /* block */ comments */
```

### 1.2 Keywords
```
let fn return if else while for break continue
true false nil and or not in import
```

### 1.3 Operators
```
Arithmetic:   + - * / % **
Comparison:   == != < > <= >=
Logical:      and or not
Assignment:   = += -= *= /= %= **=
```

### 1.4 Literals
```
Integers:     42, 0xFF, 0b1010, 0o77, 1_000_000
Floats:       3.14, 1e10, 2.5e-3
Strings:      "hello", 'world'
Template:     `hello ${name}`
Booleans:     true, false
Nil:          nil
Arrays:       [1, 2, 3]
Maps:         {"key": "value"}
```

## 2. Types

PrismLang has 7 value types:
- `int` — 64-bit signed integer
- `float` — 64-bit IEEE 754 floating point
- `bool` — true or false
- `string` — immutable UTF-8 string
- `nil` — absence of value
- `array` — ordered collection of values
- `map` — ordered key-value pairs

## 3. Variables

```prism
let x = 42          // variable binding
x = 100             // reassignment
x += 10             // compound assignment
```

## 4. Functions

```prism
fn add(a, b) {
    return a + b
}

// Functions are first-class values
let double = fn(x) { return x * 2 }

// Closures capture enclosing scope
fn counter() {
    let n = 0
    return fn() {
        n = n + 1
        return n
    }
}
```

## 5. Control Flow

### 5.1 If/Else
```prism
if condition {
    // then
} else if other {
    // else if
} else {
    // else
}

// If as expression
let result = if x > 0 { "positive" } else { "non-positive" }
```

### 5.2 While Loop
```prism
while condition {
    // body
    break       // exit loop
    continue    // skip to next iteration
}
```

### 5.3 For-In Loop
```prism
for item in [1, 2, 3] {
    print(item)
}
```

## 6. String Interpolation

```prism
let name = "world"
let greeting = `hello ${name}!`
let computed = `sum is ${1 + 2}`
```

## 7. Builtin Functions

### Type Checking
`isInt(v)`, `isFloat(v)`, `isString(v)`, `isBool(v)`, `isNil(v)`, `isArray(v)`, `isMap(v)`, `isFunction(v)`

### Type Conversion
`int(v)`, `float(v)`, `str(v)`, `toInt(v)`, `toFloat(v)`, `toString(v)`

### I/O
`print(args...)`, `println(args...)`, `type(v)`, `len(v)`

### Array Operations
`push(arr, val)`, `pop(arr)`, `sort(arr)`, `reverse(arr)`, `contains(arr, val)`, `range(n)`, `slice(arr, start, end)`, `find(arr, fn)`, `indexOf(arr, val)`, `every(arr, fn)`, `some(arr, fn)`, `flat(arr)`, `map(arr, fn)`, `filter(arr, fn)`, `reduce(arr, init, fn)`

### String Operations
`join(arr, sep)`, `split(str, sep)`, `replace(str, old, new)`, `trim(str)`, `upper(str)`, `lower(str)`, `charAt(str, idx)`, `startsWith(str, prefix)`, `endsWith(str, suffix)`

### Math Operations
`abs(n)`, `max(a, b)`, `min(a, b)`, `floor(n)`, `ceil(n)`, `round(n)`, `sqrt(n)`, `pow(base, exp)`, `log(n)`

### Map Operations
`keys(m)`, `values(m)`, `hasKey(m, k)`, `merge(m1, m2, ...)`, `entries(m)`

### Error Handling
`assert(cond, msg?)`, `panic(msg)`

## 8. Member Access

```prism
[1, 2, 3].length       // 3
"hello".length          // 5
"hello".upper           // "HELLO"
"hello".lower           // "hello"
"  hi  ".trim           // "hi"
{"a": 1}.length         // 1
```

## 9. Compilation Pipeline

```
Source → Lexer → Tokens → Parser → AST → Type Checker → Optimizer → Compiler → Bytecode → VM
```

The optimizer performs:
- Constant folding (arithmetic, string concat, boolean)
- Dead code elimination (unreachable branches, false while loops)
- Strength reduction (multiply by 0/1/2, add/sub 0, power 0/1/2)
- Boolean simplification (double negation)