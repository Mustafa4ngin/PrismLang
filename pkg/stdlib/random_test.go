package stdlib

import "testing"

func TestRandomFloat(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := RandomFloat()
		if v < 0 || v >= 1 {
			t.Errorf("RandomFloat() = %f, want [0, 1)", v)
		}
	}
}

func TestRandomInt(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := RandomInt(10)
		if v < 0 || v >= 10 {
			t.Errorf("RandomInt(10) = %d, want [0, 10)", v)
		}
	}
	if RandomInt(0) != 0 {
		t.Error("RandomInt(0) should return 0")
	}
}

func TestRandomRange(t *testing.T) {
	for i := 0; i < 100; i++ {
		v := RandomRange(5, 10)
		if v < 5 || v >= 10 {
			t.Errorf("RandomRange(5,10) = %d", v)
		}
	}
}

func TestShuffle(t *testing.T) {
	arr := []int64{1, 2, 3, 4, 5}
	result := Shuffle(arr)
	if len(result) != len(arr) {
		t.Error("shuffle should preserve length")
	}
	if arr[0] != 1 {
		t.Error("shuffle should not modify original")
	}
}

func TestSample(t *testing.T) {
	arr := []int64{1, 2, 3, 4, 5}
	result := Sample(arr, 3)
	if len(result) != 3 {
		t.Errorf("sample(3) len = %d", len(result))
	}
	result2 := Sample(arr, 10)
	if len(result2) != 5 {
		t.Errorf("sample(10) should cap at len")
	}
}

func TestChoice(t *testing.T) {
	arr := []int64{42}
	v, ok := Choice(arr)
	if !ok || v != 42 {
		t.Error("choice from [42] should return 42")
	}
	_, ok = Choice([]int64{})
	if ok {
		t.Error("choice from empty should return false")
	}
}

func TestSeed(t *testing.T) {
	Seed(42)
	a := RandomInt(1000)
	Seed(42)
	b := RandomInt(1000)
	if a != b {
		t.Error("same seed should produce same result")
	}
}

func TestRandomBool(t *testing.T) {
	seen := map[bool]bool{}
	for i := 0; i < 100; i++ {
		seen[RandomBool()] = true
	}
	if len(seen) != 2 {
		t.Error("should produce both true and false")
	}
}

func TestRandomString(t *testing.T) {
	s := RandomString(10, "abc")
	if len(s) != 10 {
		t.Errorf("len = %d", len(s))
	}
	for _, c := range s {
		if c != 'a' && c != 'b' && c != 'c' {
			t.Errorf("unexpected char: %c", c)
		}
	}
}

func TestRandomStringDefault(t *testing.T) {
	s := RandomString(20, "")
	if len(s) != 20 {
		t.Errorf("len = %d", len(s))
	}
}