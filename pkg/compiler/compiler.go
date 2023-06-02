package compiler

import (
	"fmt"

	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
	"github.com/Mustafa4ngin/PrismLang/pkg/errors"
	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

type local struct {
	name  string
	depth int
}

type loopContext struct {
	startOffset  int
	breakPatches []int
}

type compilerScope struct {
	function   *FunctionObj
	locals     []local
	localIndex map[string]int
	upvalues   []UpvalueRef
	scopeDepth int
	loops      []loopContext
	parent     *compilerScope
}

type Compiler struct {
	current *compilerScope
	globals map[string]int
	errors  *errors.ErrorList
}

var builtinNames = []string{
	"print", "println", "len", "str", "int", "float", "type",
	"push", "pop", "keys", "values", "contains", "sort", "reverse",
	"abs", "max", "min", "range", "slice",
	"map", "filter", "reduce",
	"isInt", "isFloat", "isString", "isBool", "isNil", "isArray", "isMap", "isFunction",
	"toInt", "toFloat", "toString",
	"assert", "panic",
	"find", "indexOf", "every", "some", "flat",
	"join", "split", "replace", "trim", "upper", "lower",
	"charAt", "startsWith", "endsWith",
	"floor", "ceil", "round", "sqrt", "pow", "log",
	"hasKey", "merge", "entries",
}

func NewCompiler() *Compiler {
	main := NewFunctionObj("<main>", 0)
	scope := &compilerScope{
		function:   main,
		locals:     make([]local, 0),
		localIndex: make(map[string]int),
		upvalues:   make([]UpvalueRef, 0),
	}
	globals := make(map[string]int)
	for i, name := range builtinNames {
		globals[name] = i
	}
	return &Compiler{
		current: scope,
		globals: globals,
		errors:  errors.NewErrorList(),
	}
}

func BuiltinNames() []string {
	return builtinNames
}

func (c *Compiler) Errors() *errors.ErrorList { return c.errors }

func (c *Compiler) chunk() *Chunk { return c.current.function.Chunk }

func (c *Compiler) emit(op Opcode, line int) int {
	return c.chunk().WriteOp(op, line)
}

func (c *Compiler) emitWithOperand(op Opcode, operand uint16, line int) int {
	offset := c.chunk().WriteOp(op, line)
	c.chunk().WriteOperand(operand, line)
	return offset
}

func (c *Compiler) emitConstant(val interface{}, line int) {
	idx := c.chunk().AddConstant(val)
	c.emitWithOperand(OpConstant, uint16(idx), line)
}

func (c *Compiler) emitJump(op Opcode, line int) int {
	c.chunk().WriteOp(op, line)
	offset := len(c.chunk().Code)
	c.chunk().Write(0xFF, line)
	c.chunk().Write(0xFF, line)
	return offset
}

func (c *Compiler) emitLoop(loopStart int, line int) {
	c.chunk().WriteOp(OpLoop, line)
	offset := len(c.chunk().Code) + 2 - loopStart
	c.chunk().WriteOperand(uint16(offset), line)
}

func (c *Compiler) patchJump(offset int) {
	c.chunk().PatchJump(offset)
}

func (c *Compiler) addError(span token.Span, msg string) {
	c.errors.AddError(errors.PhaseCompiler, span, msg)
}

func (c *Compiler) Compile(program *ast.Program) *FunctionObj {
	for _, stmt := range program.Stmts {
		c.compileStmt(stmt)
	}
	c.emit(OpNil, 0)
	c.emit(OpReturn, 0)
	return c.current.function
}

func (c *Compiler) beginScope() {
	c.current.scopeDepth++
}

func (c *Compiler) endScope(line int) {
	c.current.scopeDepth--
	for len(c.current.locals) > 0 {
		last := c.current.locals[len(c.current.locals)-1]
		if last.depth <= c.current.scopeDepth {
			break
		}
		c.emit(OpPop, line)
		delete(c.current.localIndex, last.name)
		c.current.locals = c.current.locals[:len(c.current.locals)-1]
	}
}

func (c *Compiler) addLocal(name string) int {
	idx := len(c.current.locals)
	c.current.locals = append(c.current.locals, local{
		name:  name,
		depth: c.current.scopeDepth,
	})
	c.current.localIndex[name] = idx
	return idx
}

func (c *Compiler) resolveLocal(name string) int {
	if idx, ok := c.current.localIndex[name]; ok {
		return idx
	}
	return -1
}

func (c *Compiler) resolveUpvalue(scope *compilerScope, name string) int {
	if scope.parent == nil {
		return -1
	}

	localIdx := -1
	for i := len(scope.parent.locals) - 1; i >= 0; i-- {
		if scope.parent.locals[i].name == name {
			localIdx = i
			break
		}
	}
	if localIdx != -1 {
		return c.addUpvalue(scope, localIdx, true)
	}

	upvalueIdx := c.resolveUpvalue(scope.parent, name)
	if upvalueIdx != -1 {
		return c.addUpvalue(scope, upvalueIdx, false)
	}

	return -1
}

func (c *Compiler) addUpvalue(scope *compilerScope, index int, isLocal bool) int {
	for i, uv := range scope.upvalues {
		if uv.Index == index && uv.IsLocal == isLocal {
			return i
		}
	}
	scope.upvalues = append(scope.upvalues, UpvalueRef{Index: index, IsLocal: isLocal})
	scope.function.UpvalueCount = len(scope.upvalues)
	return len(scope.upvalues) - 1
}

func (c *Compiler) resolveGlobal(name string) int {
	if idx, ok := c.globals[name]; ok {
		return idx
	}
	idx := len(c.globals)
	c.globals[name] = idx
	return idx
}

func (c *Compiler) TestResolveGlobal(name string) int {
	return c.resolveGlobal(name)
}

func (c *Compiler) Globals() map[string]int {
	return c.globals
}

func (c *Compiler) pushLoop(start int) {
	c.current.loops = append(c.current.loops, loopContext{
		startOffset: start,
	})
}

func (c *Compiler) popLoop(line int) {
	loop := c.current.loops[len(c.current.loops)-1]
	c.current.loops = c.current.loops[:len(c.current.loops)-1]
	for _, patch := range loop.breakPatches {
		c.patchJump(patch)
	}
	_ = line
}

func (c *Compiler) currentLoop() *loopContext {
	if len(c.current.loops) == 0 {
		return nil
	}
	return &c.current.loops[len(c.current.loops)-1]
}

// --- Statement compilation ---

func (c *Compiler) compileStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.LetStmt:
		c.compileLetStmt(s)
	case *ast.ReturnStmt:
		c.compileReturnStmt(s)
	case *ast.WhileStmt:
		c.compileWhileStmt(s)
	case *ast.ForStmt:
		c.compileForStmt(s)
	case *ast.BreakStmt:
		c.compileBreakStmt(s)
	case *ast.ContinueStmt:
		c.compileContinueStmt(s)
	case *ast.ExprStmt:
		if ifExpr, ok := s.Expression.(*ast.IfExpr); ok {
			c.compileIfStmt(ifExpr)
		} else {
			c.compileExpr(s.Expression)
			c.emit(OpPop, s.Pos.Start.Line)
		}
	case *ast.BlockStmt:
		c.beginScope()
		for _, st := range s.Stmts {
			c.compileStmt(st)
		}
		c.endScope(s.Pos.End.Line)
	}
}

