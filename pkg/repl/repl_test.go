package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestEvalSource(t *testing.T) {
	output, err := EvalSource(`print("hello world")`)
	if err != nil { t.Fatalf("error: %s", err) }
	if len(output) != 1 || output[0] != "hello world" {
		t.Errorf("expected 'hello world', got %v", output)
	}
}

func TestEvalArithmetic(t *testing.T) {
	output, err := EvalSource("print(2 + 3 * 4)")
	if err != nil { t.Fatal(err) }
	if output[0] != "14" { t.Errorf("expected '14', got %q", output[0]) }
}

func TestEvalFunction(t *testing.T) {
	output, err := EvalSource(`
fn square(x) { return x * x }
print(square(7))
`)
	if err != nil { t.Fatal(err) }
	if output[0] != "49" { t.Errorf("expected '49', got %q", output[0]) }
}

func TestEvalParseError(t *testing.T) {
	_, err := EvalSource("let = invalid")
	if err == nil { t.Error("expected error") }
}

func TestNeedsContinuation(t *testing.T) {
	if !needsContinuation("fn foo() {") { t.Error("should need continuation") }
	if !needsContinuation("[1, 2,") { t.Error("open bracket") }
	if needsContinuation("let x = 1") { t.Error("should not need continuation") }
	if needsContinuation("{}") { t.Error("balanced braces") }
}

func TestREPLHelp(t *testing.T) {
	input := strings.NewReader(":help\n:quit\n")
	var output bytes.Buffer
	r := New(input, &output)
	r.Run()
	if !strings.Contains(output.String(), "PrismLang REPL Commands") {
		t.Error("help output missing")
	}
}

func TestREPLVersion(t *testing.T) {
	input := strings.NewReader(":version\n:quit\n")
	var output bytes.Buffer
	r := New(input, &output)
	r.Run()
	if !strings.Contains(output.String(), Version) {
		t.Error("version missing")
	}
}

func TestREPLEval(t *testing.T) {
	input := strings.NewReader("print(42)\n:quit\n")
	var output bytes.Buffer
	r := New(input, &output)
	r.Run()
	if !strings.Contains(output.String(), "42") {
		t.Error("expected 42 in output")
	}
}

func TestREPLHistory(t *testing.T) {
	input := strings.NewReader("print(1)\n:history\n:quit\n")
	var output bytes.Buffer
	r := New(input, &output)
	r.Run()
	if !strings.Contains(output.String(), "[1]") {
		t.Error("history missing")
	}
}

func TestREPLClear(t *testing.T) {
	input := strings.NewReader("print(1)\n:clear\n:history\n:quit\n")
	var output bytes.Buffer
	r := New(input, &output)
	r.Run()
	if !strings.Contains(output.String(), "No history") {
		t.Error("clear failed")
	}
}

func TestREPLUnknownCommand(t *testing.T) {
	input := strings.NewReader(":foo\n:quit\n")
	var output bytes.Buffer
	r := New(input, &output)
	r.Run()
	if !strings.Contains(output.String(), "Unknown command") {
		t.Error("unknown command message missing")
	}
}