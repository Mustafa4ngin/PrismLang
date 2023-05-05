package typechecker

import (
	"fmt"
	"strings"
)

type TypeKind int

const (
	TypeInt TypeKind = iota
	TypeFloat
	TypeBool
	TypeString
	TypeNil
	TypeArray
	TypeMap
	TypeFunction
	TypeAny
	TypeVoid
	TypeUnknown
)

func (k TypeKind) String() string {
	switch k {
	case TypeInt:
		return "int"
	case TypeFloat:
		return "float"
	case TypeBool:
		return "bool"
	case TypeString:
		return "string"
	case TypeNil:
		return "nil"
	case TypeArray:
		return "array"
	case TypeMap:
		return "map"
	case TypeFunction:
		return "function"
	case TypeAny:
		return "any"
	case TypeVoid:
		return "void"
	case TypeUnknown:
		return "unknown"
	default:
		return fmt.Sprintf("TypeKind(%d)", int(k))
	}
}

type Type struct {
	Kind     TypeKind
	ElemType *Type   // for arrays
	KeyType  *Type   // for maps
	ValType  *Type   // for maps
	Params   []*Type // for functions
	Return   *Type   // for functions
	Arity    int     // for functions
}

func NewType(kind TypeKind) *Type {
	return &Type{Kind: kind}
}

var (
	intSingleton     = &Type{Kind: TypeInt}
	floatSingleton   = &Type{Kind: TypeFloat}
	boolSingleton    = &Type{Kind: TypeBool}
	stringSingleton  = &Type{Kind: TypeString}
	nilSingleton     = &Type{Kind: TypeNil}
	anySingleton     = &Type{Kind: TypeAny}
	voidSingleton    = &Type{Kind: TypeVoid}
	unknownSingleton = &Type{Kind: TypeUnknown}
)

func IntType() *Type     { return intSingleton }
func FloatType() *Type   { return floatSingleton }
func BoolType() *Type    { return boolSingleton }
func StringType() *Type  { return stringSingleton }
func NilType() *Type     { return nilSingleton }
func AnyType() *Type     { return anySingleton }
func VoidType() *Type    { return voidSingleton }
func UnknownType() *Type { return unknownSingleton }

func ArrayType(elem *Type) *Type {
	return &Type{Kind: TypeArray, ElemType: elem}
}

func MapType(key, val *Type) *Type {
	return &Type{Kind: TypeMap, KeyType: key, ValType: val}
}

func FunctionType(params []*Type, ret *Type) *Type {
	return &Type{Kind: TypeFunction, Params: params, Return: ret, Arity: len(params)}
}

func (t *Type) String() string {
	switch t.Kind {
	case TypeArray:
		if t.ElemType != nil {
			return fmt.Sprintf("array<%s>", t.ElemType)
		}
		return "array<any>"
	case TypeMap:
		k := "any"
		v := "any"
		if t.KeyType != nil {
			k = t.KeyType.String()
		}
		if t.ValType != nil {
			v = t.ValType.String()
		}
		return fmt.Sprintf("map<%s, %s>", k, v)
	case TypeFunction:
		params := make([]string, len(t.Params))
		for i, p := range t.Params {
			params[i] = p.String()
		}
		ret := "void"
		if t.Return != nil {
			ret = t.Return.String()
		}
		return fmt.Sprintf("fn(%s) -> %s", strings.Join(params, ", "), ret)
	default:
		return t.Kind.String()
	}
}

func (t *Type) Equals(other *Type) bool {
	if t.Kind == TypeAny || other.Kind == TypeAny {
		return true
	}
	if t.Kind == TypeUnknown || other.Kind == TypeUnknown {
		return true
	}
	if t.Kind != other.Kind {
		return false
	}
	switch t.Kind {
	case TypeArray:
		if t.ElemType != nil && other.ElemType != nil {
			return t.ElemType.Equals(other.ElemType)
		}
		return true
	case TypeMap:
		keysMatch := true
		valsMatch := true
		if t.KeyType != nil && other.KeyType != nil {
			keysMatch = t.KeyType.Equals(other.KeyType)
		}
		if t.ValType != nil && other.ValType != nil {
			valsMatch = t.ValType.Equals(other.ValType)
		}
		return keysMatch && valsMatch
	case TypeFunction:
		if t.Arity != other.Arity {
			return false
		}
		for i := range t.Params {
			if !t.Params[i].Equals(other.Params[i]) {
				return false
			}
		}
		if t.Return != nil && other.Return != nil {
			return t.Return.Equals(other.Return)
		}
		return true
	default:
		return true
	}
}

func IsNumeric(t *Type) bool {
	return t.Kind == TypeInt || t.Kind == TypeFloat || t.Kind == TypeAny
}

func IsComparable(t *Type) bool {
	return t.Kind == TypeInt || t.Kind == TypeFloat || t.Kind == TypeString ||
		t.Kind == TypeBool || t.Kind == TypeAny
}

func IsIterable(t *Type) bool {
	return t.Kind == TypeArray || t.Kind == TypeString || t.Kind == TypeAny
}

func PromoteNumeric(a, b *Type) *Type {
	if a.Kind == TypeFloat || b.Kind == TypeFloat {
		return FloatType()
	}
	return IntType()
}

type Scope struct {
	parent      *Scope
	symbols     map[string]*Type
	lookupCache map[string]*Type
	depth       int
}

func NewScope(parent *Scope) *Scope {
	depth := 0
	if parent != nil {
		depth = parent.depth + 1
	}
	return &Scope{
		parent:      parent,
		symbols:     make(map[string]*Type),
		lookupCache: make(map[string]*Type),
		depth:       depth,
	}
}

func (s *Scope) Define(name string, typ *Type) {
	s.symbols[name] = typ
	s.lookupCache[name] = typ
}

func (s *Scope) Lookup(name string) (*Type, bool) {
	if typ, ok := s.lookupCache[name]; ok {
		return typ, true
	}
	if s.parent != nil {
		typ, ok := s.parent.Lookup(name)
		if ok {
			s.lookupCache[name] = typ
		}
		return typ, ok
	}
	return nil, false
}

func (s *Scope) LookupLocal(name string) (*Type, bool) {
	typ, ok := s.symbols[name]
	return typ, ok
}

func (s *Scope) Depth() int {
	return s.depth
}

func (s *Scope) Names() []string {
	names := make([]string, 0, len(s.symbols))
	for name := range s.symbols {
		names = append(names, name)
	}
	return names
}