package stdlib

import "testing"

func TestCompose(t *testing.T) {
	double := func(x int64) int64 { return x * 2 }
	inc := func(x int64) int64 { return x + 1 }
	f := Compose(double, inc) // double(inc(x))
	if f(5) != 12 {
		t.Errorf("Compose(double, inc)(5) = %d, want 12", f(5))
	}
}

func TestPipe(t *testing.T) {
	double := func(x int64) int64 { return x * 2 }
	inc := func(x int64) int64 { return x + 1 }
	result := Pipe(5, inc, double) // double(inc(5)) = 12
	if result != 12 {
		t.Errorf("Pipe(5, inc, double) = %d, want 12", result)
	}
}

func TestMapInts(t *testing.T) {
	result := MapInts([]int64{1, 2, 3}, func(x int64) int64 { return x * x })
	if len(result) != 3 || result[0] != 1 || result[1] != 4 || result[2] != 9 {
		t.Errorf("MapInts = %v", result)
	}
}

func TestFilterInts(t *testing.T) {
	result := FilterInts([]int64{1, 2, 3, 4, 5}, func(x int64) bool { return x%2 == 0 })
	if len(result) != 2 || result[0] != 2 || result[1] != 4 {
		t.Errorf("FilterInts = %v", result)
	}
}

func TestReduceInts(t *testing.T) {
	result := ReduceInts([]int64{1, 2, 3, 4, 5}, 0, func(a, b int64) int64 { return a + b })
	if result != 15 {
		t.Errorf("ReduceInts = %d", result)
	}
}

func TestAny(t *testing.T) {
	if !Any([]int64{1, 2, 3}, func(x int64) bool { return x > 2 }) {
		t.Error("Any should find > 2")
	}
	if Any([]int64{1, 2, 3}, func(x int64) bool { return x > 5 }) {
		t.Error("Any should not find > 5")
	}
}

func TestAll(t *testing.T) {
	if !All([]int64{2, 4, 6}, func(x int64) bool { return x%2 == 0 }) {
		t.Error("All should be even")
	}
	if All([]int64{2, 3, 6}, func(x int64) bool { return x%2 == 0 }) {
		t.Error("Not all even")
	}
}

func TestNone(t *testing.T) {
	if !None([]int64{1, 2, 3}, func(x int64) bool { return x > 5 }) {
		t.Error("None should be true")
	}
}

func TestCountIf(t *testing.T) {
	c := CountIf([]int64{1, 2, 3, 4, 5}, func(x int64) bool { return x%2 == 0 })
	if c != 2 {
		t.Errorf("Count = %d", c)
	}
}

func TestPartition(t *testing.T) {
	evens, odds := Partition([]int64{1, 2, 3, 4, 5}, func(x int64) bool { return x%2 == 0 })
	if len(evens) != 2 || len(odds) != 3 {
		t.Errorf("Partition: evens=%d odds=%d", len(evens), len(odds))
	}
}

func TestGroupBy(t *testing.T) {
	groups := GroupBy([]int64{1, 2, 3, 4, 5, 6}, func(x int64) int64 { return x % 3 })
	if len(groups) != 3 {
		t.Errorf("GroupBy: %d groups", len(groups))
	}
}

func TestIdentity(t *testing.T) {
	if Identity(42) != 42 { t.Error("Identity(42)") }
	if Identity("hi") != "hi" { t.Error("Identity(\"hi\")") }
}

func TestConstant(t *testing.T) {
	f := Constant(42)
	if f() != 42 { t.Error("Constant(42)()") }
}

func TestApply(t *testing.T) {
	result := Apply(func(x int64) int64 { return x * 3 }, 10)
	if result != 30 { t.Errorf("Apply = %d", result) }
}