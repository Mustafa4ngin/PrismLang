package typechecker

import (
	"fmt"

	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
	"github.com/Mustafa4ngin/PrismLang/pkg/errors"
	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

type Checker struct {
	scope  *Scope
	errors *errors.ErrorList
	inFunction bool
}

func NewChecker() *Checker {
	global := NewScope(nil)
	global.Define("print", FunctionType([]*Type{AnyType()}, VoidType()))
	global.Define("println", FunctionType([]*Type{AnyType()}, VoidType()))
	global.Define("len", FunctionType([]*Type{AnyType()}, IntType()))
	global.Define("str", FunctionType([]*Type{AnyType()}, StringType()))
	global.Define("int", FunctionType([]*Type{AnyType()}, IntType()))
	global.Define("float", FunctionType([]*Type{AnyType()}, FloatType()))
	global.Define("type", FunctionType([]*Type{AnyType()}, StringType()))
	global.Define("push", FunctionType([]*Type{AnyType(), AnyType()}, AnyType()))
	global.Define("pop", FunctionType([]*Type{AnyType()}, AnyType()))
	global.Define("keys", FunctionType([]*Type{AnyType()}, ArrayType(AnyType())))
	global.Define("values", FunctionType([]*Type{AnyType()}, ArrayType(AnyType())))
	global.Define("contains", FunctionType([]*Type{AnyType(), AnyType()}, BoolType()))
	global.Define("slice", FunctionType([]*Type{AnyType(), AnyType(), AnyType()}, AnyType()))
	global.Define("sort", FunctionType([]*Type{AnyType()}, AnyType()))
	global.Define("reverse", FunctionType([]*Type{AnyType()}, AnyType()))
	global.Define("map", FunctionType([]*Type{AnyType(), AnyType()}, AnyType()))
	global.Define("filter", FunctionType([]*Type{AnyType(), AnyType()}, AnyType()))
	global.Define("reduce", FunctionType([]*Type{AnyType(), AnyType(), AnyType()}, AnyType()))
	global.Define("range", FunctionType([]*Type{AnyType()}, ArrayType(IntType())))
	global.Define("abs", FunctionType([]*Type{AnyType()}, AnyType()))
	global.Define("max", FunctionType([]*Type{AnyType(), AnyType()}, AnyType()))
	global.Define("min", FunctionType([]*Type{AnyType(), AnyType()}, AnyType()))
	global.Define("isInt", FunctionType([]*Type{AnyType()}, BoolType()))
	global.Define("isFloat", FunctionType([]*Type{AnyType()}, BoolType()))
	global.Define("isString", FunctionType([]*Type{AnyType()}, BoolType()))
	global.Define("isBool", FunctionType([]*Type{AnyType()}, BoolType()))
	global.Define("isNil", FunctionType([]*Type{AnyType()}, BoolType()))
	global.Define("isArray", FunctionType([]*Type{AnyType()}, BoolType()))
	global.Define("isMap", FunctionType([]*Type{AnyType()}, BoolType()))
	global.Define("isFunction", FunctionType([]*Type{AnyType()}, BoolType()))
	global.Define("toInt", FunctionType([]*Type{AnyType()}, IntType()))
	global.Define("toFloat", FunctionType([]*Type{AnyType()}, FloatType()))
	global.Define("toString", FunctionType([]*Type{AnyType()}, StringType()))
	global.Define("assert", FunctionType([]*Type{AnyType()}, AnyType()))
	global.Define("panic", FunctionType([]*Type{AnyType()}, AnyType()))
	global.Define("find", FunctionType([]*Type{AnyType(), AnyType()}, AnyType()))
	global.Define("indexOf", FunctionType([]*Type{AnyType(), AnyType()}, IntType()))
	global.Define("every", FunctionType([]*Type{AnyType(), AnyType()}, BoolType()))
	global.Define("some", FunctionType([]*Type{AnyType(), AnyType()}, BoolType()))
	global.Define("flat", FunctionType([]*Type{AnyType()}, ArrayType(AnyType())))
	global.Define("join", FunctionType([]*Type{AnyType(), AnyType()}, StringType()))
	global.Define("split", FunctionType([]*Type{AnyType(), AnyType()}, ArrayType(StringType())))
	global.Define("replace", FunctionType([]*Type{AnyType(), AnyType(), AnyType()}, StringType()))
	global.Define("trim", FunctionType([]*Type{AnyType()}, StringType()))
	global.Define("upper", FunctionType([]*Type{AnyType()}, StringType()))
	global.Define("lower", FunctionType([]*Type{AnyType()}, StringType()))
	global.Define("charAt", FunctionType([]*Type{AnyType(), AnyType()}, StringType()))
	global.Define("startsWith", FunctionType([]*Type{AnyType(), AnyType()}, BoolType()))
	global.Define("endsWith", FunctionType([]*Type{AnyType(), AnyType()}, BoolType()))
	global.Define("floor", FunctionType([]*Type{AnyType()}, IntType()))
	global.Define("ceil", FunctionType([]*Type{AnyType()}, IntType()))
	global.Define("round", FunctionType([]*Type{AnyType()}, IntType()))
	global.Define("sqrt", FunctionType([]*Type{AnyType()}, FloatType()))
	global.Define("pow", FunctionType([]*Type{AnyType(), AnyType()}, FloatType()))
	global.Define("log", FunctionType([]*Type{AnyType()}, FloatType()))
	global.Define("hasKey", FunctionType([]*Type{AnyType(), AnyType()}, BoolType()))
	global.Define("merge", FunctionType([]*Type{AnyType(), AnyType()}, AnyType()))
	global.Define("entries", FunctionType([]*Type{AnyType()}, ArrayType(AnyType())))

	return &Checker{
		scope:  global,
		errors: errors.NewErrorList(),
	}
}

func (c *Checker) Errors() *errors.ErrorList {
	return c.errors
}

func (c *Checker) Check(program *ast.Program) {
	for _, stmt := range program.Stmts {
		c.checkStmt(stmt)
	}
}

func (c *Checker) addError(span token.Span, msg string) {
	c.errors.AddError(errors.PhaseTypeChecker, span, msg)
}

func (c *Checker) addWarning(span token.Span, msg string) {
	c.errors.AddWarning(errors.PhaseTypeChecker, span, msg)
}

func (c *Checker) pushScope() {
	c.scope = NewScope(c.scope)
}

func (c *Checker) popScope() {
	c.scope = c.scope.parent
}

func (c *Checker) checkStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.LetStmt:
		c.checkLetStmt(s)
	case *ast.ReturnStmt:
		c.checkReturnStmt(s)
	case *ast.WhileStmt:
		c.checkWhileStmt(s)
	case *ast.ForStmt:
		c.checkForStmt(s)
	case *ast.BreakStmt:
		// already validated in parser
	case *ast.ContinueStmt:
		// already validated in parser
	case *ast.ExprStmt:
		c.checkExpr(s.Expression)
	case *ast.BlockStmt:
		c.checkBlock(s)
	}
}

