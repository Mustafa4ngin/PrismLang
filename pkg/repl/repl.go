package repl

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/Mustafa4ngin/PrismLang/pkg/compiler"
	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
	"github.com/Mustafa4ngin/PrismLang/pkg/vm"
)

const Prompt = "prism> "
const ContinuePrompt = "  ...> "
const Version = "0.1.0"

type REPL struct {
	input  io.Reader
	output io.Writer
	lines  []string
	vm     *vm.VM
}

func New(input io.Reader, output io.Writer) *REPL {
	return &REPL{
		input:  input,
		output: output,
		vm:     vm.New(),
	}
}

func (r *REPL) Run() {
	r.printf("PrismLang v%s REPL\n", Version)
	r.printf("Type :help for help, :quit to exit\n\n")

	scanner := bufio.NewScanner(r.input)
	var multiLine strings.Builder

	for {
		if multiLine.Len() == 0 {
			r.printf(Prompt)
		} else {
			r.printf(ContinuePrompt)
		}

		if !scanner.Scan() {
			break
		}

		line := scanner.Text()

		if multiLine.Len() == 0 {
			if handled := r.handleCommand(line); handled {
				continue
			}
		}

		if needsContinuation(line) {
			multiLine.WriteString(line)
			multiLine.WriteByte('\n')
			continue
		}

		var source string
		if multiLine.Len() > 0 {
			multiLine.WriteString(line)
			source = multiLine.String()
			multiLine.Reset()
		} else {
			source = line
		}

		r.lines = append(r.lines, source)
		r.eval(source)
	}

	r.printf("\nGoodbye!\n")
}

func (r *REPL) eval(source string) {
	prog, errs := parser.ParseSource(source, "<repl>")
	if errs.HasErrors() {
		r.printf("Error: %s\n", errs.Format())
		return
	}

	c := compiler.NewCompiler()
	fn := c.Compile(prog)
	if c.Errors().HasErrors() {
		r.printf("Compile error: %s\n", c.Errors().Format())
		return
	}

	_, err := r.vm.Run(fn)
	if err != nil {
		r.printf("Runtime error: %s\n", err)
		return
	}

	for _, line := range r.vm.Output() {
		r.printf("%s\n", line)
	}
}

func (r *REPL) handleCommand(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, ":") {
		return false
	}

	parts := strings.Fields(trimmed)
	cmd := parts[0]

	switch cmd {
	case ":quit", ":q", ":exit":
		r.printf("Goodbye!\n")
		return true
	case ":help", ":h":
		r.printHelp()
	case ":clear", ":c":
		r.lines = r.lines[:0]
		r.printf("History cleared.\n")
	case ":history":
		r.printHistory()
	case ":version":
		r.printf("PrismLang v%s\n", Version)
	default:
		r.printf("Unknown command: %s (type :help for help)\n", cmd)
	}
	return true
}

func (r *REPL) printHelp() {
	r.printf(`
PrismLang REPL Commands:
  :help, :h      Show this help
  :quit, :q      Exit the REPL
  :clear, :c     Clear history
  :history       Show input history
  :version       Show version

Language Basics:
  let x = 42              Variable binding
  fn add(a, b) { a + b }  Function definition
  if x > 0 { "pos" }      Conditional
  while i < 10 { ... }    While loop
  for x in [1,2,3] { }    For-in loop
  [1, 2, 3]               Array literal
  {"key": "value"}        Map literal

`)
}

func (r *REPL) printHistory() {
	if len(r.lines) == 0 {
		r.printf("No history.\n")
		return
	}
	for i, line := range r.lines {
		r.printf("[%d] %s\n", i+1, line)
	}
}

func (r *REPL) printf(format string, args ...interface{}) {
	fmt.Fprintf(r.output, format, args...)
}

func needsContinuation(line string) bool {
	trimmed := strings.TrimSpace(line)
	if strings.HasSuffix(trimmed, "{") {
		return true
	}
	opens := strings.Count(trimmed, "{") + strings.Count(trimmed, "(") + strings.Count(trimmed, "[")
	closes := strings.Count(trimmed, "}") + strings.Count(trimmed, ")") + strings.Count(trimmed, "]")
	return opens > closes
}

func EvalSource(source string) ([]string, error) {
	prog, errs := parser.ParseSource(source, "<eval>")
	if errs.HasErrors() {
		return nil, fmt.Errorf("parse: %s", errs.Format())
	}

	c := compiler.NewCompiler()
	fn := c.Compile(prog)
	if c.Errors().HasErrors() {
		return nil, fmt.Errorf("compile: %s", c.Errors().Format())
	}

	v := vm.New()
	_, err := v.Run(fn)
	if err != nil {
		return nil, fmt.Errorf("runtime: %s", err)
	}

	return v.Output(), nil
}