package ast

import (
	"fmt"
	"strings"

	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

type Node interface {
	Span() token.Span
	String() string
	nodeMarker()
}

type Expr interface {
	Node
	exprMarker()
}

type Stmt interface {
	Node
	stmtMarker()
}

// --- Expressions ---

type IntLiteral struct {
	Value int64
	Pos   token.Span
}

func (n *IntLiteral) Span() token.Span { return n.Pos }
func (n *IntLiteral) String() string   { return fmt.Sprintf("%d", n.Value) }
func (n *IntLiteral) nodeMarker()      {}
func (n *IntLiteral) exprMarker()      {}

type FloatLiteral struct {
	Value float64
	Pos   token.Span
}

func (n *FloatLiteral) Span() token.Span { return n.Pos }
func (n *FloatLiteral) String() string   { return fmt.Sprintf("%g", n.Value) }
func (n *FloatLiteral) nodeMarker()      {}
func (n *FloatLiteral) exprMarker()      {}

type BoolLiteral struct {
	Value bool
	Pos   token.Span
}

func (n *BoolLiteral) Span() token.Span { return n.Pos }
func (n *BoolLiteral) String() string   { return fmt.Sprintf("%t", n.Value) }
func (n *BoolLiteral) nodeMarker()      {}
func (n *BoolLiteral) exprMarker()      {}

type StringLiteral struct {
	Value string
	Pos   token.Span
}

func (n *StringLiteral) Span() token.Span { return n.Pos }
func (n *StringLiteral) String() string   { return fmt.Sprintf("%q", n.Value) }
func (n *StringLiteral) nodeMarker()      {}
func (n *StringLiteral) exprMarker()      {}

type TemplateLiteral struct {
	Parts []Expr // alternating StringLiteral and expression
	Pos   token.Span
}

func (n *TemplateLiteral) Span() token.Span { return n.Pos }
func (n *TemplateLiteral) String() string {
	var sb strings.Builder
	sb.WriteByte('`')
	for _, p := range n.Parts {
		if s, ok := p.(*StringLiteral); ok {
			sb.WriteString(s.Value)
		} else {
			sb.WriteString("${")
			sb.WriteString(p.String())
			sb.WriteByte('}')
		}
	}
	sb.WriteByte('`')
	return sb.String()
}
func (n *TemplateLiteral) nodeMarker() {}
func (n *TemplateLiteral) exprMarker() {}

type NilLiteral struct {
	Pos token.Span
}

func (n *NilLiteral) Span() token.Span { return n.Pos }
func (n *NilLiteral) String() string   { return "nil" }
func (n *NilLiteral) nodeMarker()      {}
func (n *NilLiteral) exprMarker()      {}

type Identifier struct {
	Name string
	Pos  token.Span
}

func (n *Identifier) Span() token.Span { return n.Pos }
func (n *Identifier) String() string   { return n.Name }
func (n *Identifier) nodeMarker()      {}
func (n *Identifier) exprMarker()      {}

type UnaryExpr struct {
	Op      token.TokenType
	Operand Expr
	Pos     token.Span
}

func (n *UnaryExpr) Span() token.Span { return n.Pos }
func (n *UnaryExpr) String() string   { return fmt.Sprintf("(%s %s)", n.Op, n.Operand) }
func (n *UnaryExpr) nodeMarker()      {}
func (n *UnaryExpr) exprMarker()      {}

type BinaryExpr struct {
	Op    token.TokenType
	Left  Expr
	Right Expr
	Pos   token.Span
}

func (n *BinaryExpr) Span() token.Span { return n.Pos }
func (n *BinaryExpr) String() string {
	return fmt.Sprintf("(%s %s %s)", n.Left, n.Op, n.Right)
}
func (n *BinaryExpr) nodeMarker() {}
func (n *BinaryExpr) exprMarker() {}

type CallExpr struct {
	Callee Expr
	Args   []Expr
	Pos    token.Span
}

func (n *CallExpr) Span() token.Span { return n.Pos }
func (n *CallExpr) String() string {
	args := make([]string, len(n.Args))
	for i, a := range n.Args {
		args[i] = a.String()
	}
	return fmt.Sprintf("%s(%s)", n.Callee, strings.Join(args, ", "))
}
func (n *CallExpr) nodeMarker() {}
func (n *CallExpr) exprMarker() {}

type IndexExpr struct {
	Object Expr
	Index  Expr
	Pos    token.Span
}

func (n *IndexExpr) Span() token.Span { return n.Pos }
func (n *IndexExpr) String() string   { return fmt.Sprintf("%s[%s]", n.Object, n.Index) }
func (n *IndexExpr) nodeMarker()      {}
func (n *IndexExpr) exprMarker()      {}

type MemberExpr struct {
	Object Expr
	Member string
	Pos    token.Span
}

func (n *MemberExpr) Span() token.Span { return n.Pos }
func (n *MemberExpr) String() string   { return fmt.Sprintf("%s.%s", n.Object, n.Member) }
func (n *MemberExpr) nodeMarker()      {}
func (n *MemberExpr) exprMarker()      {}

type ArrayLiteral struct {
	Elements []Expr
	Pos      token.Span
}

func (n *ArrayLiteral) Span() token.Span { return n.Pos }
func (n *ArrayLiteral) String() string {
	elems := make([]string, len(n.Elements))
	for i, e := range n.Elements {
		elems[i] = e.String()
	}
	return fmt.Sprintf("[%s]", strings.Join(elems, ", "))
}
func (n *ArrayLiteral) nodeMarker() {}
func (n *ArrayLiteral) exprMarker() {}

type MapLiteral struct {
	Keys   []Expr
	Values []Expr
	Pos    token.Span
}

func (n *MapLiteral) Span() token.Span { return n.Pos }
func (n *MapLiteral) String() string {
	pairs := make([]string, len(n.Keys))
	for i := range n.Keys {
		pairs[i] = fmt.Sprintf("%s: %s", n.Keys[i], n.Values[i])
	}
	return fmt.Sprintf("{%s}", strings.Join(pairs, ", "))
}
func (n *MapLiteral) nodeMarker() {}
func (n *MapLiteral) exprMarker() {}

type IfExpr struct {
	Condition Expr
	Then      *BlockStmt
	Else      Node // *BlockStmt or *IfExpr
	Pos       token.Span
}

func (n *IfExpr) Span() token.Span { return n.Pos }
func (n *IfExpr) String() string {
	s := fmt.Sprintf("if %s %s", n.Condition, n.Then)
	if n.Else != nil {
		s += fmt.Sprintf(" else %s", n.Else)
	}
	return s
}
func (n *IfExpr) nodeMarker() {}
func (n *IfExpr) exprMarker() {}

type FnExpr struct {
	Name   string
	Params []string
	Body   *BlockStmt
	Pos    token.Span
}

func (n *FnExpr) Span() token.Span { return n.Pos }
func (n *FnExpr) String() string {
	return fmt.Sprintf("fn %s(%s) %s", n.Name, strings.Join(n.Params, ", "), n.Body)
}
func (n *FnExpr) nodeMarker() {}
func (n *FnExpr) exprMarker() {}

type AssignExpr struct {
	Target Expr
	Op     token.TokenType
	Value  Expr
	Pos    token.Span
}

func (n *AssignExpr) Span() token.Span { return n.Pos }
func (n *AssignExpr) String() string {
	return fmt.Sprintf("%s %s %s", n.Target, n.Op, n.Value)
}
func (n *AssignExpr) nodeMarker() {}
func (n *AssignExpr) exprMarker() {}

// --- Statements ---

type LetStmt struct {
	Name  string
	Value Expr
	Pos   token.Span
}

func (n *LetStmt) Span() token.Span { return n.Pos }
func (n *LetStmt) String() string   { return fmt.Sprintf("let %s = %s", n.Name, n.Value) }
func (n *LetStmt) nodeMarker()      {}
func (n *LetStmt) stmtMarker()      {}

type ReturnStmt struct {
	Value Expr
	Pos   token.Span
}

func (n *ReturnStmt) Span() token.Span { return n.Pos }
func (n *ReturnStmt) String() string {
	if n.Value != nil {
		return fmt.Sprintf("return %s", n.Value)
	}
	return "return"
}
func (n *ReturnStmt) nodeMarker() {}
func (n *ReturnStmt) stmtMarker() {}

type WhileStmt struct {
	Condition Expr
	Body      *BlockStmt
	Pos       token.Span
}

func (n *WhileStmt) Span() token.Span { return n.Pos }
func (n *WhileStmt) String() string {
	return fmt.Sprintf("while %s %s", n.Condition, n.Body)
}
func (n *WhileStmt) nodeMarker() {}
func (n *WhileStmt) stmtMarker() {}

type ForStmt struct {
	Variable string
	Iterable Expr
	Body     *BlockStmt
	Pos      token.Span
}

func (n *ForStmt) Span() token.Span { return n.Pos }
func (n *ForStmt) String() string {
	return fmt.Sprintf("for %s in %s %s", n.Variable, n.Iterable, n.Body)
}
func (n *ForStmt) nodeMarker() {}
func (n *ForStmt) stmtMarker() {}

type BreakStmt struct {
	Pos token.Span
}

func (n *BreakStmt) Span() token.Span { return n.Pos }
func (n *BreakStmt) String() string   { return "break" }
func (n *BreakStmt) nodeMarker()      {}
func (n *BreakStmt) stmtMarker()      {}

type ContinueStmt struct {
	Pos token.Span
}

func (n *ContinueStmt) Span() token.Span { return n.Pos }
func (n *ContinueStmt) String() string   { return "continue" }
func (n *ContinueStmt) nodeMarker()      {}
func (n *ContinueStmt) stmtMarker()      {}

type ExprStmt struct {
	Expression Expr
	Pos        token.Span
}

func (n *ExprStmt) Span() token.Span { return n.Pos }
func (n *ExprStmt) String() string   { return n.Expression.String() }
func (n *ExprStmt) nodeMarker()      {}
func (n *ExprStmt) stmtMarker()      {}

type BlockStmt struct {
	Stmts []Stmt
	Pos   token.Span
}

func (n *BlockStmt) Span() token.Span { return n.Pos }
func (n *BlockStmt) String() string {
	stmts := make([]string, len(n.Stmts))
	for i, s := range n.Stmts {
		stmts[i] = s.String()
	}
	return fmt.Sprintf("{ %s }", strings.Join(stmts, "; "))
}
func (n *BlockStmt) nodeMarker() {}
func (n *BlockStmt) stmtMarker() {}

type Program struct {
	Stmts []Stmt
	Pos   token.Span
}

func (n *Program) Span() token.Span { return n.Pos }
func (n *Program) String() string {
	stmts := make([]string, len(n.Stmts))
	for i, s := range n.Stmts {
		stmts[i] = s.String()
	}
	return strings.Join(stmts, "\n")
}
func (n *Program) nodeMarker() {}

// Walk traverses the AST calling the visitor function for each node.
func Walk(node Node, visit func(Node) bool) {
	if !visit(node) {
		return
	}
	switch n := node.(type) {
	case *Program:
		for _, s := range n.Stmts {
			Walk(s, visit)
		}
	case *BlockStmt:
		for _, s := range n.Stmts {
			Walk(s, visit)
		}
	case *LetStmt:
		if n.Value != nil {
			Walk(n.Value, visit)
		}
	case *ReturnStmt:
		if n.Value != nil {
			Walk(n.Value, visit)
		}
	case *ExprStmt:
		Walk(n.Expression, visit)
	case *WhileStmt:
		Walk(n.Condition, visit)
		Walk(n.Body, visit)
	case *ForStmt:
		Walk(n.Iterable, visit)
		Walk(n.Body, visit)
	case *BinaryExpr:
		Walk(n.Left, visit)
		Walk(n.Right, visit)
	case *UnaryExpr:
		Walk(n.Operand, visit)
	case *CallExpr:
		Walk(n.Callee, visit)
		for _, a := range n.Args {
			Walk(a, visit)
		}
	case *IndexExpr:
		Walk(n.Object, visit)
		Walk(n.Index, visit)
	case *MemberExpr:
		Walk(n.Object, visit)
	case *ArrayLiteral:
		for _, e := range n.Elements {
			Walk(e, visit)
		}
	case *MapLiteral:
		for i := range n.Keys {
			Walk(n.Keys[i], visit)
			Walk(n.Values[i], visit)
		}
	case *IfExpr:
		Walk(n.Condition, visit)
		Walk(n.Then, visit)
		if n.Else != nil {
			Walk(n.Else, visit)
		}
	case *FnExpr:
		Walk(n.Body, visit)
	case *AssignExpr:
		Walk(n.Target, visit)
		Walk(n.Value, visit)
	case *TemplateLiteral:
		for _, p := range n.Parts {
			Walk(p, visit)
		}
	}
}

func CountNodes(node Node) int {
	count := 0
	Walk(node, func(n Node) bool {
		count++
		return true
	})
	return count
}