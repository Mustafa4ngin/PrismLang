package repl

import (
	"sort"
	"strings"
)

var keywords = []string{
	"let", "fn", "return", "if", "else", "while", "for", "break",
	"continue", "true", "false", "nil", "and", "or", "not", "in",
}

var builtinFunctions = []string{
	"print", "println", "len", "str", "int", "float", "type",
	"push", "pop", "keys", "values", "contains", "sort", "reverse",
	"abs", "max", "min", "range", "slice", "map", "filter", "reduce",
	"isInt", "isFloat", "isString", "isBool", "isNil", "isArray", "isMap", "isFunction",
	"toInt", "toFloat", "toString", "assert", "panic",
	"find", "indexOf", "every", "some", "flat",
	"join", "split", "replace", "trim", "upper", "lower",
	"charAt", "startsWith", "endsWith",
	"floor", "ceil", "round", "sqrt", "pow", "log",
	"hasKey", "merge", "entries",
}

type Completer struct {
	userDefined []string
}

func NewCompleter() *Completer {
	return &Completer{}
}

func (c *Completer) AddSymbol(name string) {
	for _, s := range c.userDefined {
		if s == name {
			return
		}
	}
	c.userDefined = append(c.userDefined, name)
}

func (c *Completer) Complete(prefix string) []string {
	if prefix == "" {
		return nil
	}

	var matches []string
	for _, kw := range keywords {
		if strings.HasPrefix(kw, prefix) {
			matches = append(matches, kw)
		}
	}
	for _, fn := range builtinFunctions {
		if strings.HasPrefix(fn, prefix) {
			matches = append(matches, fn)
		}
	}
	for _, ud := range c.userDefined {
		if strings.HasPrefix(ud, prefix) {
			matches = append(matches, ud)
		}
	}

	sort.Strings(matches)
	return matches
}

func (c *Completer) AllCompletions() []string {
	all := make([]string, 0, len(keywords)+len(builtinFunctions)+len(c.userDefined))
	all = append(all, keywords...)
	all = append(all, builtinFunctions...)
	all = append(all, c.userDefined...)
	sort.Strings(all)
	return all
}

func ExtractLastWord(input string) string {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return ""
	}
	last := fields[len(fields)-1]
	for i := len(last) - 1; i >= 0; i-- {
		ch := last[i]
		if ch == '(' || ch == '[' || ch == '{' || ch == ',' || ch == '.' || ch == '=' {
			return last[i+1:]
		}
	}
	return last
}