func (c *Compiler) compileLetStmt(stmt *ast.LetStmt) {
	c.compileExpr(stmt.Value)
	line := stmt.Pos.Start.Line
	if c.current.scopeDepth > 0 {
		c.addLocal(stmt.Name)
	} else {
		idx := c.resolveGlobal(stmt.Name)
		c.emitWithOperand(OpSetGlobal, uint16(idx), line)
		c.emit(OpPop, line)
	}
}

func (c *Compiler) compileReturnStmt(stmt *ast.ReturnStmt) {
	line := stmt.Pos.Start.Line
	if stmt.Value != nil {
		c.compileExpr(stmt.Value)
		c.emit(OpReturn, line)
	} else {
		c.emit(OpReturnNil, line)
	}
}

func (c *Compiler) compileWhileStmt(stmt *ast.WhileStmt) {
	line := stmt.Pos.Start.Line
	loopStart := len(c.chunk().Code)
	c.pushLoop(loopStart)

	c.compileExpr(stmt.Condition)
	exitJump := c.emitJump(OpJumpIfFalse, line)
	c.emit(OpPop, line)

	c.beginScope()
	for _, s := range stmt.Body.Stmts {
		c.compileStmt(s)
	}
	c.endScope(line)

	c.emitLoop(loopStart, line)
	c.patchJump(exitJump)
	c.emit(OpPop, line)
	c.popLoop(line)
}

