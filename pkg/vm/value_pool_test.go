package vm

import "testing"

func TestCachedIntVal(t *testing.T) {
	a := CachedIntVal(42)
	b := CachedIntVal(42)
	if a.AsInt() != 42 || b.AsInt() != 42 {
		t.Error("value mismatch")
	}
	if a.Type != ValInt || b.Type != ValInt {
		t.Error("type mismatch")
	}
}

func TestCachedIntValSmallRange(t *testing.T) {
	for i := int64(smallIntMin); i <= smallIntMax; i++ {
		v := CachedIntVal(i)
		if v.AsInt() != i {
			t.Errorf("CachedIntVal(%d) = %d", i, v.AsInt())
		}
	}
}

func TestCachedIntValLarge(t *testing.T) {
	v := CachedIntVal(1000)
	if v.AsInt() != 1000 {
		t.Error("large int should work")
	}
	v2 := CachedIntVal(-500)
	if v2.AsInt() != -500 {
		t.Error("negative large int should work")
	}
}

func TestCachedStringVal(t *testing.T) {
	empty := CachedStringVal("")
	if empty.AsString() != "" {
		t.Error("empty string")
	}
	hello := CachedStringVal("hello")
	if hello.AsString() != "hello" {
		t.Error("non-empty string")
	}
}

func TestZeroOneCache(t *testing.T) {
	if zeroIntVal.AsInt() != 0 {
		t.Error("zero cache")
	}
	if oneIntVal.AsInt() != 1 {
		t.Error("one cache")
	}
}

func BenchmarkIntValDirect(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = IntVal(int64(i % 256))
	}
}

func BenchmarkIntValCached(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = CachedIntVal(int64(i%256) - 128)
	}
}