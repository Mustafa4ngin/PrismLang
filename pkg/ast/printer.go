package ast

import (
	"fmt"
	"strings"

	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

// Printer produces indented, human-readable PrismLang source from an AST.
type Printer struct {
	indent int
	sb     strings.Builder
}

// NewPrinter returns a ready-to-use Printer.
func NewPrinter() *Printer { return &Printer{} }

// Print serialises the given AST node back to PrismLang source code.
func (p *Printer) Print(node Node) string {
	p.sb.Reset()
	p.indent = 0
	p.printNode(node)
	return p.sb.String()
}

// ---- internal helpers ----

func (p *Printer) write(s string)       { p.sb.WriteString(s) }
func (p *Printer) writef(f string, a ...interface{}) { fmt.Fprintf(&p.sb, f, a...) }
func (p *Printer) newline()              { p.sb.WriteByte('\n') }

func (p *Printer) writeIndent() {
	for i := 0; i < p.indent; i++ {
		p.sb.WriteString("  ")
	}
}

// operatorSymbol returns the source-level symbol for a token type.
func operatorSymbol(op token.TokenType) string {
	switch op {
	case token.TOKEN_PLUS:
		return "+"
	case token.TOKEN_MINUS:
		return "-"
	case token.TOKEN_STAR:
		return "*"
	case token.TOKEN_SLASH:
		return "/"
	case token.TOKEN_PERCENT:
		return "%"
	case token.TOKEN_POWER:
		return "**"
	case token.TOKEN_EQ:
		return "=="
	case token.TOKEN_NEQ:
		return "!="
	case token.TOKEN_LT:
		return "<"
	case token.TOKEN_GT:
		return ">"
	case token.TOKEN_LTE:
		return "<="
	case token.TOKEN_GTE:
		return ">="
	case token.TOKEN_AND:
		return "and"
	case token.TOKEN_OR:
		return "or"
	case token.TOKEN_NOT:
		return "not"
	case token.TOKEN_ASSIGN:
		return "="
	case token.TOKEN_PLUS_ASSIGN:
		return "+="
	case token.TOKEN_MINUS_ASSIGN:
		return "-="
	case token.TOKEN_STAR_ASSIGN:
		return "*="
	case token.TOKEN_SLASH_ASSIGN:
		return "/="
	case token.TOKEN_PERCENT_ASSIGN:
		return "%="
	case token.TOKEN_POWER_ASSIGN:
		return "**="
	default:
		return op.String()
	}
}

// ---- main dispatch ----

func (p *Printer) printNode(node Node) {
	switch n := node.(type) {
	case *Program:
		p.printProgram(n)
	case *BlockStmt:
		p.printBlock(n)
	case *LetStmt:
		p.printLet(n)
	case *ReturnStmt:
		p.printReturn(n)
	case *WhileStmt:
		p.printWhile(n)
	case *ForStmt:
		p.printFor(n)
	case *BreakStmt:
		p.write("break")
	case *ContinueStmt:
		p.write("continue")
	case *ExprStmt:
		p.printExpr(n.Expression)
	case *IfExpr:
		p.printIf(n)
	case *FnExpr:
		p.printFn(n)
	case *BinaryExpr:
		p.printBinary(n)
	case *UnaryExpr:
		p.printUnary(n)
	case *CallExpr:
		p.printCall(n)
	case *IndexExpr:
		p.printIndex(n)
	case *MemberExpr:
		p.printMember(n)
	case *ArrayLiteral:
		p.printArray(n)
	case *MapLiteral:
		p.printMap(n)
	case *IntLiteral:
		p.writef("%d", n.Value)
	case *FloatLiteral:
		p.writef("%g", n.Value)
	case *BoolLiteral:
		p.writef("%t", n.Value)
	case *StringLiteral:
		p.writef("%q", n.Value)
	case *NilLiteral:
		p.write("nil")
	case *Identifier:
		p.write(n.Name)
	case *AssignExpr:
		p.printAssign(n)
	case *TemplateLiteral:
		p.printTemplate(n)
	}
}

// ---- expressions ----

func (p *Printer) printExpr(expr Expr) {
	p.printNode(expr)
}

func (p *Printer) printBinary(n *BinaryExpr) {
	needsParens := false
	if _, ok := n.Left.(*BinaryExpr); ok {
		needsParens = true
	}
	if needsParens {
		p.write("(")
	}
	p.printExpr(n.Left)
	if needsParens {
		p.write(")")
	}
	p.writef(" %s ", operatorSymbol(n.Op))
	needsParens = false
	if _, ok := n.Right.(*BinaryExpr); ok {
		needsParens = true
	}
	if needsParens {
		p.write("(")
	}
	p.printExpr(n.Right)
	if needsParens {
		p.write(")")
	}
}

func (p *Printer) printUnary(n *UnaryExpr) {
	sym := operatorSymbol(n.Op)
	if n.Op == token.TOKEN_NOT {
		p.writef("%s ", sym)
	} else {
		p.write(sym)
	}
	p.printExpr(n.Operand)
}

func (p *Printer) printCall(n *CallExpr) {
	p.printExpr(n.Callee)
	p.write("(")
	for i, arg := range n.Args {
		if i > 0 {
			p.write(", ")
		}
		p.printExpr(arg)
	}
	p.write(")")
}

func (p *Printer) printIndex(n *IndexExpr) {
	p.printExpr(n.Object)
	p.write("[")
	p.printExpr(n.Index)
	p.write("]")
}

func (p *Printer) printMember(n *MemberExpr) {
	p.printExpr(n.Object)
	p.writef(".%s", n.Member)
}

func (p *Printer) printArray(n *ArrayLiteral) {
	p.write("[")
	for i, elem := range n.Elements {
		if i > 0 {
			p.write(", ")
		}
		p.printExpr(elem)
	}
	p.write("]")
}

func (p *Printer) printMap(n *MapLiteral) {
	if len(n.Keys) == 0 {
		p.write("{}")
		return
	}
	p.write("{")
	for i := range n.Keys {
		if i > 0 {
			p.write(", ")
		}
		p.printExpr(n.Keys[i])
		p.write(": ")
		p.printExpr(n.Values[i])
	}
	p.write("}")
}

func (p *Printer) printAssign(n *AssignExpr) {
	p.printExpr(n.Target)
	p.writef(" %s ", operatorSymbol(n.Op))
	p.printExpr(n.Value)
}

func (p *Printer) printTemplate(n *TemplateLiteral) {
	p.write("`")
	for _, part := range n.Parts {
		if s, ok := part.(*StringLiteral); ok {
			p.write(s.Value)
		} else {
			p.write("${")
			p.printExpr(part)
			p.write("}")
		}
	}
	p.write("`")
}

func (p *Printer) printFn(n *FnExpr) {
	p.write("fn")
	if n.Name != "" {
		p.writef(" %s", n.Name)
	}
	p.write("(")
	p.write(strings.Join(n.Params, ", "))
	p.write(") ")
	p.printBlock(n.Body)
}

func (p *Printer) printIf(n *IfExpr) {
	p.write("if ")
	p.printExpr(n.Condition)
	p.write(" ")
	p.printBlock(n.Then)
	if n.Else != nil {
		p.write(" else ")
		switch e := n.Else.(type) {
		case *IfExpr:
			p.printIf(e)
		case *BlockStmt:
			p.printBlock(e)
		}
	}
}

// ---- statements ----

func (p *Printer) printProgram(n *Program) {
	for i, stmt := range n.Stmts {
		if i > 0 {
			p.newline()
		}
		p.writeIndent()
		p.printStmt(stmt)
	}
}

func (p *Printer) printStmt(stmt Stmt) {
	switch s := stmt.(type) {
	case *ExprStmt:
		// If the expression is an IfExpr or FnExpr, delegate to the
		// specialised printer (they handle their own indentation of
		// child blocks).
		p.printNode(s.Expression)
	default:
		p.printNode(stmt)
	}
}

func (p *Printer) printBlock(n *BlockStmt) {
	p.write("{")
	if len(n.Stmts) == 0 {
		p.write("}")
		return
	}
	p.newline()
	p.indent++
	for i, stmt := range n.Stmts {
		if i > 0 {
			p.newline()
		}
		p.writeIndent()
		p.printStmt(stmt)
	}
	p.newline()
	p.indent--
	p.writeIndent()
	p.write("}")
}

func (p *Printer) printLet(n *LetStmt) {
	p.writef("let %s = ", n.Name)
	p.printExpr(n.Value)
}

func (p *Printer) printReturn(n *ReturnStmt) {
	p.write("return")
	if n.Value != nil {
		p.write(" ")
		p.printExpr(n.Value)
	}
}

func (p *Printer) printWhile(n *WhileStmt) {
	p.write("while ")
	p.printExpr(n.Condition)
	p.write(" ")
	p.printBlock(n.Body)
}

func (p *Printer) printFor(n *ForStmt) {
	p.writef("for %s in ", n.Variable)
	p.printExpr(n.Iterable)
	p.write(" ")
	p.printBlock(n.Body)
}