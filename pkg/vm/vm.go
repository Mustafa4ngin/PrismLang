package vm

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/Mustafa4ngin/PrismLang/pkg/compiler"
)

const MaxStackSize = 65536
const MaxCallFrames = 256
const InitialStackSize = 8192

type InstructionProfile struct {
	OpCounts map[compiler.Opcode]int64
	OpTimes  map[compiler.Opcode]time.Duration
	TotalOps int64
}

func NewInstructionProfile() *InstructionProfile {
	return &InstructionProfile{
		OpCounts: make(map[compiler.Opcode]int64),
		OpTimes:  make(map[compiler.Opcode]time.Duration),
	}
}

func (p *InstructionProfile) Record(op compiler.Opcode, elapsed time.Duration) {
	p.OpCounts[op]++
	p.OpTimes[op] += elapsed
	p.TotalOps++
}

func (p *InstructionProfile) String() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Total instructions: %d\n", p.TotalOps)
	for op, count := range p.OpCounts {
		fmt.Fprintf(&sb, "  %-16s count=%-8d time=%s\n", op, count, p.OpTimes[op])
	}
	return sb.String()
}

type CallFrame struct {
	closure *Closure
	ip      int
	base    int
}

type VM struct {
	stack          []Value
	sp             int
	frames         []CallFrame
	fp             int
	globals        []Value
	output         []string
	profile        *InstructionProfile
	maxInstructions int64
	instrCount      int64
}

func New() *VM {
	return &VM{
		sp:      0,
		fp:      0,
		stack:   make([]Value, InitialStackSize),
		frames:  make([]CallFrame, MaxCallFrames),
		globals: make([]Value, 1024),
	}
}

func (vm *VM) SetMaxInstructions(n int64) {
	vm.maxInstructions = n
}

func (vm *VM) InstructionCount() int64 {
	return vm.instrCount
}

func (vm *VM) Output() []string { return vm.output }

func (vm *VM) EnableProfiling() {
	vm.profile = NewInstructionProfile()
}

func (vm *VM) Profile() *InstructionProfile {
	return vm.profile
}

func (vm *VM) stackTrace() string {
	var sb strings.Builder
	for i := vm.fp - 1; i >= 0; i-- {
		f := vm.frames[i]
		name := f.closure.Function.Name
		line := f.closure.Function.Chunk.GetLine(f.ip)
		fmt.Fprintf(&sb, "  at %s (line %d)\n", name, line)
	}
	return sb.String()
}

func (vm *VM) runtimeError(format string, args ...interface{}) error {
	msg := fmt.Sprintf(format, args...)
	trace := vm.stackTrace()
	if trace != "" {
		return fmt.Errorf("%s\nStack trace:\n%s", msg, trace)
	}
	return fmt.Errorf("%s", msg)
}

func (vm *VM) frame() *CallFrame {
	return &vm.frames[vm.fp-1]
}

func (vm *VM) chunk() *compiler.Chunk {
	return vm.frame().closure.Function.Chunk
}

func (vm *VM) readByte() byte {
	f := vm.frame()
	b := f.closure.Function.Chunk.Code[f.ip]
	f.ip++
	return b
}

func (vm *VM) readOperand() uint16 {
	hi := vm.readByte()
	lo := vm.readByte()
	return uint16(hi)<<8 | uint16(lo)
}

func (vm *VM) push(v Value) {
	if vm.sp >= MaxStackSize {
		panic("stack overflow")
	}
	vm.stack[vm.sp] = v
	vm.sp++
}

func (vm *VM) pop() Value {
	vm.sp--
	return vm.stack[vm.sp]
}

func (vm *VM) peek(offset int) Value {
	return vm.stack[vm.sp-1-offset]
}

func (vm *VM) Run(fn *compiler.FunctionObj) (Value, error) {
	vm.output = vm.output[:0]
	vm.sp = 0
	vm.fp = 0
	vm.instrCount = 0
	vm.registerBuiltins()

	cl := &Closure{Function: fn}
	vm.push(ClosureVal(cl))
	vm.frames[0] = CallFrame{closure: cl, ip: 0, base: 0}
	vm.fp = 1

	return vm.execute()
}

