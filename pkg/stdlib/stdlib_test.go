package stdlib

import (
	"math"
	"testing"
)

// --- Math tests ---

func TestAbs(t *testing.T) {
	if Abs(-5) != 5 { t.Error("abs(-5) should be 5") }
	if Abs(5) != 5 { t.Error("abs(5) should be 5") }
	if Abs(0) != 0 { t.Error("abs(0) should be 0") }
}

func TestFloor(t *testing.T)  { if Floor(3.7) != 3 { t.Error("floor(3.7)") } }
func TestCeil(t *testing.T)   { if Ceil(3.2) != 4 { t.Error("ceil(3.2)") } }
func TestRound(t *testing.T)  { if Round(3.5) != 4 { t.Error("round(3.5)") } }
func TestSqrt(t *testing.T)   { if Sqrt(16) != 4 { t.Error("sqrt(16)") } }
func TestLog(t *testing.T)    { if math.Abs(Log(math.E)-1) > 1e-10 { t.Error("log(e)") } }
func TestSin(t *testing.T)    { if math.Abs(Sin(0)) > 1e-10 { t.Error("sin(0)") } }
func TestCos(t *testing.T)    { if math.Abs(Cos(0)-1) > 1e-10 { t.Error("cos(0)") } }
func TestExp(t *testing.T)    { if math.Abs(Exp(0)-1) > 1e-10 { t.Error("exp(0)") } }

func TestMaxMin(t *testing.T) {
	if Max(3, 5) != 5 { t.Error("max(3,5)") }
	if Min(3, 5) != 3 { t.Error("min(3,5)") }
}

func TestClamp(t *testing.T) {
	if Clamp(5, 0, 10) != 5 { t.Error("clamp(5,0,10)") }
	if Clamp(-1, 0, 10) != 0 { t.Error("clamp(-1,0,10)") }
	if Clamp(15, 0, 10) != 10 { t.Error("clamp(15,0,10)") }
}

func TestLerp(t *testing.T) {
	if Lerp(0, 10, 0.5) != 5 { t.Error("lerp(0,10,0.5)") }
	if Lerp(0, 10, 0) != 0 { t.Error("lerp start") }
	if Lerp(0, 10, 1) != 10 { t.Error("lerp end") }
}

func TestInverseLerp(t *testing.T) {
	if InverseLerp(0, 10, 5) != 0.5 { t.Error("ilerp") }
}

func TestGCD(t *testing.T) {
	if GCD(12, 8) != 4 { t.Error("gcd(12,8)") }
	if GCD(7, 3) != 1 { t.Error("gcd(7,3)") }
	if GCD(0, 5) != 5 { t.Error("gcd(0,5)") }
}

func TestLCM(t *testing.T) {
	if LCM(4, 6) != 12 { t.Error("lcm(4,6)") }
	if LCM(0, 5) != 0 { t.Error("lcm(0,5)") }
}

func TestIsPrime(t *testing.T) {
	primes := []int64{2, 3, 5, 7, 11, 13, 97}
	for _, p := range primes {
		if !IsPrime(p) { t.Errorf("%d should be prime", p) }
	}
	nonPrimes := []int64{0, 1, 4, 9, 15, 100}
	for _, n := range nonPrimes {
		if IsPrime(n) { t.Errorf("%d should not be prime", n) }
	}
}

func TestFibonacci(t *testing.T) {
	fib := Fibonacci(7)
	expected := []int64{0, 1, 1, 2, 3, 5, 8}
	if len(fib) != len(expected) { t.Fatalf("len") }
	for i, v := range expected {
		if fib[i] != v { t.Errorf("fib[%d]=%d, want %d", i, fib[i], v) }
	}
}

func TestFactorial(t *testing.T) {
	if Factorial(5) != 120 { t.Error("5!") }
	if Factorial(0) != 1 { t.Error("0!") }
	if Factorial(1) != 1 { t.Error("1!") }
}

func TestIsNaN(t *testing.T) { if !IsNaN(math.NaN()) { t.Error("nan") } }
func TestIsInf(t *testing.T) { if !IsInf(math.Inf(1)) { t.Error("inf") } }

// --- String tests ---

