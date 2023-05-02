package compiler

import (
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
)

func compileOK(t *testing.T, input string) *FunctionObj {
	t.Helper()
	prog, errs := parser.ParseSource(input, "test")
	if errs.HasErrors() {
		t.Fatalf("parse error: %s", errs.Format())
	}
	c := NewCompiler()
	fn := c.Compile(prog)
	if c.Errors().HasErrors() {
		t.Fatalf("compile error: %s", c.Errors().Format())
	}
	return fn
}

func hasOpcode(chunk *Chunk, op Opcode) bool {
	offset := 0
	for offset < len(chunk.Code) {
		if Opcode(chunk.Code[offset]) == op {
			return true
		}
		width := OpcodeOperandWidth(Opcode(chunk.Code[offset]))
		offset += 1 + width
	}
	return false
}

func countOpcode(chunk *Chunk, op Opcode) int {
	count := 0
	offset := 0
	for offset < len(chunk.Code) {
		if Opcode(chunk.Code[offset]) == op {
			count++
		}
		width := OpcodeOperandWidth(Opcode(chunk.Code[offset]))
		offset += 1 + width
	}
	return count
}

func TestCompileIntLiteral(t *testing.T) {
	fn := compileOK(t, "42")
	if !hasOpcode(fn.Chunk, OpConstant) {
		t.Error("expected OpConstant")
	}
	if fn.Chunk.Constants[0] != int64(42) {
		t.Errorf("expected constant 42, got %v", fn.Chunk.Constants[0])
	}
}

func TestCompileFloatLiteral(t *testing.T) {
	fn := compileOK(t, "3.14")
	if fn.Chunk.Constants[0] != 3.14 {
		t.Errorf("expected constant 3.14, got %v", fn.Chunk.Constants[0])
	}
}

func TestCompileStringLiteral(t *testing.T) {
	fn := compileOK(t, `"hello"`)
	if fn.Chunk.Constants[0] != "hello" {
		t.Errorf("expected constant 'hello', got %v", fn.Chunk.Constants[0])
	}
}

func TestCompileBoolTrue(t *testing.T) {
	fn := compileOK(t, "true")
	if !hasOpcode(fn.Chunk, OpTrue) {
		t.Error("expected OpTrue")
	}
}

func TestCompileBoolFalse(t *testing.T) {
	fn := compileOK(t, "false")
	if !hasOpcode(fn.Chunk, OpFalse) {
		t.Error("expected OpFalse")
	}
}

func TestCompileNil(t *testing.T) {
	fn := compileOK(t, "nil")
	if countOpcode(fn.Chunk, OpNil) < 1 {
		t.Error("expected at least one OpNil")
	}
}

func TestCompileAdd(t *testing.T) {
	fn := compileOK(t, "1 + 2")
	if !hasOpcode(fn.Chunk, OpAdd) {
		t.Error("expected OpAdd")
	}
}

func TestCompileSub(t *testing.T) {
	fn := compileOK(t, "5 - 3")
	if !hasOpcode(fn.Chunk, OpSub) {
		t.Error("expected OpSub")
	}
}

func TestCompileMul(t *testing.T) {
	fn := compileOK(t, "2 * 3")
	if !hasOpcode(fn.Chunk, OpMul) {
		t.Error("expected OpMul")
	}
}

func TestCompileDiv(t *testing.T) {
	fn := compileOK(t, "10 / 2")
	if !hasOpcode(fn.Chunk, OpDiv) {
		t.Error("expected OpDiv")
	}
}

func TestCompileMod(t *testing.T) {
	fn := compileOK(t, "10 % 3")
	if !hasOpcode(fn.Chunk, OpMod) {
		t.Error("expected OpMod")
	}
}

func TestCompilePow(t *testing.T) {
	fn := compileOK(t, "2 ** 10")
	if !hasOpcode(fn.Chunk, OpPow) {
		t.Error("expected OpPow")
	}
}

func TestCompileNeg(t *testing.T) {
	fn := compileOK(t, "-42")
	if !hasOpcode(fn.Chunk, OpNeg) {
		t.Error("expected OpNeg")
	}
}

func TestCompileNot(t *testing.T) {
	fn := compileOK(t, "not true")
	if !hasOpcode(fn.Chunk, OpNot) {
		t.Error("expected OpNot")
	}
}

func TestCompileComparisons(t *testing.T) {
	tests := []struct {
		input string
		op    Opcode
	}{
		{"1 == 2", OpEq}, {"1 != 2", OpNeq},
		{"1 < 2", OpLt}, {"1 > 2", OpGt},
		{"1 <= 2", OpLte}, {"1 >= 2", OpGte},
	}
	for _, tt := range tests {
		fn := compileOK(t, tt.input)
		if !hasOpcode(fn.Chunk, tt.op) {
			t.Errorf("input %q: expected %s", tt.input, tt.op)
		}
	}
}

func TestCompileLetGlobal(t *testing.T) {
	fn := compileOK(t, "let x = 42")
	if !hasOpcode(fn.Chunk, OpSetGlobal) {
		t.Error("expected OpSetGlobal")
	}
}

func TestCompileGetGlobal(t *testing.T) {
	fn := compileOK(t, "let x = 42\nx")
	if !hasOpcode(fn.Chunk, OpGetGlobal) {
		t.Error("expected OpGetGlobal")
	}
}