func (vm *VM) execute() (Value, error) {
	for {
		f := vm.frame()
		if f.ip >= len(f.closure.Function.Chunk.Code) {
			return NilValue, nil
		}

		op := compiler.Opcode(vm.readByte())

		vm.instrCount++
		if vm.maxInstructions > 0 && vm.instrCount > vm.maxInstructions {
			return NilValue, vm.runtimeError("execution limit exceeded (%d instructions)", vm.maxInstructions)
		}

		var opStart time.Time
		if vm.profile != nil {
			opStart = time.Now()
		}

		switch op {
		case compiler.OpConstant:
			idx := vm.readOperand()
			constant := vm.chunk().Constants[idx]
			switch v := constant.(type) {
			case int64:
				vm.push(IntVal(v))
			case float64:
				vm.push(FloatVal(v))
			case string:
				vm.push(StringVal(v))
			default:
				vm.push(NilValue)
			}

		case compiler.OpNil:
			vm.push(NilValue)
		case compiler.OpTrue:
			vm.push(TrueValue)
		case compiler.OpFalse:
			vm.push(FalseValue)

		case compiler.OpAdd:
			b, a := vm.pop(), vm.pop()
			vm.push(vm.add(a, b))
		case compiler.OpSub:
			b, a := vm.pop(), vm.pop()
			vm.push(vm.sub(a, b))
		case compiler.OpMul:
			b, a := vm.pop(), vm.pop()
			vm.push(vm.mul(a, b))
		case compiler.OpDiv:
			b, a := vm.pop(), vm.pop()
			vm.push(vm.div(a, b))
		case compiler.OpMod:
			b, a := vm.pop(), vm.pop()
			vm.push(vm.mod(a, b))
		case compiler.OpPow:
			b, a := vm.pop(), vm.pop()
			vm.push(FloatVal(math.Pow(a.AsNumber(), b.AsNumber())))
		case compiler.OpNeg:
			v := vm.pop()
			if v.Type == ValInt {
				vm.push(IntVal(-v.AsInt()))
			} else {
				vm.push(FloatVal(-v.AsNumber()))
			}

		case compiler.OpNot:
			vm.push(BoolVal(!vm.pop().IsTruthy()))
		case compiler.OpEq:
			b, a := vm.pop(), vm.pop()
			vm.push(BoolVal(a.Equals(b)))
		case compiler.OpNeq:
			b, a := vm.pop(), vm.pop()
			vm.push(BoolVal(!a.Equals(b)))
		case compiler.OpLt:
			b, a := vm.pop(), vm.pop()
			vm.push(BoolVal(a.AsNumber() < b.AsNumber()))
		case compiler.OpGt:
			b, a := vm.pop(), vm.pop()
			vm.push(BoolVal(a.AsNumber() > b.AsNumber()))
		case compiler.OpLte:
			b, a := vm.pop(), vm.pop()
			vm.push(BoolVal(a.AsNumber() <= b.AsNumber()))
		case compiler.OpGte:
			b, a := vm.pop(), vm.pop()
			vm.push(BoolVal(a.AsNumber() >= b.AsNumber()))

		case compiler.OpGetLocal:
			idx := vm.readOperand()
			vm.push(vm.stack[f.base+int(idx)])
		case compiler.OpSetLocal:
			idx := vm.readOperand()
			vm.stack[f.base+int(idx)] = vm.peek(0)
		case compiler.OpGetGlobal:
			idx := vm.readOperand()
			vm.push(vm.globals[idx])
		case compiler.OpSetGlobal:
			idx := vm.readOperand()
			vm.globals[idx] = vm.peek(0)

		case compiler.OpGetUpvalue:
			idx := vm.readOperand()
			uv := f.closure.Upvalues[idx]
			if uv.Value != nil {
				vm.push(*uv.Value)
			} else {
				vm.push(uv.Closed)
			}
		case compiler.OpSetUpvalue:
			idx := vm.readOperand()
			uv := f.closure.Upvalues[idx]
			val := vm.peek(0)
			if uv.Value != nil {
				*uv.Value = val
			} else {
				uv.Closed = val
			}

		case compiler.OpJump:
			offset := vm.readOperand()
			f.ip += int(offset)
		case compiler.OpJumpIfFalse:
			offset := vm.readOperand()
			if !vm.peek(0).IsTruthy() {
				f.ip += int(offset)
			}
		case compiler.OpLoop:
			offset := vm.readOperand()
			f.ip -= int(offset)

		case compiler.OpCall:
			argCount := int(vm.readOperand())
			callee := vm.stack[vm.sp-1-argCount]
			switch callee.Type {
			case ValClosure:
				cl := callee.AsClosure()
				if vm.fp >= MaxCallFrames {
					return NilValue, vm.runtimeError("call stack overflow")
				}
				vm.frames[vm.fp] = CallFrame{
					closure: cl,
					ip:      0,
					base:    vm.sp - argCount,
				}
				vm.fp++
			case ValNativeFunc:
				native := callee.AsNativeFunc()
				args := make([]Value, argCount)
				for i := argCount - 1; i >= 0; i-- {
					args[i] = vm.pop()
				}
				vm.pop() // pop the function itself
				result := native(args)
				vm.push(result)
			default:
				return NilValue, vm.runtimeError("cannot call value of type %d", callee.Type)
			}

		case compiler.OpReturn:
			result := vm.pop()
			vm.fp--
			vm.sp = f.base
			if vm.fp == 0 {
				return result, nil
			}
			vm.sp-- // pop function
			vm.push(result)

		case compiler.OpReturnNil:
			vm.fp--
			vm.sp = f.base
			if vm.fp == 0 {
				return NilValue, nil
			}
			vm.sp--
			vm.push(NilValue)

		case compiler.OpArray:
			count := int(vm.readOperand())
			elems := make([]Value, count)
			for i := count - 1; i >= 0; i-- {
				elems[i] = vm.pop()
			}
			vm.push(ArrayVal(elems))

		case compiler.OpMap:
			count := int(vm.readOperand())
			m := NewOrderedMap()
			pairs := make([]struct{ k, v Value }, count)
			for i := count - 1; i >= 0; i-- {
				pairs[i].v = vm.pop()
				pairs[i].k = vm.pop()
			}
			for _, p := range pairs {
				m.Set(p.k, p.v)
			}
			vm.push(MapVal(m))

		case compiler.OpIndex:
			index := vm.pop()
			obj := vm.pop()
			vm.push(vm.indexGet(obj, index))

		case compiler.OpSetIndex:
			index := vm.pop()
			obj := vm.pop()
			value := vm.peek(0)
			vm.indexSet(obj, index, value)

		case compiler.OpGetMember:
			idx := vm.readOperand()
			memberName := vm.chunk().Constants[idx].(string)
			obj := vm.pop()
			vm.push(vm.memberGet(obj, memberName))

		case compiler.OpClosure:
			idx := vm.readOperand()
			fnObj := vm.chunk().Constants[idx].(*compiler.FunctionObj)
			upvalues := make([]*Upvalue, fnObj.UpvalueCount)
			for i := 0; i < fnObj.UpvalueCount; i++ {
				isLocal := vm.readByte()
				index := vm.readByte()
				if isLocal == 1 {
					upvalues[i] = &Upvalue{
						Value:    &vm.stack[f.base+int(index)],
						Location: f.base + int(index),
					}
				} else {
					upvalues[i] = f.closure.Upvalues[index]
				}
			}
			cl := &Closure{Function: fnObj, Upvalues: upvalues}
			vm.push(ClosureVal(cl))

		case compiler.OpPop:
			vm.pop()
		case compiler.OpDup:
			vm.push(vm.peek(0))
		case compiler.OpPrint:
			v := vm.pop()
			vm.output = append(vm.output, v.String())

		case compiler.OpHalt:
			return vm.peek(0), nil

		default:
			return NilValue, vm.runtimeError("unknown opcode: %d", op)
		}

		if vm.profile != nil {
			vm.profile.Record(op, time.Since(opStart))
		}
	}
}

