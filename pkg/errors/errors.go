package errors

import (
	"fmt"
	"strings"

	"github.com/Mustafa4ngin/PrismLang/pkg/token"
)

type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
	SeverityHint
)

func (s Severity) String() string {
	switch s {
	case SeverityError:
		return "error"
	case SeverityWarning:
		return "warning"
	case SeverityHint:
		return "hint"
	default:
		return "unknown"
	}
}

type Phase int

const (
	PhaseLexer Phase = iota
	PhaseParser
	PhaseTypeChecker
	PhaseCompiler
	PhaseRuntime
	PhaseOptimizer
)

func (p Phase) String() string {
	switch p {
	case PhaseLexer:
		return "lexer"
	case PhaseParser:
		return "parser"
	case PhaseTypeChecker:
		return "typechecker"
	case PhaseCompiler:
		return "compiler"
	case PhaseRuntime:
		return "runtime"
	case PhaseOptimizer:
		return "optimizer"
	default:
		return "unknown"
	}
}

type PrismError struct {
	Message  string
	Span     token.Span
	Severity Severity
	Phase    Phase
	Hint     string
	cause    error
}

func (e *PrismError) Error() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("[%s] %s at %s: %s", e.Phase, e.Severity, e.Span, e.Message))
	if e.Hint != "" {
		sb.WriteString(fmt.Sprintf("\n  hint: %s", e.Hint))
	}
	return sb.String()
}

func (e *PrismError) Unwrap() error {
	return e.cause
}

func (e *PrismError) WithHint(hint string) *PrismError {
	e.Hint = hint
	return e
}

func (e *PrismError) WithCause(cause error) *PrismError {
	e.cause = cause
	return e
}

func NewError(phase Phase, span token.Span, msg string) *PrismError {
	return &PrismError{
		Message:  msg,
		Span:     span,
		Severity: SeverityError,
		Phase:    phase,
	}
}

func NewWarning(phase Phase, span token.Span, msg string) *PrismError {
	return &PrismError{
		Message:  msg,
		Span:     span,
		Severity: SeverityWarning,
		Phase:    phase,
	}
}

func Errorf(phase Phase, span token.Span, format string, args ...interface{}) *PrismError {
	return NewError(phase, span, fmt.Sprintf(format, args...))
}

type ErrorList struct {
	errors []*PrismError
}

func NewErrorList() *ErrorList {
	return &ErrorList{}
}

func (el *ErrorList) Add(err *PrismError) {
	el.errors = append(el.errors, err)
}

func (el *ErrorList) AddError(phase Phase, span token.Span, msg string) {
	el.Add(NewError(phase, span, msg))
}

func (el *ErrorList) AddWarning(phase Phase, span token.Span, msg string) {
	el.Add(NewWarning(phase, span, msg))
}

func (el *ErrorList) HasErrors() bool {
	for _, e := range el.errors {
		if e.Severity == SeverityError {
			return true
		}
	}
	return false
}

func (el *ErrorList) Errors() []*PrismError {
	result := make([]*PrismError, 0)
	for _, e := range el.errors {
		if e.Severity == SeverityError {
			result = append(result, e)
		}
	}
	return result
}

func (el *ErrorList) Warnings() []*PrismError {
	result := make([]*PrismError, 0)
	for _, e := range el.errors {
		if e.Severity == SeverityWarning {
			result = append(result, e)
		}
	}
	return result
}

func (el *ErrorList) All() []*PrismError {
	cp := make([]*PrismError, len(el.errors))
	copy(cp, el.errors)
	return cp
}

func (el *ErrorList) Len() int {
	return len(el.errors)
}

func (el *ErrorList) ErrorCount() int {
	count := 0
	for _, e := range el.errors {
		if e.Severity == SeverityError {
			count++
		}
	}
	return count
}

func (el *ErrorList) WarningCount() int {
	count := 0
	for _, e := range el.errors {
		if e.Severity == SeverityWarning {
			count++
		}
	}
	return count
}

func (el *ErrorList) Clear() {
	el.errors = el.errors[:0]
}

func (el *ErrorList) Merge(other *ErrorList) {
	el.errors = append(el.errors, other.errors...)
}

func (el *ErrorList) Format() string {
	if len(el.errors) == 0 {
		return "no errors"
	}
	var sb strings.Builder
	for i, e := range el.errors {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(e.Error())
	}
	return sb.String()
}

func FormatSourceError(source string, err *PrismError) string {
	lines := strings.Split(source, "\n")
	lineIdx := err.Span.Start.Line - 1
	if lineIdx < 0 || lineIdx >= len(lines) {
		return err.Error()
	}

	var sb strings.Builder
	sb.WriteString(err.Error())
	sb.WriteByte('\n')

	sb.WriteString(fmt.Sprintf("  %d | %s\n", err.Span.Start.Line, lines[lineIdx]))

	col := err.Span.Start.Column
	width := err.Span.End.Column - err.Span.Start.Column
	if width < 1 {
		width = 1
	}
	padding := strings.Repeat(" ", len(fmt.Sprintf("  %d | ", err.Span.Start.Line))+col-1)
	sb.WriteString(padding)
	sb.WriteString(strings.Repeat("^", width))
	sb.WriteByte('\n')

	if err.Hint != "" {
		sb.WriteString(padding)
		sb.WriteString(err.Hint)
		sb.WriteByte('\n')
	}

	return sb.String()
}