func (c *Checker) checkLetStmt(stmt *ast.LetStmt) {
	valType := c.checkExpr(stmt.Value)
	if _, exists := c.scope.LookupLocal(stmt.Name); exists {
		c.addWarning(stmt.Pos, fmt.Sprintf("variable '%s' shadows existing binding", stmt.Name))
	}
	c.scope.Define(stmt.Name, valType)
}

func (c *Checker) checkReturnStmt(stmt *ast.ReturnStmt) {
	if !c.inFunction {
		c.addError(stmt.Pos, "'return' outside of function")
		return
	}
	if stmt.Value != nil {
		c.checkExpr(stmt.Value)
	}
}

func (c *Checker) checkWhileStmt(stmt *ast.WhileStmt) {
	condType := c.checkExpr(stmt.Condition)
	if condType.Kind != TypeBool && condType.Kind != TypeAny {
		c.addWarning(stmt.Condition.Span(),
			fmt.Sprintf("while condition has type '%s', expected 'bool'", condType))
	}
	c.pushScope()
	c.checkBlock(stmt.Body)
	c.popScope()
}

func (c *Checker) checkForStmt(stmt *ast.ForStmt) {
	iterType := c.checkExpr(stmt.Iterable)
	if !IsIterable(iterType) {
		c.addError(stmt.Iterable.Span(),
			fmt.Sprintf("cannot iterate over type '%s'", iterType))
	}
	c.pushScope()
	var elemType *Type
	if iterType.Kind == TypeArray && iterType.ElemType != nil {
		elemType = iterType.ElemType
	} else if iterType.Kind == TypeString {
		elemType = StringType()
	} else {
		elemType = AnyType()
	}
	c.scope.Define(stmt.Variable, elemType)
	c.checkBlock(stmt.Body)
	c.popScope()
}

func (c *Checker) checkBlock(block *ast.BlockStmt) {
	for _, stmt := range block.Stmts {
		c.checkStmt(stmt)
	}
}

