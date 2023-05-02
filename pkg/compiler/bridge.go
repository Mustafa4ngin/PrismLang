package compiler

import (
	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
	"github.com/Mustafa4ngin/PrismLang/pkg/errors"
	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
)

func init() {
	parseSourceBridge = func(source, filename string) (*ast.Program, *errors.ErrorList) {
		return parser.ParseSource(source, filename)
	}
}