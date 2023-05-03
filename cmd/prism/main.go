package main

import (
	"fmt"
	"os"

	"github.com/Mustafa4ngin/PrismLang/pkg/compiler"
	"github.com/Mustafa4ngin/PrismLang/pkg/optimizer"
	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
	"github.com/Mustafa4ngin/PrismLang/pkg/repl"
	"github.com/Mustafa4ngin/PrismLang/pkg/vm"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "repl":
		r := repl.New(os.Stdin, os.Stdout)
		r.Run()
	case "run":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: prism run <file>")
			os.Exit(1)
		}
		runFile(os.Args[2])
	case "check":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: prism check <file>")
			os.Exit(1)
		}
		checkFile(os.Args[2])
	case "dis":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: prism dis <file>")
			os.Exit(1)
		}
		disassembleFile(os.Args[2])
	case "version":
		fmt.Printf("PrismLang v%s\n", repl.Version)
	case "help":
		printUsage()
	default:
		if _, err := os.Stat(os.Args[1]); err == nil {
			runFile(os.Args[1])
		} else {
			fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
			printUsage()
			os.Exit(1)
		}
	}
}

func runFile(path string) {
	source, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %s\n", err)
		os.Exit(1)
	}

	prog, errs := parser.ParseSource(string(source), path)
	if errs.HasErrors() {
		fmt.Fprintln(os.Stderr, errs.Format())
		os.Exit(1)
	}

	opt := optimizer.New()
	prog = opt.Optimize(prog)

	c := compiler.NewCompiler()
	fn := c.Compile(prog)
	if c.Errors().HasErrors() {
		fmt.Fprintln(os.Stderr, c.Errors().Format())
		os.Exit(1)
	}

	v := vm.New()
	_, runErr := v.Run(fn)
	if runErr != nil {
		fmt.Fprintf(os.Stderr, "runtime error: %s\n", runErr)
		os.Exit(1)
	}

	for _, line := range v.Output() {
		fmt.Println(line)
	}

	stats := opt.Stats()
	if stats.TotalOptimizations > 0 {
		fmt.Fprintf(os.Stderr, "[optimizer: %d optimizations applied]\n", stats.TotalOptimizations)
	}
}

func checkFile(path string) {
	source, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %s\n", err)
		os.Exit(1)
	}

	_, errs := parser.ParseSource(string(source), path)
	if errs.HasErrors() {
		fmt.Println(errs.Format())
		os.Exit(1)
	}

	fmt.Printf("%s: OK\n", path)
}

func disassembleFile(path string) {
	source, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %s\n", err)
		os.Exit(1)
	}

	prog, errs := parser.ParseSource(string(source), path)
	if errs.HasErrors() {
		fmt.Fprintln(os.Stderr, errs.Format())
		os.Exit(1)
	}

	c := compiler.NewCompiler()
	fn := c.Compile(prog)
	fmt.Printf("=== %s ===\n", fn.Name)
	fmt.Print(fn.Chunk.Disassemble())
}

func printUsage() {
	fmt.Println(`PrismLang - A bytecode-compiled expression language

Usage:
  prism <command> [arguments]

Commands:
  run <file>     Run a .prism source file
  repl           Start interactive REPL
  check <file>   Check syntax without running
  dis <file>     Show bytecode disassembly
  version        Show version
  help           Show this help`)
}