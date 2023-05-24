package compiler

import "testing"

func TestSerializeDeserializeSimple(t *testing.T) {
	fn := NewFunctionObj("test", 2)
	fn.Chunk.WriteOp(OpConstant, 1)
	fn.Chunk.WriteOperand(0, 1)
	fn.Chunk.AddConstant(int64(42))
	fn.Chunk.WriteOp(OpAdd, 1)
	fn.Chunk.WriteOp(OpReturn, 2)

	data, err := SerializeFunction(fn)
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}

	fn2, err := DeserializeFunction(data)
	if err != nil {
		t.Fatalf("deserialize: %v", err)
	}

	if fn2.Name != "test" {
		t.Errorf("name = %q", fn2.Name)
	}
	if fn2.Arity != 2 {
		t.Errorf("arity = %d", fn2.Arity)
	}
	if len(fn2.Chunk.Code) != len(fn.Chunk.Code) {
		t.Errorf("code len = %d, want %d", len(fn2.Chunk.Code), len(fn.Chunk.Code))
	}
	for i := range fn.Chunk.Code {
		if fn2.Chunk.Code[i] != fn.Chunk.Code[i] {
			t.Errorf("code[%d] = %d, want %d", i, fn2.Chunk.Code[i], fn.Chunk.Code[i])
		}
	}
}

func TestSerializeConstants(t *testing.T) {
	fn := NewFunctionObj("main", 0)
	fn.Chunk.AddConstant(int64(42))
	fn.Chunk.AddConstant(3.14)
	fn.Chunk.AddConstant("hello")

	data, err := SerializeFunction(fn)
	if err != nil {
		t.Fatal(err)
	}

	fn2, err := DeserializeFunction(data)
	if err != nil {
		t.Fatal(err)
	}

	if len(fn2.Chunk.Constants) != 3 {
		t.Fatalf("constants = %d", len(fn2.Chunk.Constants))
	}
	if fn2.Chunk.Constants[0].(int64) != 42 {
		t.Error("int constant mismatch")
	}
	if fn2.Chunk.Constants[1].(float64) != 3.14 {
		t.Error("float constant mismatch")
	}
	if fn2.Chunk.Constants[2].(string) != "hello" {
		t.Error("string constant mismatch")
	}
}

func TestSerializeNestedFunction(t *testing.T) {
	inner := NewFunctionObj("inner", 1)
	inner.Chunk.WriteOp(OpReturn, 1)

	outer := NewFunctionObj("outer", 0)
	outer.Chunk.AddConstant(inner)
	outer.Chunk.WriteOp(OpReturn, 1)

	data, err := SerializeFunction(outer)
	if err != nil {
		t.Fatal(err)
	}

	fn2, err := DeserializeFunction(data)
	if err != nil {
		t.Fatal(err)
	}

	innerFn, ok := fn2.Chunk.Constants[0].(*FunctionObj)
	if !ok {
		t.Fatal("nested function not deserialized")
	}
	if innerFn.Name != "inner" {
		t.Errorf("inner name = %q", innerFn.Name)
	}
	if innerFn.Arity != 1 {
		t.Errorf("inner arity = %d", innerFn.Arity)
	}
}

func TestSerializeInvalidMagic(t *testing.T) {
	_, err := DeserializeFunction([]byte{0, 0, 0, 0, 1})
	if err == nil {
		t.Error("should fail on invalid magic")
	}
}

func TestSerializeLines(t *testing.T) {
	fn := NewFunctionObj("test", 0)
	fn.Chunk.WriteOp(OpConstant, 1)
	fn.Chunk.WriteOperand(0, 1)
	fn.Chunk.WriteOp(OpReturn, 5)

	data, err := SerializeFunction(fn)
	if err != nil {
		t.Fatal(err)
	}

	fn2, err := DeserializeFunction(data)
	if err != nil {
		t.Fatal(err)
	}

	if len(fn2.Chunk.Lines) != len(fn.Chunk.Lines) {
		t.Errorf("lines = %d, want %d", len(fn2.Chunk.Lines), len(fn.Chunk.Lines))
	}
}

func TestSerializeRoundTrip(t *testing.T) {
	fn, errs := CompileSource("let x = 42\nlet y = x + 1\nprint(y)", "test")
	if errs.HasErrors() {
		t.Fatal(errs.Format())
	}

	data, err := SerializeFunction(fn)
	if err != nil {
		t.Fatal(err)
	}

	fn2, err := DeserializeFunction(data)
	if err != nil {
		t.Fatal(err)
	}

	if fn2.Name != fn.Name {
		t.Error("name mismatch")
	}
	if len(fn2.Chunk.Code) != len(fn.Chunk.Code) {
		t.Error("code length mismatch")
	}
}