func (c *Checker) checkExpr(expr ast.Expr) *Type {
	switch e := expr.(type) {
	case *ast.IntLiteral:
		return IntType()
	case *ast.FloatLiteral:
		return FloatType()
	case *ast.BoolLiteral:
		return BoolType()
	case *ast.StringLiteral:
		return StringType()
	case *ast.NilLiteral:
		return NilType()
	case *ast.Identifier:
		return c.checkIdentifier(e)
	case *ast.UnaryExpr:
		return c.checkUnary(e)
	case *ast.BinaryExpr:
		return c.checkBinary(e)
	case *ast.CallExpr:
		return c.checkCall(e)
	case *ast.IndexExpr:
		return c.checkIndex(e)
	case *ast.MemberExpr:
		return c.checkMember(e)
	case *ast.ArrayLiteral:
		return c.checkArray(e)
	case *ast.MapLiteral:
		return c.checkMap(e)
	case *ast.IfExpr:
		return c.checkIf(e)
	case *ast.FnExpr:
		return c.checkFn(e)
	case *ast.AssignExpr:
		return c.checkAssign(e)
	default:
		return AnyType()
	}
}

func (c *Checker) checkIdentifier(id *ast.Identifier) *Type {
	typ, ok := c.scope.Lookup(id.Name)
	if !ok {
		c.addError(id.Pos, fmt.Sprintf("undefined variable '%s'", id.Name))
		return AnyType()
	}
	return typ
}

func (c *Checker) checkUnary(expr *ast.UnaryExpr) *Type {
	operandType := c.checkExpr(expr.Operand)
	switch expr.Op {
	case token.TOKEN_MINUS:
		if !IsNumeric(operandType) {
			c.addError(expr.Pos, fmt.Sprintf("cannot negate type '%s'", operandType))
		}
		return operandType
	case token.TOKEN_NOT:
		if operandType.Kind != TypeBool && operandType.Kind != TypeAny {
			c.addWarning(expr.Pos, fmt.Sprintf("'not' applied to type '%s'", operandType))
		}
		return BoolType()
	default:
		return AnyType()
	}
}

func (c *Checker) checkBinary(expr *ast.BinaryExpr) *Type {
	leftType := c.checkExpr(expr.Left)
	rightType := c.checkExpr(expr.Right)

	switch expr.Op {
	case token.TOKEN_PLUS:
		if leftType.Kind == TypeString || rightType.Kind == TypeString {
			return StringType()
		}
		if !IsNumeric(leftType) || !IsNumeric(rightType) {
			c.addError(expr.Pos,
				fmt.Sprintf("cannot add '%s' and '%s'", leftType, rightType))
			return AnyType()
		}
		return PromoteNumeric(leftType, rightType)

	case token.TOKEN_MINUS, token.TOKEN_STAR, token.TOKEN_SLASH, token.TOKEN_PERCENT, token.TOKEN_POWER:
		if !IsNumeric(leftType) || !IsNumeric(rightType) {
			c.addError(expr.Pos,
				fmt.Sprintf("arithmetic on '%s' and '%s'", leftType, rightType))
			return AnyType()
		}
		return PromoteNumeric(leftType, rightType)

	case token.TOKEN_EQ, token.TOKEN_NEQ:
		return BoolType()

	case token.TOKEN_LT, token.TOKEN_GT, token.TOKEN_LTE, token.TOKEN_GTE:
		if !IsComparable(leftType) || !IsComparable(rightType) {
			c.addError(expr.Pos,
				fmt.Sprintf("cannot compare '%s' and '%s'", leftType, rightType))
		}
		return BoolType()

	case token.TOKEN_AND, token.TOKEN_OR:
		return BoolType()

	default:
		return AnyType()
	}
}

func (c *Checker) checkCall(expr *ast.CallExpr) *Type {
	calleeType := c.checkExpr(expr.Callee)
	for _, arg := range expr.Args {
		c.checkExpr(arg)
	}

	if calleeType.Kind == TypeAny || calleeType.Kind == TypeUnknown {
		return AnyType()
	}

	if calleeType.Kind != TypeFunction {
		c.addError(expr.Pos, fmt.Sprintf("'%s' is not callable (type '%s')", expr.Callee, calleeType))
		return AnyType()
	}

	if calleeType.Arity != len(expr.Args) && calleeType.Arity >= 0 {
		if id, ok := expr.Callee.(*ast.Identifier); ok {
			if id.Name != "range" && id.Name != "print" && id.Name != "println" &&
				id.Name != "max" && id.Name != "min" && id.Name != "slice" {
				c.addWarning(expr.Pos,
					fmt.Sprintf("function expects %d arguments, got %d", calleeType.Arity, len(expr.Args)))
			}
		}
	}

	if calleeType.Return != nil {
		return calleeType.Return
	}
	return AnyType()
}

