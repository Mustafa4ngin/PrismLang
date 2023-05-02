package compiler

import "fmt"

type Opcode byte

const (
	OpConstant Opcode = iota
	OpNil
	OpTrue
	OpFalse

	OpAdd
	OpSub
	OpMul
	OpDiv
	OpMod
	OpPow
	OpNeg

	OpNot
	OpEq
	OpNeq
	OpLt
	OpGt
	OpLte
	OpGte

	OpAnd
	OpOr

	OpConcat

	OpGetLocal
	OpSetLocal
	OpGetGlobal
	OpSetGlobal

	OpJump
	OpJumpIfFalse
	OpLoop

	OpCall
	OpReturn
	OpReturnNil

	OpArray
	OpMap
	OpIndex
	OpSetIndex

	OpGetMember
	OpSetMember

	OpClosure
	OpGetUpvalue
	OpSetUpvalue
	OpCloseUpvalue

	OpPop
	OpDup

	OpPrint

	OpHalt
)

var opcodeNames = map[Opcode]string{
	OpConstant: "CONSTANT", OpNil: "NIL", OpTrue: "TRUE", OpFalse: "FALSE",
	OpAdd: "ADD", OpSub: "SUB", OpMul: "MUL", OpDiv: "DIV",
	OpMod: "MOD", OpPow: "POW", OpNeg: "NEG",
	OpNot: "NOT", OpEq: "EQ", OpNeq: "NEQ",
	OpLt: "LT", OpGt: "GT", OpLte: "LTE", OpGte: "GTE",
	OpAnd: "AND", OpOr: "OR", OpConcat: "CONCAT",
	OpGetLocal: "GET_LOCAL", OpSetLocal: "SET_LOCAL",
	OpGetGlobal: "GET_GLOBAL", OpSetGlobal: "SET_GLOBAL",
	OpJump: "JUMP", OpJumpIfFalse: "JUMP_IF_FALSE", OpLoop: "LOOP",
	OpCall: "CALL", OpReturn: "RETURN", OpReturnNil: "RETURN_NIL",
	OpArray: "ARRAY", OpMap: "MAP", OpIndex: "INDEX", OpSetIndex: "SET_INDEX",
	OpGetMember: "GET_MEMBER", OpSetMember: "SET_MEMBER",
	OpClosure: "CLOSURE", OpGetUpvalue: "GET_UPVALUE",
	OpSetUpvalue: "SET_UPVALUE", OpCloseUpvalue: "CLOSE_UPVALUE",
	OpPop: "POP", OpDup: "DUP", OpPrint: "PRINT", OpHalt: "HALT",
}

func (o Opcode) String() string {
	if name, ok := opcodeNames[o]; ok {
		return name
	}
	return fmt.Sprintf("OP_%d", int(o))
}

func OpcodeOperandWidth(op Opcode) int {
	switch op {
	case OpConstant, OpGetLocal, OpSetLocal, OpGetGlobal, OpSetGlobal,
		OpJump, OpJumpIfFalse, OpLoop, OpCall, OpArray, OpMap,
		OpClosure, OpGetUpvalue, OpSetUpvalue, OpGetMember, OpSetMember:
		return 2
	default:
		return 0
	}
}

type Chunk struct {
	Code      []byte
	Constants []interface{}
	Lines     []int
	Name      string
}

func NewChunk(name string) *Chunk {
	return &Chunk{Name: name}
}

func (c *Chunk) Write(b byte, line int) int {
	offset := len(c.Code)
	c.Code = append(c.Code, b)
	c.Lines = append(c.Lines, line)
	return offset
}

func (c *Chunk) WriteOp(op Opcode, line int) int {
	return c.Write(byte(op), line)
}

func (c *Chunk) WriteOperand(val uint16, line int) {
	c.Write(byte(val>>8), line)
	c.Write(byte(val&0xFF), line)
}

func (c *Chunk) AddConstant(val interface{}) int {
	c.Constants = append(c.Constants, val)
	return len(c.Constants) - 1
}

func (c *Chunk) PatchJump(offset int) {
	jump := len(c.Code) - offset - 2
	c.Code[offset] = byte(uint16(jump) >> 8)
	c.Code[offset+1] = byte(uint16(jump) & 0xFF)
}

func (c *Chunk) ReadOperand(offset int) uint16 {
	return uint16(c.Code[offset])<<8 | uint16(c.Code[offset+1])
}

func (c *Chunk) Disassemble() string {
	var result string
	offset := 0
	for offset < len(c.Code) {
		op := Opcode(c.Code[offset])
		line := 0
		if offset < len(c.Lines) {
			line = c.Lines[offset]
		}
		width := OpcodeOperandWidth(op)
		if width == 2 && offset+2 < len(c.Code) {
			operand := c.ReadOperand(offset + 1)
			if op == OpConstant && int(operand) < len(c.Constants) {
				result += fmt.Sprintf("%04d  L%d  %-16s %d (%v)\n",
					offset, line, op, operand, c.Constants[operand])
			} else {
				result += fmt.Sprintf("%04d  L%d  %-16s %d\n", offset, line, op, operand)
			}
			offset += 3
		} else {
			result += fmt.Sprintf("%04d  L%d  %s\n", offset, line, op)
			offset++
		}
	}
	return result
}

type FunctionObj struct {
	Chunk       *Chunk
	Name        string
	Arity       int
	UpvalueCount int
}

func NewFunctionObj(name string, arity int) *FunctionObj {
	return &FunctionObj{
		Chunk: NewChunk(name),
		Name:  name,
		Arity: arity,
	}
}

type UpvalueRef struct {
	Index   int
	IsLocal bool
}