func (c *Compiler) compileForStmt(stmt *ast.ForStmt) {
	line := stmt.Pos.Start.Line
	c.compileExpr(stmt.Iterable)

	c.emitConstant(int64(0), line)
	iterIdx := c.addLocal("$iter_idx")
	arrIdx := iterIdx - 1

	loopStart := len(c.chunk().Code)
	c.pushLoop(loopStart)

	c.emitWithOperand(OpGetLocal, uint16(iterIdx), line)
	c.emitWithOperand(OpGetLocal, uint16(arrIdx), line)
	c.emit(OpCall, line)
	c.chunk().WriteOperand(1, line)

	exitJump := c.emitJump(OpJumpIfFalse, line)
	c.emit(OpPop, line)

	c.beginScope()
	c.emitWithOperand(OpGetLocal, uint16(arrIdx), line)
	c.emitWithOperand(OpGetLocal, uint16(iterIdx), line)
	c.emit(OpIndex, line)
	c.addLocal(stmt.Variable)

	for _, s := range stmt.Body.Stmts {
		c.compileStmt(s)
	}
	c.endScope(line)

	c.emitWithOperand(OpGetLocal, uint16(iterIdx), line)
	c.emitConstant(int64(1), line)
	c.emit(OpAdd, line)
	c.emitWithOperand(OpSetLocal, uint16(iterIdx), line)

	c.emitLoop(loopStart, line)
	c.patchJump(exitJump)
	c.emit(OpPop, line)
	c.popLoop(line)

	c.emit(OpPop, line)
	c.emit(OpPop, line)
	for i := 0; i < 2; i++ {
		last := c.current.locals[len(c.current.locals)-1]
		delete(c.current.localIndex, last.name)
		c.current.locals = c.current.locals[:len(c.current.locals)-1]
	}
}

func (c *Compiler) compileBreakStmt(stmt *ast.BreakStmt) {
	loop := c.currentLoop()
	if loop == nil {
		c.addError(stmt.Pos, "break outside loop")
		return
	}
	exitJump := c.emitJump(OpJump, stmt.Pos.Start.Line)
	loop.breakPatches = append(loop.breakPatches, exitJump)
}

func (c *Compiler) compileContinueStmt(stmt *ast.ContinueStmt) {
	loop := c.currentLoop()
	if loop == nil {
		c.addError(stmt.Pos, "continue outside loop")
		return
	}
	c.emitLoop(loop.startOffset, stmt.Pos.Start.Line)
}

// --- Expression compilation ---

func (c *Compiler) compileExpr(expr ast.Expr) {
	switch e := expr.(type) {
	case *ast.IntLiteral:
		c.emitConstant(e.Value, e.Pos.Start.Line)
	case *ast.FloatLiteral:
		c.emitConstant(e.Value, e.Pos.Start.Line)
	case *ast.BoolLiteral:
		if e.Value {
			c.emit(OpTrue, e.Pos.Start.Line)
		} else {
			c.emit(OpFalse, e.Pos.Start.Line)
		}
	case *ast.StringLiteral:
		c.emitConstant(e.Value, e.Pos.Start.Line)
	case *ast.NilLiteral:
		c.emit(OpNil, e.Pos.Start.Line)
	case *ast.Identifier:
		c.compileIdentifier(e)
	case *ast.UnaryExpr:
		c.compileUnary(e)
	case *ast.BinaryExpr:
		c.compileBinary(e)
	case *ast.CallExpr:
		c.compileCall(e)
	case *ast.IndexExpr:
		c.compileIndex(e)
	case *ast.MemberExpr:
		c.compileMember(e)
	case *ast.ArrayLiteral:
		c.compileArray(e)
	case *ast.MapLiteral:
		c.compileMap(e)
	case *ast.IfExpr:
		c.compileIf(e)
	case *ast.FnExpr:
		c.compileFn(e)
	case *ast.AssignExpr:
		c.compileAssign(e)
	case *ast.TemplateLiteral:
		c.compileTemplate(e)
	default:
		c.addError(expr.Span(), fmt.Sprintf("unsupported expression type: %T", expr))
	}
}

