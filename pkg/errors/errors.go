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
	all      []*PrismError
	errs     []*PrismError
	warns    []*PrismError
	hasError bool
}

func NewErrorList() *ErrorList {
	return &ErrorList{}
}

func (el *ErrorList) Add(err *PrismError) {
	el.all = append(el.all, err)
	switch err.Severity {
	case SeverityError:
		el.errs = append(el.errs, err)
		el.hasError = true
	case SeverityWarning:
		el.warns = append(el.warns, err)
	}
}

func (el *ErrorList) AddError(phase Phase, span token.Span, msg string) {
	el.Add(NewError(phase, span, msg))
}

func (el *ErrorList) AddWarning(phase Phase, span token.Span, msg string) {
	el.Add(NewWarning(phase, span, msg))
}

func (el *ErrorList) HasErrors() bool {
	return el.hasError
}

func (el *ErrorList) Errors() []*PrismError {
	return el.errs
}

func (el *ErrorList) Warnings() []*PrismError {
	return el.warns
}

func (el *ErrorList) All() []*PrismError {
	return el.all
}

func (el *ErrorList) Len() int {
	return len(el.all)
}

func (el *ErrorList) ErrorCount() int {
	return len(el.errs)
}

func (el *ErrorList) WarningCount() int {
	return len(el.warns)
}

func (el *ErrorList) Clear() {
	el.all = el.all[:0]
	el.errs = el.errs[:0]
	el.warns = el.warns[:0]
	el.hasError = false
}

func (el *ErrorList) Merge(other *ErrorList) {
	for _, e := range other.all {
		el.Add(e)
	}
}

func (el *ErrorList) Format() string {
	if len(el.all) == 0 {
		return "no errors"
	}
	var sb strings.Builder
	for i, e := range el.all {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString(e.Error())
	}
	return sb.String()
}

func FormatSourceError(source string, err *PrismError) string {
	return FormatSourceErrorLines(strings.Split(source, "\n"), err)
}

func FormatSourceErrorLines(lines []string, err *PrismError) string {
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