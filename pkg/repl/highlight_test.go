package repl

import (
	"strings"
	"testing"
)

func TestHighlightKeyword(t *testing.T) {
	result := Highlight("let x = 42")
	if !strings.Contains(result, ColorBlue) {
		t.Error("should highlight 'let' keyword")
	}
}

func TestHighlightString(t *testing.T) {
	result := Highlight(`print("hello")`)
	if !strings.Contains(result, ColorGreen) {
		t.Error("should highlight string literal")
	}
}

func TestHighlightNumber(t *testing.T) {
	result := Highlight("let x = 42")
	if !strings.Contains(result, ColorCyan) {
		t.Error("should highlight number")
	}
}

func TestHighlightComment(t *testing.T) {
	result := Highlight("x = 1 // comment")
	if !strings.Contains(result, ColorGray) {
		t.Error("should highlight comment")
	}
}

func TestHighlightBooleans(t *testing.T) {
	result := Highlight("true and false")
	if !strings.Contains(result, ColorCyan) {
		t.Error("should highlight boolean")
	}
}

func TestHighlightPlainIdent(t *testing.T) {
	result := Highlight("myVar")
	if strings.Contains(result, "\033[") {
		t.Error("plain identifiers should not be highlighted")
	}
}

func TestTokenizeForHighlight(t *testing.T) {
	tokens := tokenizeForHighlight(`let x = "hello" + 42`)
	if len(tokens) < 5 {
		t.Errorf("expected >= 5 tokens, got %d", len(tokens))
	}
}

func TestHighlightEmpty(t *testing.T) {
	result := Highlight("")
	if result != "" {
		t.Error("empty should produce empty")
	}
}