func (vm *VM) add(a, b Value) Value {
	if a.Type == ValString || b.Type == ValString {
		return StringVal(a.String() + b.String())
	}
	if a.Type == ValInt && b.Type == ValInt {
		return IntVal(a.AsInt() + b.AsInt())
	}
	return FloatVal(a.AsNumber() + b.AsNumber())
}

func (vm *VM) sub(a, b Value) Value {
	if a.Type == ValInt && b.Type == ValInt {
		return IntVal(a.AsInt() - b.AsInt())
	}
	return FloatVal(a.AsNumber() - b.AsNumber())
}

func (vm *VM) mul(a, b Value) Value {
	if a.Type == ValInt && b.Type == ValInt {
		return IntVal(a.AsInt() * b.AsInt())
	}
	return FloatVal(a.AsNumber() * b.AsNumber())
}

func (vm *VM) div(a, b Value) Value {
	if b.AsNumber() == 0 {
		return NilValue
	}
	if a.Type == ValInt && b.Type == ValInt {
		return IntVal(a.AsInt() / b.AsInt())
	}
	return FloatVal(a.AsNumber() / b.AsNumber())
}

func (vm *VM) mod(a, b Value) Value {
	if a.Type == ValInt && b.Type == ValInt {
		if b.AsInt() == 0 {
			return NilValue
		}
		return IntVal(a.AsInt() % b.AsInt())
	}
	return FloatVal(math.Mod(a.AsNumber(), b.AsNumber()))
}