func (c *Compiler) compileIdentifier(id *ast.Identifier) {
	line := id.Pos.Start.Line
	if idx := c.resolveLocal(id.Name); idx >= 0 {
		c.emitWithOperand(OpGetLocal, uint16(idx), line)
		return
	}
	if idx := c.resolveUpvalue(c.current, id.Name); idx >= 0 {
		c.emitWithOperand(OpGetUpvalue, uint16(idx), line)
		return
	}
	idx := c.resolveGlobal(id.Name)
	c.emitWithOperand(OpGetGlobal, uint16(idx), line)
}

func (c *Compiler) compileUnary(expr *ast.UnaryExpr) {
	c.compileExpr(expr.Operand)
	line := expr.Pos.Start.Line
	switch expr.Op {
	case token.TOKEN_MINUS:
		c.emit(OpNeg, line)
	case token.TOKEN_NOT:
		c.emit(OpNot, line)
	}
}

func (c *Compiler) compileBinary(expr *ast.BinaryExpr) {
	line := expr.Pos.Start.Line

	if expr.Op == token.TOKEN_QUESTION_QUESTION {
		c.compileExpr(expr.Left)
		c.emit(OpDup, line)
		c.emit(OpNil, line)
		c.emit(OpNeq, line)
		notNilJump := c.emitJump(OpJumpIfFalse, line)
		skipJump := c.emitJump(OpJump, line)
		c.patchJump(notNilJump)
		c.emit(OpPop, line) // pop the false from comparison
		c.emit(OpPop, line) // pop the nil left value
		c.compileExpr(expr.Right)
		c.patchJump(skipJump)
		c.emit(OpPop, line) // pop the true from comparison (keep left value)
		return
	}

	if expr.Op == token.TOKEN_AND {
		c.compileExpr(expr.Left)
		falseJump := c.emitJump(OpJumpIfFalse, line)
		c.emit(OpPop, line)
		c.compileExpr(expr.Right)
		c.patchJump(falseJump)
		return
	}

	if expr.Op == token.TOKEN_OR {
		c.compileExpr(expr.Left)
		falseJump := c.emitJump(OpJumpIfFalse, line)
		trueJump := c.emitJump(OpJump, line)
		c.patchJump(falseJump)
		c.emit(OpPop, line)
		c.compileExpr(expr.Right)
		c.patchJump(trueJump)
		return
	}

	c.compileExpr(expr.Left)
	c.compileExpr(expr.Right)

	switch expr.Op {
	case token.TOKEN_PLUS:
		c.emit(OpAdd, line)
	case token.TOKEN_MINUS:
		c.emit(OpSub, line)
	case token.TOKEN_STAR:
		c.emit(OpMul, line)
	case token.TOKEN_SLASH:
		c.emit(OpDiv, line)
	case token.TOKEN_PERCENT:
		c.emit(OpMod, line)
	case token.TOKEN_POWER:
		c.emit(OpPow, line)
	case token.TOKEN_EQ:
		c.emit(OpEq, line)
	case token.TOKEN_NEQ:
		c.emit(OpNeq, line)
	case token.TOKEN_LT:
		c.emit(OpLt, line)
	case token.TOKEN_GT:
		c.emit(OpGt, line)
	case token.TOKEN_LTE:
		c.emit(OpLte, line)
	case token.TOKEN_GTE:
		c.emit(OpGte, line)
	}
}

