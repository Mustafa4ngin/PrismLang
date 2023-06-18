package vm

const smallIntMin = -128
const smallIntMax = 127
const smallIntRange = smallIntMax - smallIntMin + 1

var smallInts [smallIntRange]Value

func init() {
	for i := 0; i < smallIntRange; i++ {
		smallInts[i] = Value{Type: ValInt, data: int64(i + smallIntMin)}
	}
}

func CachedIntVal(v int64) Value {
	if v >= smallIntMin && v <= smallIntMax {
		return smallInts[v-smallIntMin]
	}
	return Value{Type: ValInt, data: v}
}

var emptyStringVal = Value{Type: ValString, data: ""}
var zeroIntVal = Value{Type: ValInt, data: int64(0)}
var oneIntVal = Value{Type: ValInt, data: int64(1)}

func CachedStringVal(s string) Value {
	if s == "" {
		return emptyStringVal
	}
	return Value{Type: ValString, data: s}
}