# PrismLang Tutorial — Getting Started

## Hello World

```prism
print("Hello, World!")
```

Run it:
```bash
prism run hello.prism
```

## Variables

```prism
let name = "PrismLang"
let version = 0.3
let isAwesome = true

print(name)         // PrismLang
print(version)      // 0.3
print(isAwesome)    // true
```

## Arithmetic

```prism
let x = 10
let y = 3

print(x + y)   // 13
print(x - y)   // 7
print(x * y)   // 30
print(x / y)   // 3
print(x % y)   // 1
print(x ** y)  // 1000

// Compound assignment
x += 5         // x is now 15
x *= 2         // x is now 30
```

## Functions

```prism
fn greet(name) {
  return "Hello, " + name + "!"
}

print(greet("World"))  // Hello, World!

// Functions are first-class values
fn apply(f, x) {
  return f(x)
}

fn double(n) { return n * 2 }
print(apply(double, 5))  // 10
```

## Closures

```prism
fn multiplier(factor) {
  fn multiply(x) {
    return x * factor
  }
  return multiply(10)
}

print(multiplier(3))  // 30
```

## Control Flow

```prism
// If/else
fn classify(n) {
  if n > 0 {
    return "positive"
  } else if n < 0 {
    return "negative"
  } else {
    return "zero"
  }
}

// While loop
fn sum(n) {
  let total = 0
  let i = 1
  while i <= n {
    total = total + i
    i = i + 1
  }
  return total
}

print(sum(100))  // 5050
```

## Arrays

```prism
let fruits = ["apple", "banana", "cherry"]

print(fruits[0])      // apple
print(fruits[-1])     // cherry
print(len(fruits))    // 3
print(fruits.first)   // apple
print(fruits.last)    // cherry

// Array methods
let sorted = sort([3, 1, 2])       // [1, 2, 3]
let reversed = reverse([1, 2, 3])  // [3, 2, 1]
```

## Maps

```prism
let person = {
  "name": "Alice",
  "age": 30,
  "city": "NYC"
}

print(person["name"])    // Alice
print(person.length)     // 3
print(hasKey(person, "age"))  // true

// Merge maps
let extra = {"email": "alice@example.com"}
let full = merge(person, extra)
```

## String Operations

```prism
let s = "Hello, World!"

print(upper(s))         // HELLO, WORLD!
print(lower(s))         // hello, world!
print(trim("  hi  "))   // hi
print(split(s, ", "))   // ["Hello", "World!"]
print(replace(s, "World", "PrismLang"))

// Member access
print(s.length)     // 13
print(s.upper)      // HELLO, WORLD!
print(s.chars)      // ["H", "e", "l", ...]
```

## Type Checking

```prism
print(isInt(42))        // true
print(isString("hi"))   // true
print(isArray([1,2]))   // true
print(isNil(nil))       // true
print(type(42))         // int
print(type("hi"))       // string
```

## Error Handling

```prism
// Division by zero returns nil
let result = 10 / 0    // nil

// Nil coalescing for defaults
let value = result ?? 0  // 0

// Assertions
assert(1 + 1 == 2, "math is broken")
```

## Recursion

```prism
fn fibonacci(n) {
  if n <= 1 { return n }
  return fibonacci(n - 1) + fibonacci(n - 2)
}

fn factorial(n) {
  if n <= 1 { return 1 }
  return n * factorial(n - 1)
}

print(fibonacci(10))  // 55
print(factorial(10))  // 3628800
```

## REPL

Start the interactive REPL:
```bash
prism repl
```

Available commands:
- `:help` — show help
- `:quit` — exit REPL
- `:clear` — clear history
- `:history` — show input history
- `:version` — show version