func TestToUpper(t *testing.T) {
	if ToUpper("hello") != "HELLO" { t.Error("upper") }
}
func TestToLower(t *testing.T) {
	if ToLower("HELLO") != "hello" { t.Error("lower") }
}
func TestTrimSpace(t *testing.T) {
	if TrimSpace("  hi  ") != "hi" { t.Error("trim") }
}
func TestContainsStr(t *testing.T) {
	if !Contains("hello world", "world") { t.Error("contains") }
	if Contains("hello", "xyz") { t.Error("not contains") }
}
func TestHasPrefix(t *testing.T) {
	if !HasPrefix("hello", "hel") { t.Error("prefix") }
}
func TestHasSuffix(t *testing.T) {
	if !HasSuffix("hello", "llo") { t.Error("suffix") }
}
func TestIndexOf(t *testing.T) {
	if IndexOf("hello", "ll") != 2 { t.Error("indexOf") }
	if IndexOf("hello", "xyz") != -1 { t.Error("indexOf missing") }
}
func TestSplit(t *testing.T) {
	parts := Split("a,b,c", ",")
	if len(parts) != 3 { t.Error("split len") }
}
func TestJoin(t *testing.T) {
	if Join([]string{"a", "b", "c"}, "-") != "a-b-c" { t.Error("join") }
}
func TestRepeat(t *testing.T) {
	if Repeat("ab", 3) != "ababab" { t.Error("repeat") }
}
func TestReverseStr(t *testing.T) {
	if Reverse("hello") != "olleh" { t.Error("reverse") }
}
func TestIsPalindrome(t *testing.T) {
	if !IsPalindrome("racecar") { t.Error("palindrome") }
	if !IsPalindrome("A man a plan a canal Panama") { t.Error("palindrome spaces") }
	if IsPalindrome("hello") { t.Error("not palindrome") }
}
func TestIsAlpha(t *testing.T) {
	if !IsAlpha("hello") { t.Error("alpha") }
	if IsAlpha("hello123") { t.Error("not alpha") }
	if IsAlpha("") { t.Error("empty alpha") }
}
func TestIsDigit(t *testing.T) {
	if !IsDigit("12345") { t.Error("digit") }
	if IsDigit("123a") { t.Error("not digit") }
}
func TestPadLeft(t *testing.T) {
	if PadLeft("42", 5, '0') != "00042" { t.Error("pad left") }
}
func TestPadRight(t *testing.T) {
	if PadRight("hi", 5, '.') != "hi..." { t.Error("pad right") }
}
func TestCenter(t *testing.T) {
	result := Center("hi", 6, '*')
	if result != "**hi**" { t.Errorf("center: got %q", result) }
}
func TestTruncate(t *testing.T) {
	if Truncate("hello world", 8, "...") != "hello..." { t.Error("truncate") }
	if Truncate("hi", 10, "...") != "hi" { t.Error("no truncate") }
}
func TestCharAt(t *testing.T) {
	if CharAt("hello", 0) != "h" { t.Error("charAt 0") }
	if CharAt("hello", -1) != "o" { t.Error("charAt -1") }
	if CharAt("hello", 10) != "" { t.Error("charAt oob") }
}
func TestSubstring(t *testing.T) {
	if Substring("hello", 1, 4) != "ell" { t.Error("substring") }
}
func TestCount(t *testing.T) {
	if Count("banana", "an") != 2 { t.Error("count") }
}
func TestReplaceAll(t *testing.T) {
	if ReplaceAll("hello world", "o", "0") != "hell0 w0rld" { t.Error("replaceAll") }
}

// --- Collection tests ---

func TestIntSliceSum(t *testing.T) {
	if IntSliceSum([]int64{1, 2, 3, 4, 5}) != 15 { t.Error("sum") }
	if IntSliceSum([]int64{}) != 0 { t.Error("empty sum") }
}

func TestIntSliceProduct(t *testing.T) {
	if IntSliceProduct([]int64{1, 2, 3, 4}) != 24 { t.Error("product") }
}

func TestIntSliceMaxMin(t *testing.T) {
	arr := []int64{3, 1, 4, 1, 5, 9}
	mx, ok := IntSliceMax(arr)
	if !ok || mx != 9 { t.Error("max") }
	mn, ok := IntSliceMin(arr)
	if !ok || mn != 1 { t.Error("min") }
}

func TestIntSliceSort(t *testing.T) {
	sorted := IntSliceSort([]int64{3, 1, 2})
	if sorted[0] != 1 || sorted[1] != 2 || sorted[2] != 3 { t.Error("sort") }
}

