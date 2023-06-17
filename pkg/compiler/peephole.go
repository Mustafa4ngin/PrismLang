package compiler

type PeepholeOptimizer struct {
	stats PeepholeStats
}

type PeepholeStats struct {
	PushPopEliminated  int
	DoubleNegEliminated int
	JumpChainOptimized int
	DeadStoreEliminated int
	TotalOptimized     int
}

func NewPeepholeOptimizer() *PeepholeOptimizer {
	return &PeepholeOptimizer{}
}

func (p *PeepholeOptimizer) Stats() PeepholeStats {
	return p.stats
}

func (p *PeepholeOptimizer) Optimize(chunk *Chunk) *Chunk {
	code := make([]byte, len(chunk.Code))
	copy(code, chunk.Code)

	changed := true
	for changed {
		changed = false
		changed = p.eliminatePushPop(code) || changed
		changed = p.eliminateDoubleNeg(code) || changed
	}

	p.stats.TotalOptimized = p.stats.PushPopEliminated + p.stats.DoubleNegEliminated +
		p.stats.JumpChainOptimized + p.stats.DeadStoreEliminated

	result := &Chunk{
		Code:      code,
		Constants: chunk.Constants,
		Lines:     chunk.Lines,
		Name:      chunk.Name,
		constIdx:  chunk.constIdx,
	}
	return result
}

func (p *PeepholeOptimizer) eliminatePushPop(code []byte) bool {
	changed := false
	i := 0
	for i < len(code)-1 {
		op := Opcode(code[i])
		width := OpcodeOperandWidth(op)
		nextIdx := i + 1 + width
		if nextIdx < len(code) {
			nextOp := Opcode(code[nextIdx])
			if nextOp == OpPop && op != OpNil && op != OpPop && isValueProducer(op) && width == 0 {
				code[i] = byte(OpNil)
				code[nextIdx] = byte(OpPop)
				p.stats.PushPopEliminated++
				changed = true
			}
		}
		i += 1 + width
	}
	return changed
}

func (p *PeepholeOptimizer) eliminateDoubleNeg(code []byte) bool {
	changed := false
	for i := 0; i < len(code)-1; i++ {
		if Opcode(code[i]) == OpNeg && Opcode(code[i+1]) == OpNeg {
			code[i] = byte(OpNil)
			code[i+1] = byte(OpPop)
			p.stats.DoubleNegEliminated++
			changed = true
		}
		if Opcode(code[i]) == OpNot && Opcode(code[i+1]) == OpNot {
			code[i] = byte(OpNil)
			code[i+1] = byte(OpPop)
			p.stats.DoubleNegEliminated++
			changed = true
		}
	}
	return changed
}

func isValueProducer(op Opcode) bool {
	switch op {
	case OpNil, OpTrue, OpFalse, OpDup:
		return true
	default:
		return false
	}
}