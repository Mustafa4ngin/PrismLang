package errors

import (
	"strings"
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

func span(line, col int) token.Span {
	return token.Span{
		Start: token.Position{Line: line, Column: col, Offset: 0},
		End:   token.Position{Line: line, Column: col + 1, Offset: 1},
		File:  "test.prism",
	}
}

func TestSeverityString(t *testing.T) {
	tests := []struct {
		s    Severity
		want string
	}{
		{SeverityError, "error"},
		{SeverityWarning, "warning"},
		{SeverityHint, "hint"},
		{Severity(99), "unknown"},
	}
	for _, tt := range tests {
		if got := tt.s.String(); got != tt.want {
			t.Errorf("Severity(%d).String() = %q, want %q", int(tt.s), got, tt.want)
		}
	}
}

func TestPhaseString(t *testing.T) {
	tests := []struct {
		p    Phase
		want string
	}{
		{PhaseLexer, "lexer"},
		{PhaseParser, "parser"},
		{PhaseTypeChecker, "typechecker"},
		{PhaseCompiler, "compiler"},
		{PhaseRuntime, "runtime"},
		{PhaseOptimizer, "optimizer"},
		{Phase(99), "unknown"},
	}
	for _, tt := range tests {
		if got := tt.p.String(); got != tt.want {
			t.Errorf("Phase(%d).String() = %q, want %q", int(tt.p), got, tt.want)
		}
	}
}

func TestNewError(t *testing.T) {
	e := NewError(PhaseParser, span(1, 1), "unexpected token")
	if e.Severity != SeverityError {
		t.Error("severity should be error")
	}
	if e.Phase != PhaseParser {
		t.Error("phase should be parser")
	}
	if e.Message != "unexpected token" {
		t.Error("message mismatch")
	}
}

func TestNewWarning(t *testing.T) {
	w := NewWarning(PhaseTypeChecker, span(5, 3), "unused variable")
	if w.Severity != SeverityWarning {
		t.Error("severity should be warning")
	}
}

func TestErrorf(t *testing.T) {
	e := Errorf(PhaseCompiler, span(1, 1), "expected %d args, got %d", 2, 3)
	if e.Message != "expected 2 args, got 3" {
		t.Errorf("message = %q", e.Message)
	}
}

func TestPrismErrorString(t *testing.T) {
	e := NewError(PhaseLexer, span(1, 1), "bad char")
	s := e.Error()
	if !strings.Contains(s, "lexer") {
		t.Error("should contain phase")
	}
	if !strings.Contains(s, "bad char") {
		t.Error("should contain message")
	}
}

func TestPrismErrorWithHint(t *testing.T) {
	e := NewError(PhaseParser, span(1, 1), "missing paren").WithHint("add ')' here")
	s := e.Error()
	if !strings.Contains(s, "add ')' here") {
		t.Error("should contain hint")
	}
}

func TestPrismErrorWithCause(t *testing.T) {
	cause := NewError(PhaseLexer, span(1, 1), "bad token")
	e := NewError(PhaseParser, span(1, 1), "parse failed").WithCause(cause)
	if e.Unwrap() != cause {
		t.Error("unwrap should return cause")
	}
}

func TestErrorListEmpty(t *testing.T) {
	el := NewErrorList()
	if el.HasErrors() {
		t.Error("empty list should not have errors")
	}
	if el.Len() != 0 {
		t.Error("empty list len should be 0")
	}
	if el.ErrorCount() != 0 {
		t.Error("error count should be 0")
	}
	if el.WarningCount() != 0 {
		t.Error("warning count should be 0")
	}
}

func TestErrorListAddError(t *testing.T) {
	el := NewErrorList()
	el.AddError(PhaseParser, span(1, 1), "error1")
	el.AddError(PhaseParser, span(2, 1), "error2")
	if !el.HasErrors() {
		t.Error("should have errors")
	}
	if el.ErrorCount() != 2 {
		t.Errorf("error count = %d, want 2", el.ErrorCount())
	}
	if el.Len() != 2 {
		t.Errorf("len = %d, want 2", el.Len())
	}
}

func TestErrorListAddWarning(t *testing.T) {
	el := NewErrorList()
	el.AddWarning(PhaseTypeChecker, span(1, 1), "warning1")
	if el.HasErrors() {
		t.Error("warnings should not trigger HasErrors")
	}
	if el.WarningCount() != 1 {
		t.Errorf("warning count = %d", el.WarningCount())
	}
}

func TestErrorListMixed(t *testing.T) {
	el := NewErrorList()
	el.AddError(PhaseParser, span(1, 1), "err")
	el.AddWarning(PhaseTypeChecker, span(2, 1), "warn")
	el.AddError(PhaseCompiler, span(3, 1), "err2")
	if el.Len() != 3 {
		t.Errorf("len = %d", el.Len())
	}
	if el.ErrorCount() != 2 {
		t.Errorf("errors = %d", el.ErrorCount())
	}
	if el.WarningCount() != 1 {
		t.Errorf("warnings = %d", el.WarningCount())
	}
	errs := el.Errors()
	if len(errs) != 2 {
		t.Errorf("Errors() len = %d", len(errs))
	}
	warns := el.Warnings()
	if len(warns) != 1 {
		t.Errorf("Warnings() len = %d", len(warns))
	}
}

func TestErrorListClear(t *testing.T) {
	el := NewErrorList()
	el.AddError(PhaseParser, span(1, 1), "err")
	el.Clear()
	if el.HasErrors() {
		t.Error("should not have errors after clear")
	}
	if el.Len() != 0 {
		t.Error("len should be 0 after clear")
	}
}

func TestErrorListMerge(t *testing.T) {
	el1 := NewErrorList()
	el1.AddError(PhaseParser, span(1, 1), "err1")
	el2 := NewErrorList()
	el2.AddWarning(PhaseTypeChecker, span(2, 1), "warn1")
	el2.AddError(PhaseCompiler, span(3, 1), "err2")

	el1.Merge(el2)
	if el1.Len() != 3 {
		t.Errorf("merged len = %d", el1.Len())
	}
	if el1.ErrorCount() != 2 {
		t.Errorf("merged errors = %d", el1.ErrorCount())
	}
	if el1.WarningCount() != 1 {
		t.Errorf("merged warnings = %d", el1.WarningCount())
	}
}

func TestErrorListFormat(t *testing.T) {
	el := NewErrorList()
	if el.Format() != "no errors" {
		t.Error("empty format should be 'no errors'")
	}
	el.AddError(PhaseParser, span(1, 1), "bad")
	f := el.Format()
	if !strings.Contains(f, "bad") {
		t.Error("format should contain message")
	}
}

func TestErrorListAll(t *testing.T) {
	el := NewErrorList()
	el.AddError(PhaseParser, span(1, 1), "e1")
	el.AddWarning(PhaseParser, span(2, 1), "w1")
	all := el.All()
	if len(all) != 2 {
		t.Errorf("all = %d", len(all))
	}
}

func TestFormatSourceError(t *testing.T) {
	source := "let x = 42\nlet y = bad\nlet z = 0"
	err := NewError(PhaseParser, token.Span{
		Start: token.Position{Line: 2, Column: 9, Offset: 20},
		End:   token.Position{Line: 2, Column: 12, Offset: 23},
		File:  "test.prism",
	}, "unexpected identifier")
	result := FormatSourceError(source, err)
	if !strings.Contains(result, "unexpected identifier") {
		t.Error("should contain message")
	}
	if !strings.Contains(result, "let y = bad") {
		t.Error("should contain source line")
	}
}

func TestFormatSourceErrorWithHint(t *testing.T) {
	source := "let x = "
	err := NewError(PhaseParser, token.Span{
		Start: token.Position{Line: 1, Column: 9, Offset: 8},
		End:   token.Position{Line: 1, Column: 9, Offset: 8},
		File:  "test.prism",
	}, "expected expression").WithHint("add a value after '='")
	result := FormatSourceError(source, err)
	if !strings.Contains(result, "add a value") {
		t.Error("should contain hint")
	}
}

func TestFormatSourceErrorOutOfRange(t *testing.T) {
	err := NewError(PhaseParser, token.Span{
		Start: token.Position{Line: 999, Column: 1},
		End:   token.Position{Line: 999, Column: 2},
	}, "msg")
	result := FormatSourceError("single line", err)
	if !strings.Contains(result, "msg") {
		t.Error("should still show error message")
	}
}

func TestFormatSourceErrorLines(t *testing.T) {
	lines := []string{"let x = 42", "let y = bad", "let z = 0"}
	err := NewError(PhaseParser, token.Span{
		Start: token.Position{Line: 2, Column: 9},
		End:   token.Position{Line: 2, Column: 12},
	}, "unexpected")
	result := FormatSourceErrorLines(lines, err)
	if !strings.Contains(result, "unexpected") {
		t.Error("should contain error")
	}
}