func (c *Compiler) compileCall(expr *ast.CallExpr) {
	c.compileExpr(expr.Callee)
	for _, arg := range expr.Args {
		c.compileExpr(arg)
	}
	c.emit(OpCall, expr.Pos.Start.Line)
	c.chunk().WriteOperand(uint16(len(expr.Args)), expr.Pos.Start.Line)
}

func (c *Compiler) compileIndex(expr *ast.IndexExpr) {
	c.compileExpr(expr.Object)
	c.compileExpr(expr.Index)
	c.emit(OpIndex, expr.Pos.Start.Line)
}

func (c *Compiler) compileMember(expr *ast.MemberExpr) {
	c.compileExpr(expr.Object)
	idx := c.chunk().AddConstant(expr.Member)
	c.emitWithOperand(OpGetMember, uint16(idx), expr.Pos.Start.Line)
}

func (c *Compiler) compileArray(expr *ast.ArrayLiteral) {
	for _, elem := range expr.Elements {
		c.compileExpr(elem)
	}
	c.emitWithOperand(OpArray, uint16(len(expr.Elements)), expr.Pos.Start.Line)
}

func (c *Compiler) compileMap(expr *ast.MapLiteral) {
	for i := range expr.Keys {
		c.compileExpr(expr.Keys[i])
		c.compileExpr(expr.Values[i])
	}
	c.emitWithOperand(OpMap, uint16(len(expr.Keys)), expr.Pos.Start.Line)
}

func (c *Compiler) compileIfStmt(expr *ast.IfExpr) {
	line := expr.Pos.Start.Line
	c.compileExpr(expr.Condition)
	thenJump := c.emitJump(OpJumpIfFalse, line)
	c.emit(OpPop, line)

	c.beginScope()
	for _, s := range expr.Then.Stmts {
		c.compileStmt(s)
	}
	c.endScope(line)

	if expr.Else != nil {
		elseJump := c.emitJump(OpJump, line)
		c.patchJump(thenJump)
		c.emit(OpPop, line)

		switch e := expr.Else.(type) {
		case *ast.BlockStmt:
			c.beginScope()
			for _, s := range e.Stmts {
				c.compileStmt(s)
			}
			c.endScope(line)
		case *ast.IfExpr:
			c.compileIfStmt(e)
		}
		c.patchJump(elseJump)
	} else {
		c.patchJump(thenJump)
		c.emit(OpPop, line)
	}
}

func (c *Compiler) compileIf(expr *ast.IfExpr) {
	line := expr.Pos.Start.Line
	c.compileExpr(expr.Condition)
	thenJump := c.emitJump(OpJumpIfFalse, line)
	c.emit(OpPop, line)

	c.beginScope()
	for _, s := range expr.Then.Stmts {
		c.compileStmt(s)
	}
	c.endScope(line)

	elseJump := c.emitJump(OpJump, line)
	c.patchJump(thenJump)
	c.emit(OpPop, line)

	if expr.Else != nil {
		switch e := expr.Else.(type) {
		case *ast.BlockStmt:
			c.beginScope()
			for _, s := range e.Stmts {
				c.compileStmt(s)
			}
			c.endScope(line)
		case *ast.IfExpr:
			c.compileIf(e)
		}
	}
	c.patchJump(elseJump)
}

