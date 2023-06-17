package compiler

import "testing"

func TestPeepholeDoubleNeg(t *testing.T) {
	chunk := NewChunk("test")
	chunk.WriteOp(OpConstant, 1)
	chunk.WriteOperand(0, 1)
	chunk.WriteOp(OpNeg, 1)
	chunk.WriteOp(OpNeg, 1)
	chunk.WriteOp(OpReturn, 1)

	p := NewPeepholeOptimizer()
	result := p.Optimize(chunk)

	stats := p.Stats()
	if stats.DoubleNegEliminated != 1 {
		t.Errorf("expected 1 double neg eliminated, got %d", stats.DoubleNegEliminated)
	}
	_ = result
}

func TestPeepholeDoubleNot(t *testing.T) {
	chunk := NewChunk("test")
	chunk.WriteOp(OpTrue, 1)
	chunk.WriteOp(OpNot, 1)
	chunk.WriteOp(OpNot, 1)
	chunk.WriteOp(OpReturn, 1)

	p := NewPeepholeOptimizer()
	p.Optimize(chunk)

	if p.Stats().DoubleNegEliminated != 1 {
		t.Error("should eliminate double not")
	}
}

func TestPeepholeNoChange(t *testing.T) {
	chunk := NewChunk("test")
	chunk.WriteOp(OpConstant, 1)
	chunk.WriteOperand(0, 1)
	chunk.WriteOp(OpReturn, 1)

	p := NewPeepholeOptimizer()
	p.Optimize(chunk)

	if p.Stats().TotalOptimized != 0 {
		t.Error("should not optimize clean code")
	}
}

func TestPeepholeStats(t *testing.T) {
	chunk := NewChunk("test")
	chunk.WriteOp(OpNeg, 1)
	chunk.WriteOp(OpNeg, 1)
	chunk.WriteOp(OpNot, 2)
	chunk.WriteOp(OpNot, 2)

	p := NewPeepholeOptimizer()
	p.Optimize(chunk)

	stats := p.Stats()
	if stats.TotalOptimized != 2 {
		t.Errorf("total = %d, want 2", stats.TotalOptimized)
	}
}

func TestPeepholePreservesConstants(t *testing.T) {
	chunk := NewChunk("test")
	chunk.AddConstant(int64(42))
	chunk.AddConstant("hello")
	chunk.WriteOp(OpReturn, 1)

	p := NewPeepholeOptimizer()
	result := p.Optimize(chunk)

	if len(result.Constants) != 2 {
		t.Error("should preserve constants")
	}
}