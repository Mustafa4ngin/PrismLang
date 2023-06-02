package linter

import (
	"testing"

	"github.com/Mustafa4ngin/PrismLang/pkg/parser"
)

func lint(t *testing.T, source string) []Issue {
	t.Helper()
	prog, errs := parser.ParseSource(source, "test")
	if errs.HasErrors() {
		t.Fatalf("parse: %s", errs.Format())
	}
	l := New()
	return l.Lint(prog)
}

func hasRule(issues []Issue, rule string) bool {
	for _, i := range issues {
		if i.Rule == rule {
			return true
		}
	}
	return false
}

func TestLintUnusedVariable(t *testing.T) {
	issues := lint(t, "let x = 42")
	if !hasRule(issues, "unused-var") {
		t.Error("should detect unused variable")
	}
}

func TestLintUsedVariable(t *testing.T) {
	issues := lint(t, "let x = 42\nprint(x)")
	if hasRule(issues, "unused-var") {
		t.Error("should not flag used variable")
	}
}

func TestLintUnreachableCode(t *testing.T) {
	issues := lint(t, `
fn f() {
  return 1
  let x = 2
}
`)
	if !hasRule(issues, "unreachable") {
		t.Error("should detect unreachable code")
	}
}

func TestLintEmptyWhile(t *testing.T) {
	issues := lint(t, "while true {}")
	if !hasRule(issues, "empty-block") {
		t.Error("should detect empty while body")
	}
}

func TestLintEmptyFunction(t *testing.T) {
	issues := lint(t, "fn f() {}")
	if !hasRule(issues, "empty-block") {
		t.Error("should detect empty function body")
	}
}

func TestLintNoIssues(t *testing.T) {
	issues := lint(t, `
fn add(a, b) {
  return a + b
}
let result = add(1, 2)
print(result)
`)
	if len(issues) > 0 {
		t.Errorf("expected no issues, got %d: %v", len(issues), issues)
	}
}

func TestLintShadowing(t *testing.T) {
	issues := lint(t, `
let x = 1
fn f() {
  let x = 2
  return x
}
print(f())
`)
	if !hasRule(issues, "shadowing") {
		t.Error("should detect variable shadowing")
	}
}