func (vm *VM) indexGet(obj, index Value) Value {
	switch obj.Type {
	case ValArray:
		arr := obj.AsArray()
		idx := int(index.AsInt())
		if idx < 0 {
			idx = len(arr) + idx
		}
		if idx < 0 || idx >= len(arr) {
			return NilValue
		}
		return arr[idx]
	case ValMap:
		m := obj.AsMap()
		val, _ := m.Get(index)
		return val
	case ValString:
		s := obj.AsString()
		idx := int(index.AsInt())
		if idx < 0 {
			idx = len(s) + idx
		}
		if idx < 0 || idx >= len(s) {
			return NilValue
		}
		return StringVal(string(s[idx]))
	default:
		return NilValue
	}
}

func (vm *VM) indexSet(obj, index, value Value) {
	switch obj.Type {
	case ValArray:
		arr := obj.AsArray()
		idx := int(index.AsInt())
		if idx >= 0 && idx < len(arr) {
			arr[idx] = value
		}
	case ValMap:
		obj.AsMap().Set(index, value)
	}
}

func (vm *VM) memberGet(obj Value, name string) Value {
	switch obj.Type {
	case ValArray:
		arr := obj.AsArray()
		switch name {
		case "length":
			return IntVal(int64(len(arr)))
		case "first":
			if len(arr) > 0 {
				return arr[0]
			}
			return NilValue
		case "last":
			if len(arr) > 0 {
				return arr[len(arr)-1]
			}
			return NilValue
		case "reversed":
			cp := make([]Value, len(arr))
			for i, v := range arr {
				cp[len(arr)-1-i] = v
			}
			return ArrayVal(cp)
		case "isEmpty":
			return BoolVal(len(arr) == 0)
		}
	case ValString:
		s := obj.AsString()
		switch name {
		case "length":
			return IntVal(int64(len([]rune(s))))
		case "upper":
			return StringVal(strings.ToUpper(s))
		case "lower":
			return StringVal(strings.ToLower(s))
		case "trim":
			return StringVal(strings.TrimSpace(s))
		case "reversed":
			runes := []rune(s)
			for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
				runes[i], runes[j] = runes[j], runes[i]
			}
			return StringVal(string(runes))
		case "chars":
			runes := []rune(s)
			chars := make([]Value, len(runes))
			for i, r := range runes {
				chars[i] = StringVal(string(r))
			}
			return ArrayVal(chars)
		case "bytes":
			bs := make([]Value, len(s))
			for i := 0; i < len(s); i++ {
				bs[i] = IntVal(int64(s[i]))
			}
			return ArrayVal(bs)
		case "isEmpty":
			return BoolVal(len(s) == 0)
		case "isUpper":
			return BoolVal(strings.ToUpper(s) == s && s != "")
		case "isLower":
			return BoolVal(strings.ToLower(s) == s && s != "")
		}
	case ValMap:
		m := obj.AsMap()
		switch name {
		case "length":
			return IntVal(int64(m.Len()))
		case "keys":
			return ArrayVal(m.Keys())
		case "values":
			return ArrayVal(m.Values())
		case "isEmpty":
			return BoolVal(m.Len() == 0)
		}
	}
	return NilValue
}