func (c *Checker) checkIndex(expr *ast.IndexExpr) *Type {
	objType := c.checkExpr(expr.Object)
	idxType := c.checkExpr(expr.Index)

	switch objType.Kind {
	case TypeArray:
		if idxType.Kind != TypeInt && idxType.Kind != TypeAny {
			c.addError(expr.Index.Span(), "array index must be int")
		}
		if objType.ElemType != nil {
			return objType.ElemType
		}
		return AnyType()
	case TypeMap:
		if objType.ValType != nil {
			return objType.ValType
		}
		return AnyType()
	case TypeString:
		if idxType.Kind != TypeInt && idxType.Kind != TypeAny {
			c.addError(expr.Index.Span(), "string index must be int")
		}
		return StringType()
	case TypeAny:
		return AnyType()
	default:
		c.addError(expr.Pos, fmt.Sprintf("cannot index into type '%s'", objType))
		return AnyType()
	}
}

func (c *Checker) checkMember(expr *ast.MemberExpr) *Type {
	c.checkExpr(expr.Object)
	return AnyType()
}

func (c *Checker) checkArray(expr *ast.ArrayLiteral) *Type {
	if len(expr.Elements) == 0 {
		return ArrayType(AnyType())
	}
	elemType := c.checkExpr(expr.Elements[0])
	for _, elem := range expr.Elements[1:] {
		t := c.checkExpr(elem)
		if !t.Equals(elemType) {
			elemType = AnyType()
		}
	}
	return ArrayType(elemType)
}

func (c *Checker) checkMap(expr *ast.MapLiteral) *Type {
	if len(expr.Keys) == 0 {
		return MapType(AnyType(), AnyType())
	}
	keyType := c.checkExpr(expr.Keys[0])
	valType := c.checkExpr(expr.Values[0])
	for i := 1; i < len(expr.Keys); i++ {
		kt := c.checkExpr(expr.Keys[i])
		vt := c.checkExpr(expr.Values[i])
		if !kt.Equals(keyType) {
			keyType = AnyType()
		}
		if !vt.Equals(valType) {
			valType = AnyType()
		}
	}
	return MapType(keyType, valType)
}

func (c *Checker) checkIf(expr *ast.IfExpr) *Type {
	condType := c.checkExpr(expr.Condition)
	if condType.Kind != TypeBool && condType.Kind != TypeAny {
		c.addWarning(expr.Condition.Span(),
			fmt.Sprintf("if condition has type '%s', expected 'bool'", condType))
	}

	c.pushScope()
	var thenType *Type
	if len(expr.Then.Stmts) > 0 {
		for _, s := range expr.Then.Stmts {
			c.checkStmt(s)
		}
		lastStmt := expr.Then.Stmts[len(expr.Then.Stmts)-1]
		if es, ok := lastStmt.(*ast.ExprStmt); ok {
			thenType = c.checkExpr(es.Expression)
		}
	}
	c.popScope()

	if expr.Else != nil {
		c.pushScope()
		switch e := expr.Else.(type) {
		case *ast.BlockStmt:
			c.checkBlock(e)
		case *ast.IfExpr:
			c.checkIf(e)
		}
		c.popScope()
	}

	if thenType != nil {
		return thenType
	}
	return AnyType()
}

func (c *Checker) checkFn(expr *ast.FnExpr) *Type {
	params := make([]*Type, len(expr.Params))
	for i := range params {
		params[i] = AnyType()
	}
	fnType := FunctionType(params, AnyType())

	if expr.Name != "" {
		c.scope.Define(expr.Name, fnType)
	}

	c.pushScope()
	prevInFunction := c.inFunction
	c.inFunction = true
	for _, param := range expr.Params {
		c.scope.Define(param, AnyType())
	}
	c.checkBlock(expr.Body)
	c.inFunction = prevInFunction
	c.popScope()

	return fnType
}

func (c *Checker) checkAssign(expr *ast.AssignExpr) *Type {
	valType := c.checkExpr(expr.Value)

	if id, ok := expr.Target.(*ast.Identifier); ok {
		if _, exists := c.scope.Lookup(id.Name); !exists {
			c.addError(id.Pos, fmt.Sprintf("undefined variable '%s'", id.Name))
		}
		c.scope.Define(id.Name, valType)
	} else {
		c.checkExpr(expr.Target)
	}

	return valType
}

func CheckProgram(program *ast.Program) *errors.ErrorList {
	checker := NewChecker()
	checker.Check(program)
	return checker.Errors()
}