func TestCompileFunction(t *testing.T) {
	fn := compileOK(t, "fn add(a, b) { return a + b }")
	if !hasOpcode(fn.Chunk, OpClosure) {
		t.Error("expected OpClosure")
	}
}

func TestCompileCall(t *testing.T) {
	fn := compileOK(t, "fn f() { return 1 }\nf()")
	if !hasOpcode(fn.Chunk, OpCall) {
		t.Error("expected OpCall")
	}
}

func TestCompileIfExpr(t *testing.T) {
	fn := compileOK(t, "if true { 1 } else { 2 }")
	if !hasOpcode(fn.Chunk, OpJumpIfFalse) {
		t.Error("expected OpJumpIfFalse")
	}
	if !hasOpcode(fn.Chunk, OpJump) {
		t.Error("expected OpJump")
	}
}

func TestCompileWhile(t *testing.T) {
	fn := compileOK(t, "let x = 0\nwhile x < 10 { x = x + 1 }")
	if !hasOpcode(fn.Chunk, OpLoop) {
		t.Error("expected OpLoop")
	}
	if !hasOpcode(fn.Chunk, OpJumpIfFalse) {
		t.Error("expected OpJumpIfFalse")
	}
}

func TestCompileArray(t *testing.T) {
	fn := compileOK(t, "[1, 2, 3]")
	if !hasOpcode(fn.Chunk, OpArray) {
		t.Error("expected OpArray")
	}
}

func TestCompileMap(t *testing.T) {
	fn := compileOK(t, `{"a": 1}`)
	if !hasOpcode(fn.Chunk, OpMap) {
		t.Error("expected OpMap")
	}
}

func TestCompileIndex(t *testing.T) {
	fn := compileOK(t, "let a = [1]\na[0]")
	if !hasOpcode(fn.Chunk, OpIndex) {
		t.Error("expected OpIndex")
	}
}

func TestCompileReturn(t *testing.T) {
	fn := compileOK(t, "fn f() { return 42 }")
	if !hasOpcode(fn.Chunk, OpClosure) {
		t.Error("expected OpClosure for function")
	}
}

func TestCompileLogicalAnd(t *testing.T) {
	fn := compileOK(t, "true and false")
	if !hasOpcode(fn.Chunk, OpJumpIfFalse) {
		t.Error("expected short-circuit OpJumpIfFalse for AND")
	}
}

func TestCompileLogicalOr(t *testing.T) {
	fn := compileOK(t, "true or false")
	if !hasOpcode(fn.Chunk, OpJump) {
		t.Error("expected short-circuit OpJump for OR")
	}
}

func TestCompileAssignment(t *testing.T) {
	fn := compileOK(t, "let x = 1\nx = 2")
	if !hasOpcode(fn.Chunk, OpSetGlobal) {
		t.Error("expected OpSetGlobal for assignment")
	}
}

func TestCompileCompoundAssign(t *testing.T) {
	fn := compileOK(t, "let x = 1\nx += 2")
	if !hasOpcode(fn.Chunk, OpAdd) {
		t.Error("expected OpAdd for +=")
	}
}

func TestChunkDisassemble(t *testing.T) {
	fn := compileOK(t, "1 + 2")
	dis := fn.Chunk.Disassemble()
	if len(dis) == 0 {
		t.Error("expected non-empty disassembly")
	}
}

func TestOpcodeString(t *testing.T) {
	if OpAdd.String() != "ADD" {
		t.Errorf("expected 'ADD', got %q", OpAdd.String())
	}
	if OpConstant.String() != "CONSTANT" {
		t.Errorf("expected 'CONSTANT', got %q", OpConstant.String())
	}
}

func TestOpcodeOperandWidth(t *testing.T) {
	if OpcodeOperandWidth(OpConstant) != 2 {
		t.Error("OpConstant should have 2-byte operand")
	}
	if OpcodeOperandWidth(OpAdd) != 0 {
		t.Error("OpAdd should have 0-byte operand")
	}
}

func TestChunkAddConstant(t *testing.T) {
	c := NewChunk("test")
	idx := c.AddConstant(42)
	if idx != 0 {
		t.Errorf("expected index 0, got %d", idx)
	}
	idx = c.AddConstant("hello")
	if idx != 1 {
		t.Errorf("expected index 1, got %d", idx)
	}
}

func TestCompileSourceConvenience(t *testing.T) {
	fn, errs := CompileSource("1 + 2", "test")
	if errs.HasErrors() {
		t.Fatalf("errors: %s", errs.Format())
	}
	if fn == nil {
		t.Fatal("expected non-nil function")
	}
}

func TestCompileComplexProgram(t *testing.T) {
	input := `
let data = [1, 2, 3, 4, 5]
fn sum(arr) {
  let total = 0
  for item in arr {
    total = total + item
  }
  return total
}
let result = sum(data)
`
	fn := compileOK(t, input)
	if len(fn.Chunk.Code) == 0 {
		t.Error("expected non-empty bytecode")
	}
}

func TestFunctionObjCreation(t *testing.T) {
	fn := NewFunctionObj("test", 2)
	if fn.Name != "test" {
		t.Errorf("expected name 'test', got %q", fn.Name)
	}
	if fn.Arity != 2 {
		t.Errorf("expected arity 2, got %d", fn.Arity)
	}
}