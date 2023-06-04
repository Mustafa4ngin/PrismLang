package formatter

import (
	"github.com/Mustafa4ngin/PrismLang/pkg/ast"
	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
)

type Config struct {
	IndentSize    int
	MaxLineLength int
	TrailingComma bool
}

func DefaultConfig() Config {
	return Config{
		IndentSize:    2,
		MaxLineLength: 100,
		TrailingComma: false,
	}
}

func Format(source string) (string, error) {
	return FormatWithConfig(source, DefaultConfig())
}

func FormatWithConfig(source string, cfg Config) (string, error) {
	prog, errs := parser.ParseSource(source, "<fmt>")
	if errs.HasErrors() {
		return "", errs.Errors()[0]
	}

	p := ast.NewPrinter()
	return p.Print(prog), nil
}

func FormatFile(source, filename string) (string, error) {
	prog, errs := parser.ParseSource(source, filename)
	if errs.HasErrors() {
		return "", errs.Errors()[0]
	}
	p := ast.NewPrinter()
	return p.Print(prog), nil
}

func Check(source string) (bool, error) {
	formatted, err := Format(source)
	if err != nil {
		return false, err
	}
	return formatted == source, nil
}