func (c *Compiler) compileFn(expr *ast.FnExpr) {
	fn := NewFunctionObj(expr.Name, len(expr.Params))
	newScope := &compilerScope{
		function:   fn,
		locals:     make([]local, 0),
		localIndex: make(map[string]int),
		upvalues:   make([]UpvalueRef, 0),
		scopeDepth: 0,
		parent:     c.current,
	}

	prev := c.current
	c.current = newScope
	c.beginScope()

	for _, param := range expr.Params {
		c.addLocal(param)
	}

	for _, stmt := range expr.Body.Stmts {
		c.compileStmt(stmt)
	}

	c.emit(OpNil, expr.Pos.End.Line)
	c.emit(OpReturn, expr.Pos.End.Line)

	c.current = prev

	fnIdx := c.chunk().AddConstant(fn)
	c.emitWithOperand(OpClosure, uint16(fnIdx), expr.Pos.Start.Line)

	for _, uv := range newScope.upvalues {
		if uv.IsLocal {
			c.chunk().Write(1, expr.Pos.Start.Line)
		} else {
			c.chunk().Write(0, expr.Pos.Start.Line)
		}
		c.chunk().Write(byte(uv.Index), expr.Pos.Start.Line)
	}

	if expr.Name != "" {
		if c.current.scopeDepth > 0 {
			c.addLocal(expr.Name)
		} else {
			idx := c.resolveGlobal(expr.Name)
			c.emitWithOperand(OpSetGlobal, uint16(idx), expr.Pos.Start.Line)
		}
	}
}

func (c *Compiler) compileAssign(expr *ast.AssignExpr) {
	line := expr.Pos.Start.Line

	if expr.Op != token.TOKEN_ASSIGN {
		c.compileExpr(expr.Target)
		c.compileExpr(expr.Value)
		switch expr.Op {
		case token.TOKEN_PLUS_ASSIGN:
			c.emit(OpAdd, line)
		case token.TOKEN_MINUS_ASSIGN:
			c.emit(OpSub, line)
		case token.TOKEN_STAR_ASSIGN:
			c.emit(OpMul, line)
		case token.TOKEN_SLASH_ASSIGN:
			c.emit(OpDiv, line)
		case token.TOKEN_PERCENT_ASSIGN:
			c.emit(OpMod, line)
		case token.TOKEN_POWER_ASSIGN:
			c.emit(OpPow, line)
		}
	} else {
		c.compileExpr(expr.Value)
	}

	if id, ok := expr.Target.(*ast.Identifier); ok {
		if idx := c.resolveLocal(id.Name); idx >= 0 {
			c.emitWithOperand(OpSetLocal, uint16(idx), line)
		} else if idx := c.resolveUpvalue(c.current, id.Name); idx >= 0 {
			c.emitWithOperand(OpSetUpvalue, uint16(idx), line)
		} else {
			idx := c.resolveGlobal(id.Name)
			c.emitWithOperand(OpSetGlobal, uint16(idx), line)
		}
	} else if idxExpr, ok := expr.Target.(*ast.IndexExpr); ok {
		c.compileExpr(idxExpr.Object)
		c.compileExpr(idxExpr.Index)
		c.emit(OpSetIndex, line)
	}
}

func (c *Compiler) compileTemplate(expr *ast.TemplateLiteral) {
	line := expr.Pos.Start.Line
	for i, part := range expr.Parts {
		c.compileExpr(part)
		if _, ok := part.(*ast.StringLiteral); !ok {
			strIdx := c.resolveGlobal("toString")
			c.emitWithOperand(OpGetGlobal, uint16(strIdx), line)
			c.emit(OpCall, line)
			c.chunk().WriteOperand(1, line)
			// swap: result is on top, need to concat
		}
		if i > 0 {
			c.emit(OpAdd, line)
		}
	}
}

func CompileSource(source, filename string) (*FunctionObj, *errors.ErrorList) {
	prog, parseErrors := parseSourceForCompiler(source, filename)
	allErrors := errors.NewErrorList()
	allErrors.Merge(parseErrors)
	if parseErrors.HasErrors() {
		return nil, allErrors
	}

	compiler := NewCompiler()
	fn := compiler.Compile(prog)
	allErrors.Merge(compiler.Errors())
	return fn, allErrors
}

func parseSourceForCompiler(source, filename string) (*ast.Program, *errors.ErrorList) {
	// Import from parser
	return parseSourceBridge(source, filename)
}

var parseSourceBridge = defaultParseSourceBridge

func defaultParseSourceBridge(source, filename string) (*ast.Program, *errors.ErrorList) {
	// Lazy import to avoid circular imports
	// This will be set by the init system
	return nil, errors.NewErrorList()
}