func (vm *VM) resolveBuiltin(name string) NativeFunction {
	switch name {
	case "print":
		return func(args []Value) Value {
			parts := make([]string, len(args))
			for i, a := range args {
				parts[i] = a.String()
			}
			vm.output = append(vm.output, strings.Join(parts, " "))
			return NilValue
		}
	case "println":
		return func(args []Value) Value {
			parts := make([]string, len(args))
			for i, a := range args {
				parts[i] = a.String()
			}
			vm.output = append(vm.output, strings.Join(parts, " "))
			return NilValue
		}
	case "len":
		return func(args []Value) Value {
			if len(args) == 0 {
				return IntVal(0)
			}
			switch args[0].Type {
			case ValArray:
				return IntVal(int64(len(args[0].AsArray())))
			case ValString:
				return IntVal(int64(len(args[0].AsString())))
			case ValMap:
				return IntVal(int64(args[0].AsMap().Len()))
			default:
				return IntVal(0)
			}
		}
	case "str":
		return func(args []Value) Value {
			if len(args) == 0 {
				return StringVal("")
			}
			return StringVal(args[0].String())
		}
	case "int":
		return func(args []Value) Value {
			if len(args) == 0 {
				return IntVal(0)
			}
			return IntVal(int64(args[0].AsNumber()))
		}
	case "float":
		return func(args []Value) Value {
			if len(args) == 0 {
				return FloatVal(0)
			}
			return FloatVal(args[0].AsNumber())
		}
	case "type":
		return func(args []Value) Value {
			if len(args) == 0 {
				return StringVal("nil")
			}
			switch args[0].Type {
			case ValNil:
				return StringVal("nil")
			case ValBool:
				return StringVal("bool")
			case ValInt:
				return StringVal("int")
			case ValFloat:
				return StringVal("float")
			case ValString:
				return StringVal("string")
			case ValArray:
				return StringVal("array")
			case ValMap:
				return StringVal("map")
			case ValFunction, ValClosure, ValNativeFunc:
				return StringVal("function")
			default:
				return StringVal("unknown")
			}
		}
	case "push":
		return func(args []Value) Value {
			if len(args) < 2 || args[0].Type != ValArray {
				return NilValue
			}
			arr := args[0].AsArray()
			arr = append(arr, args[1])
			return ArrayVal(arr)
		}
	case "pop":
		return func(args []Value) Value {
			if len(args) == 0 || args[0].Type != ValArray {
				return NilValue
			}
			arr := args[0].AsArray()
			if len(arr) == 0 {
				return NilValue
			}
			return arr[len(arr)-1]
		}
	case "keys":
		return func(args []Value) Value {
			if len(args) == 0 || args[0].Type != ValMap {
				return ArrayVal([]Value{})
			}
			return ArrayVal(args[0].AsMap().Keys())
		}
	case "values":
		return func(args []Value) Value {
			if len(args) == 0 || args[0].Type != ValMap {
				return ArrayVal([]Value{})
			}
			return ArrayVal(args[0].AsMap().Values())
		}
	case "contains":
		return func(args []Value) Value {
			if len(args) < 2 {
				return FalseValue
			}
			switch args[0].Type {
			case ValArray:
				for _, v := range args[0].AsArray() {
					if v.Equals(args[1]) {
						return TrueValue
					}
				}
				return FalseValue
			case ValMap:
				return BoolVal(args[0].AsMap().Contains(args[1]))
			case ValString:
				return BoolVal(strings.Contains(args[0].AsString(), args[1].AsString()))
			default:
				return FalseValue
			}
		}
	case "sort":
		return func(args []Value) Value {
			if len(args) == 0 || args[0].Type != ValArray {
				return NilValue
			}
			arr := make([]Value, len(args[0].AsArray()))
			copy(arr, args[0].AsArray())
			sort.Slice(arr, func(i, j int) bool {
				return arr[i].AsNumber() < arr[j].AsNumber()
			})
			return ArrayVal(arr)
		}
	case "reverse":
		return func(args []Value) Value {
			if len(args) == 0 || args[0].Type != ValArray {
				return NilValue
			}
			src := args[0].AsArray()
			arr := make([]Value, len(src))
			for i, v := range src {
				arr[len(src)-1-i] = v
			}
			return ArrayVal(arr)
		}
	case "abs":
		return func(args []Value) Value {
			if len(args) == 0 {
				return IntVal(0)
			}
			v := args[0]
			if v.Type == ValInt {
				n := v.AsInt()
				if n < 0 {
					return IntVal(-n)
				}
				return v
			}
			return FloatVal(math.Abs(v.AsNumber()))
		}
	case "max":
		return func(args []Value) Value {
			if len(args) < 2 {
				return NilValue
			}
			if args[0].AsNumber() >= args[1].AsNumber() {
				return args[0]
			}
			return args[1]
		}
	case "min":
		return func(args []Value) Value {
			if len(args) < 2 {
				return NilValue
			}
			if args[0].AsNumber() <= args[1].AsNumber() {
				return args[0]
			}
			return args[1]
		}
	case "range":
		return func(args []Value) Value {
			if len(args) == 0 {
				return ArrayVal([]Value{})
			}
			n := int(args[0].AsInt())
			arr := make([]Value, n)
			for i := 0; i < n; i++ {
				arr[i] = IntVal(int64(i))
			}
			return ArrayVal(arr)
		}
	case "slice":
		return func(args []Value) Value {
			if len(args) < 3 || args[0].Type != ValArray {
				return NilValue
			}
			arr := args[0].AsArray()
			start := int(args[1].AsInt())
			end := int(args[2].AsInt())
			if start < 0 {
				start = 0
			}
			if end > len(arr) {
				end = len(arr)
			}
			if start >= end {
				return ArrayVal([]Value{})
			}
			cp := make([]Value, end-start)
			copy(cp, arr[start:end])
			return ArrayVal(cp)
		}
	// --- Type checking builtins ---
	case "isInt":
		return func(args []Value) Value {
			if len(args) == 0 { return FalseValue }
			return BoolVal(args[0].Type == ValInt)
		}
	case "isFloat":
		return func(args []Value) Value {
			if len(args) == 0 { return FalseValue }
			return BoolVal(args[0].Type == ValFloat)
		}
	case "isString":
		return func(args []Value) Value {
			if len(args) == 0 { return FalseValue }
			return BoolVal(args[0].Type == ValString)
		}
	case "isBool":
		return func(args []Value) Value {
			if len(args) == 0 { return FalseValue }
			return BoolVal(args[0].Type == ValBool)
		}
	case "isNil":
		return func(args []Value) Value {
			if len(args) == 0 { return TrueValue }
			return BoolVal(args[0].Type == ValNil)
		}
	case "isArray":
		return func(args []Value) Value {
			if len(args) == 0 { return FalseValue }
			return BoolVal(args[0].Type == ValArray)
		}
	case "isMap":
		return func(args []Value) Value {
			if len(args) == 0 { return FalseValue }
			return BoolVal(args[0].Type == ValMap)
		}
	case "isFunction":
		return func(args []Value) Value {
			if len(args) == 0 { return FalseValue }
			t := args[0].Type
			return BoolVal(t == ValFunction || t == ValClosure || t == ValNativeFunc)
		}
	// --- Conversion builtins ---
	case "toInt":
		return func(args []Value) Value {
			if len(args) == 0 { return IntVal(0) }
			return IntVal(int64(args[0].AsNumber()))
		}
	case "toFloat":
		return func(args []Value) Value {
			if len(args) == 0 { return FloatVal(0) }
			return FloatVal(args[0].AsNumber())
		}
	case "toString":
		return func(args []Value) Value {
			if len(args) == 0 { return StringVal("") }
			return StringVal(args[0].String())
		}
	// --- Assert/panic builtins ---
	case "assert":
		return func(args []Value) Value {
			if len(args) == 0 || !args[0].IsTruthy() {
				msg := "assertion failed"
				if len(args) > 1 && args[1].Type == ValString {
					msg = args[1].AsString()
				}
				panic(msg)
			}
			return NilValue
		}
	case "panic":
		return func(args []Value) Value {
			msg := "panic"
			if len(args) > 0 { msg = args[0].String() }
			panic(msg)
		}
	// --- Array builtins ---
	case "find":
		return func(args []Value) Value {
			if len(args) < 2 || args[0].Type != ValArray { return NilValue }
			arr := args[0].AsArray()
			fn := args[1]
			for _, v := range arr {
				result := vm.callFunction(fn, []Value{v})
				if result.IsTruthy() { return v }
			}
			return NilValue
		}
	case "indexOf":
		return func(args []Value) Value {
			if len(args) < 2 || args[0].Type != ValArray { return IntVal(-1) }
			for i, v := range args[0].AsArray() {
				if v.Equals(args[1]) { return IntVal(int64(i)) }
			}
			return IntVal(-1)
		}
	case "every":
		return func(args []Value) Value {
			if len(args) < 2 || args[0].Type != ValArray { return FalseValue }
			for _, v := range args[0].AsArray() {
				if !vm.callFunction(args[1], []Value{v}).IsTruthy() { return FalseValue }
			}
			return TrueValue
		}
	case "some":
		return func(args []Value) Value {
			if len(args) < 2 || args[0].Type != ValArray { return FalseValue }
			for _, v := range args[0].AsArray() {
				if vm.callFunction(args[1], []Value{v}).IsTruthy() { return TrueValue }
			}
			return FalseValue
		}
	case "flat":
		return func(args []Value) Value {
			if len(args) == 0 || args[0].Type != ValArray { return ArrayVal([]Value{}) }
			var result []Value
			for _, v := range args[0].AsArray() {
				if v.Type == ValArray {
					result = append(result, v.AsArray()...)
				} else {
					result = append(result, v)
				}
			}
			return ArrayVal(result)
		}
	// --- String builtins ---
	case "join":
		return func(args []Value) Value {
			if len(args) < 2 || args[0].Type != ValArray { return StringVal("") }
			arr := args[0].AsArray()
			sep := args[1].AsString()
			parts := make([]string, len(arr))
			for i, v := range arr { parts[i] = v.String() }
			return StringVal(strings.Join(parts, sep))
		}
	case "split":
		return func(args []Value) Value {
			if len(args) < 2 { return ArrayVal([]Value{}) }
			parts := strings.Split(args[0].AsString(), args[1].AsString())
			result := make([]Value, len(parts))
			for i, p := range parts { result[i] = StringVal(p) }
			return ArrayVal(result)
		}
	case "replace":
		return func(args []Value) Value {
			if len(args) < 3 { return NilValue }
			return StringVal(strings.ReplaceAll(args[0].AsString(), args[1].AsString(), args[2].AsString()))
		}
	case "trim":
		return func(args []Value) Value {
			if len(args) == 0 { return StringVal("") }
			return StringVal(strings.TrimSpace(args[0].AsString()))
		}
	case "upper":
		return func(args []Value) Value {
			if len(args) == 0 { return StringVal("") }
			return StringVal(strings.ToUpper(args[0].AsString()))
		}
	case "lower":
		return func(args []Value) Value {
			if len(args) == 0 { return StringVal("") }
			return StringVal(strings.ToLower(args[0].AsString()))
		}
	case "charAt":
		return func(args []Value) Value {
			if len(args) < 2 { return StringVal("") }
			s := []rune(args[0].AsString())
			idx := int(args[1].AsInt())
			if idx < 0 { idx = len(s) + idx }
			if idx < 0 || idx >= len(s) { return StringVal("") }
			return StringVal(string(s[idx]))
		}
	case "startsWith":
		return func(args []Value) Value {
			if len(args) < 2 { return FalseValue }
			return BoolVal(strings.HasPrefix(args[0].AsString(), args[1].AsString()))
		}
	case "endsWith":
		return func(args []Value) Value {
			if len(args) < 2 { return FalseValue }
			return BoolVal(strings.HasSuffix(args[0].AsString(), args[1].AsString()))
		}
	// --- Math builtins ---
	case "floor":
		return func(args []Value) Value {
			if len(args) == 0 { return IntVal(0) }
			return IntVal(int64(math.Floor(args[0].AsNumber())))
		}
	case "ceil":
		return func(args []Value) Value {
			if len(args) == 0 { return IntVal(0) }
			return IntVal(int64(math.Ceil(args[0].AsNumber())))
		}
	case "round":
		return func(args []Value) Value {
			if len(args) == 0 { return IntVal(0) }
			return IntVal(int64(math.Round(args[0].AsNumber())))
		}
	case "sqrt":
		return func(args []Value) Value {
			if len(args) == 0 { return FloatVal(0) }
			return FloatVal(math.Sqrt(args[0].AsNumber()))
		}
	case "pow":
		return func(args []Value) Value {
			if len(args) < 2 { return FloatVal(0) }
			return FloatVal(math.Pow(args[0].AsNumber(), args[1].AsNumber()))
		}
	case "log":
		return func(args []Value) Value {
			if len(args) == 0 { return FloatVal(0) }
			return FloatVal(math.Log(args[0].AsNumber()))
		}
	// --- Map builtins ---
	case "hasKey":
		return func(args []Value) Value {
			if len(args) < 2 || args[0].Type != ValMap { return FalseValue }
			return BoolVal(args[0].AsMap().Contains(args[1]))
		}
	case "merge":
		return func(args []Value) Value {
			if len(args) < 2 { return NilValue }
			result := NewOrderedMap()
			for _, arg := range args {
				if arg.Type != ValMap { continue }
				m := arg.AsMap()
				ks := m.Keys()
				vs := m.Values()
				for i := range ks { result.Set(ks[i], vs[i]) }
			}
			return MapVal(result)
		}
	case "entries":
		return func(args []Value) Value {
			if len(args) == 0 || args[0].Type != ValMap { return ArrayVal([]Value{}) }
			m := args[0].AsMap()
			ks := m.Keys()
			vs := m.Values()
			result := make([]Value, len(ks))
			for i := range ks {
				result[i] = ArrayVal([]Value{ks[i], vs[i]})
			}
			return ArrayVal(result)
		}
	default:
		return nil
	}
}

func (vm *VM) callFunction(fn Value, args []Value) Value {
	switch fn.Type {
	case ValClosure:
		cl := fn.AsClosure()
		oldSp := vm.sp
		oldFp := vm.fp
		vm.push(fn)
		for _, a := range args { vm.push(a) }
		vm.frames[vm.fp] = CallFrame{closure: cl, ip: 0, base: vm.sp - len(args)}
		vm.fp++
		result, err := vm.execute()
		if err != nil { return NilValue }
		vm.sp = oldSp
		vm.fp = oldFp
		return result
	case ValNativeFunc:
		return fn.AsNativeFunc()(args)
	default:
		return NilValue
	}
}

func (vm *VM) registerBuiltins() {
	for i, name := range compiler.BuiltinNames() {
		if fn := vm.resolveBuiltin(name); fn != nil {
			vm.globals[i] = NativeFuncVal(fn)
		}
	}
}