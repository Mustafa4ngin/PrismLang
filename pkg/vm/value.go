package vm

import (
	"fmt"
	"strings"

	"github.com/Mustafa4ngin/PrismLang/pkg/compiler"
)

type ValueType int

const (
	ValNil ValueType = iota
	ValBool
	ValInt
	ValFloat
	ValString
	ValArray
	ValMap
	ValFunction
	ValNativeFunc
	ValClosure
)

type Value struct {
	Type ValueType
	data interface{}
}

var NilValue = Value{Type: ValNil, data: nil}
var TrueValue = Value{Type: ValBool, data: true}
var FalseValue = Value{Type: ValBool, data: false}

func IntVal(v int64) Value      { return Value{Type: ValInt, data: v} }
func FloatVal(v float64) Value  { return Value{Type: ValFloat, data: v} }
func StringVal(v string) Value  { return Value{Type: ValString, data: v} }
func BoolVal(v bool) Value {
	if v {
		return TrueValue
	}
	return FalseValue
}

func ArrayVal(elems []Value) Value {
	return Value{Type: ValArray, data: elems}
}

func MapVal(m *OrderedMap) Value {
	return Value{Type: ValMap, data: m}
}

func FunctionVal(fn *compiler.FunctionObj) Value {
	return Value{Type: ValFunction, data: fn}
}

func NativeFuncVal(fn NativeFunction) Value {
	return Value{Type: ValNativeFunc, data: fn}
}

func ClosureVal(cl *Closure) Value {
	return Value{Type: ValClosure, data: cl}
}

func (v Value) AsInt() int64          { return v.data.(int64) }
func (v Value) AsFloat() float64      { return v.data.(float64) }
func (v Value) AsBool() bool          { return v.data.(bool) }
func (v Value) AsString() string      { return v.data.(string) }
func (v Value) AsArray() []Value      { return v.data.([]Value) }
func (v Value) AsMap() *OrderedMap    { return v.data.(*OrderedMap) }
func (v Value) AsFunction() *compiler.FunctionObj { return v.data.(*compiler.FunctionObj) }
func (v Value) AsNativeFunc() NativeFunction      { return v.data.(NativeFunction) }
func (v Value) AsClosure() *Closure               { return v.data.(*Closure) }

func (v Value) AsNumber() float64 {
	switch v.Type {
	case ValInt:
		return float64(v.AsInt())
	case ValFloat:
		return v.AsFloat()
	default:
		return 0
	}
}

func (v Value) IsTruthy() bool {
	switch v.Type {
	case ValNil:
		return false
	case ValBool:
		return v.AsBool()
	case ValInt:
		return v.AsInt() != 0
	case ValFloat:
		return v.AsFloat() != 0
	case ValString:
		return len(v.AsString()) > 0
	case ValArray:
		return len(v.AsArray()) > 0
	default:
		return true
	}
}

func (v Value) Equals(other Value) bool {
	if v.Type == ValNil && other.Type == ValNil {
		return true
	}
	if v.Type == ValNil || other.Type == ValNil {
		return false
	}
	if v.Type != other.Type {
		if (v.Type == ValInt || v.Type == ValFloat) && (other.Type == ValInt || other.Type == ValFloat) {
			return v.AsNumber() == other.AsNumber()
		}
		return false
	}
	switch v.Type {
	case ValBool:
		return v.AsBool() == other.AsBool()
	case ValInt:
		return v.AsInt() == other.AsInt()
	case ValFloat:
		return v.AsFloat() == other.AsFloat()
	case ValString:
		return v.AsString() == other.AsString()
	default:
		return false
	}
}

func (v Value) String() string {
	switch v.Type {
	case ValNil:
		return "nil"
	case ValBool:
		if v.AsBool() {
			return "true"
		}
		return "false"
	case ValInt:
		return fmt.Sprintf("%d", v.AsInt())
	case ValFloat:
		return fmt.Sprintf("%g", v.AsFloat())
	case ValString:
		return v.AsString()
	case ValArray:
		elems := v.AsArray()
		parts := make([]string, len(elems))
		for i, e := range elems {
			parts[i] = e.String()
		}
		return fmt.Sprintf("[%s]", strings.Join(parts, ", "))
	case ValMap:
		return v.AsMap().String()
	case ValFunction:
		fn := v.AsFunction()
		return fmt.Sprintf("<fn %s>", fn.Name)
	case ValNativeFunc:
		return "<native fn>"
	case ValClosure:
		cl := v.AsClosure()
		return fmt.Sprintf("<closure %s>", cl.Function.Name)
	default:
		return "<unknown>"
	}
}

type NativeFunction func(args []Value) Value

type Closure struct {
	Function *compiler.FunctionObj
	Upvalues []*Upvalue
}

type Upvalue struct {
	Value    *Value
	Closed   Value
	Location int
}

type OrderedMap struct {
	keys   []Value
	values []Value
}

func NewOrderedMap() *OrderedMap {
	return &OrderedMap{}
}

func (m *OrderedMap) Set(key, value Value) {
	for i, k := range m.keys {
		if k.Equals(key) {
			m.values[i] = value
			return
		}
	}
	m.keys = append(m.keys, key)
	m.values = append(m.values, value)
}

func (m *OrderedMap) Get(key Value) (Value, bool) {
	for i, k := range m.keys {
		if k.Equals(key) {
			return m.values[i], true
		}
	}
	return NilValue, false
}

func (m *OrderedMap) Delete(key Value) bool {
	for i, k := range m.keys {
		if k.Equals(key) {
			m.keys = append(m.keys[:i], m.keys[i+1:]...)
			m.values = append(m.values[:i], m.values[i+1:]...)
			return true
		}
	}
	return false
}

func (m *OrderedMap) Len() int { return len(m.keys) }

func (m *OrderedMap) Keys() []Value {
	cp := make([]Value, len(m.keys))
	copy(cp, m.keys)
	return cp
}

func (m *OrderedMap) Values() []Value {
	cp := make([]Value, len(m.values))
	copy(cp, m.values)
	return cp
}

func (m *OrderedMap) Contains(key Value) bool {
	for _, k := range m.keys {
		if k.Equals(key) {
			return true
		}
	}
	return false
}

func (m *OrderedMap) String() string {
	pairs := make([]string, len(m.keys))
	for i := range m.keys {
		pairs[i] = fmt.Sprintf("%s: %s", m.keys[i], m.values[i])
	}
	return fmt.Sprintf("{%s}", strings.Join(pairs, ", "))
}