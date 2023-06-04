package formatter

import (
	"testing"
)

func TestFormatSimple(t *testing.T) {
	result, err := Format("let x = 42")
	if err != nil {
		t.Fatal(err)
	}
	if result == "" {
		t.Error("should produce output")
	}
}

func TestFormatFunction(t *testing.T) {
	result, err := Format("fn add(a, b) { return a + b }")
	if err != nil {
		t.Fatal(err)
	}
	if result == "" {
		t.Error("should produce output")
	}
}

func TestFormatInvalidSource(t *testing.T) {
	_, err := Format("let = = =")
	if err == nil {
		t.Error("should return error for invalid source")
	}
}

func TestFormatFile(t *testing.T) {
	result, err := FormatFile("let x = 1", "test.prism")
	if err != nil {
		t.Fatal(err)
	}
	if result == "" {
		t.Error("should produce output")
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.IndentSize != 2 {
		t.Errorf("indent = %d", cfg.IndentSize)
	}
}

func TestCheck(t *testing.T) {
	_, err := Check("let x = 42")
	if err != nil {
		t.Fatal(err)
	}
}