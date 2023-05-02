package stdlib

import "math"

func Abs(x float64) float64    { return math.Abs(x) }
func Floor(x float64) float64  { return math.Floor(x) }
func Ceil(x float64) float64   { return math.Ceil(x) }
func Round(x float64) float64  { return math.Round(x) }
func Sqrt(x float64) float64   { return math.Sqrt(x) }
func Pow(x, y float64) float64 { return math.Pow(x, y) }
func Log(x float64) float64    { return math.Log(x) }
func Log2(x float64) float64   { return math.Log2(x) }
func Log10(x float64) float64  { return math.Log10(x) }
func Sin(x float64) float64    { return math.Sin(x) }
func Cos(x float64) float64    { return math.Cos(x) }
func Tan(x float64) float64    { return math.Tan(x) }
func Exp(x float64) float64    { return math.Exp(x) }

func Max(a, b float64) float64 {
	if a >= b { return a }
	return b
}

func Min(a, b float64) float64 {
	if a <= b { return a }
	return b
}

func Clamp(x, lo, hi float64) float64 {
	if x < lo { return lo }
	if x > hi { return hi }
	return x
}

func Lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func InverseLerp(a, b, v float64) float64 {
	if b == a { return 0 }
	return (v - a) / (b - a)
}

func GCD(a, b int64) int64 {
	if a < 0 { a = -a }
	if b < 0 { b = -b }
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func LCM(a, b int64) int64 {
	if a == 0 || b == 0 { return 0 }
	g := GCD(a, b)
	return (a / g) * b
}

func IsPrime(n int64) bool {
	if n < 2 { return false }
	if n < 4 { return true }
	if n%2 == 0 || n%3 == 0 { return false }
	for i := int64(5); i*i <= n; i += 6 {
		if n%i == 0 || n%(i+2) == 0 { return false }
	}
	return true
}

func Fibonacci(n int) []int64 {
	if n <= 0 { return []int64{} }
	if n == 1 { return []int64{0} }
	result := make([]int64, n)
	result[0] = 0
	result[1] = 1
	for i := 2; i < n; i++ {
		result[i] = result[i-1] + result[i-2]
	}
	return result
}

func Factorial(n int64) int64 {
	if n <= 1 { return 1 }
	result := int64(1)
	for i := int64(2); i <= n; i++ {
		result *= i
	}
	return result
}

const Pi = math.Pi
const E = math.E
const MaxFloat = math.MaxFloat64
const MinFloat = math.SmallestNonzeroFloat64
var Inf = math.Inf(1)
const NaN = 0.0 // placeholder, use math.NaN() directly

func IsNaN(x float64) bool { return math.IsNaN(x) }
func IsInf(x float64) bool { return math.IsInf(x, 0) }