func TestIntSliceReverse(t *testing.T) {
	rev := IntSliceReverse([]int64{1, 2, 3})
	if rev[0] != 3 || rev[2] != 1 { t.Error("reverse") }
}

func TestIntSliceUnique(t *testing.T) {
	uniq := IntSliceUnique([]int64{1, 2, 2, 3, 3, 3})
	if len(uniq) != 3 { t.Error("unique") }
}

func TestIntSliceContains(t *testing.T) {
	if !IntSliceContains([]int64{1, 2, 3}, 2) { t.Error("contains") }
	if IntSliceContains([]int64{1, 2, 3}, 4) { t.Error("not contains") }
}

func TestIntSliceIndexOf(t *testing.T) {
	if IntSliceIndexOf([]int64{10, 20, 30}, 20) != 1 { t.Error("indexOf") }
	if IntSliceIndexOf([]int64{10, 20, 30}, 40) != -1 { t.Error("not found") }
}

func TestIntSliceCount(t *testing.T) {
	if IntSliceCount([]int64{1, 2, 2, 3, 2}, 2) != 3 { t.Error("count") }
}

func TestIntSliceFilter(t *testing.T) {
	result := IntSliceFilter([]int64{1, 2, 3, 4, 5}, func(v int64) bool { return v%2 == 0 })
	if len(result) != 2 { t.Error("filter") }
}

func TestIntSliceMap(t *testing.T) {
	result := IntSliceMap([]int64{1, 2, 3}, func(v int64) int64 { return v * 2 })
	if result[0] != 2 || result[1] != 4 || result[2] != 6 { t.Error("map") }
}

func TestIntSliceReduce(t *testing.T) {
	result := IntSliceReduce([]int64{1, 2, 3, 4}, 0, func(a, b int64) int64 { return a + b })
	if result != 10 { t.Error("reduce") }
}

func TestIntSliceChunk(t *testing.T) {
	chunks := IntSliceChunk([]int64{1, 2, 3, 4, 5}, 2)
	if len(chunks) != 3 { t.Error("chunk count") }
	if len(chunks[2]) != 1 { t.Error("last chunk") }
}

func TestIntSliceZip(t *testing.T) {
	result := IntSliceZip([]int64{1, 2, 3}, []int64{4, 5})
	if len(result) != 2 { t.Error("zip len") }
	if result[0] != [2]int64{1, 4} { t.Error("zip[0]") }
}

func TestIntSliceRotate(t *testing.T) {
	result := IntSliceRotate([]int64{1, 2, 3, 4, 5}, 2)
	if result[0] != 4 || result[4] != 3 { t.Errorf("rotate: %v", result) }
}

func TestIntSliceBinarySearch(t *testing.T) {
	if IntSliceBinarySearch([]int64{1, 3, 5, 7, 9}, 5) != 2 { t.Error("bsearch found") }
	if IntSliceBinarySearch([]int64{1, 3, 5, 7, 9}, 4) != -1 { t.Error("bsearch not found") }
}

func TestStringSet(t *testing.T) {
	s := NewStringSet()
	s.Add("a")
	s.Add("b")
	s.Add("c")
	if s.Len() != 3 { t.Error("set len") }
	if !s.Contains("a") { t.Error("contains a") }
	s.Remove("a")
	if s.Contains("a") { t.Error("removed a") }
	if s.Len() != 2 { t.Error("after remove") }
}

func TestStringSetUnion(t *testing.T) {
	a := NewStringSet()
	a.Add("1"); a.Add("2")
	b := NewStringSet()
	b.Add("2"); b.Add("3")
	u := a.Union(b)
	if u.Len() != 3 { t.Error("union") }
}

func TestStringSetIntersection(t *testing.T) {
	a := NewStringSet()
	a.Add("1"); a.Add("2")
	b := NewStringSet()
	b.Add("2"); b.Add("3")
	i := a.Intersection(b)
	if i.Len() != 1 { t.Error("intersection") }
}

func TestStringSetDifference(t *testing.T) {
	a := NewStringSet()
	a.Add("1"); a.Add("2")
	b := NewStringSet()
	b.Add("2"); b.Add("3")
	d := a.Difference(b)
	if d.Len() != 1 { t.Error("difference") }
	if !d.Contains("1") { t.Error("diff contains 1") }
}