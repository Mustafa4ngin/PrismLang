package repl

import "testing"

func TestCompleteKeywords(t *testing.T) {
	c := NewCompleter()
	matches := c.Complete("wh")
	if len(matches) != 1 || matches[0] != "while" {
		t.Errorf("Complete(\"wh\") = %v", matches)
	}
}

func TestCompleteBuiltins(t *testing.T) {
	c := NewCompleter()
	matches := c.Complete("is")
	if len(matches) < 7 {
		t.Errorf("Complete(\"is\") should have >= 7 matches, got %d", len(matches))
	}
}

func TestCompleteUserDefined(t *testing.T) {
	c := NewCompleter()
	c.AddSymbol("myVariable")
	c.AddSymbol("myFunction")
	matches := c.Complete("my")
	if len(matches) != 2 {
		t.Errorf("Complete(\"my\") = %v", matches)
	}
}

func TestCompleteEmpty(t *testing.T) {
	c := NewCompleter()
	if c.Complete("") != nil {
		t.Error("empty prefix should return nil")
	}
}

func TestCompleteNoMatch(t *testing.T) {
	c := NewCompleter()
	matches := c.Complete("zzz")
	if len(matches) != 0 {
		t.Errorf("should have no matches, got %v", matches)
	}
}

func TestAddDuplicateSymbol(t *testing.T) {
	c := NewCompleter()
	c.AddSymbol("x")
	c.AddSymbol("x")
	if len(c.userDefined) != 1 {
		t.Error("should not add duplicate")
	}
}

func TestAllCompletions(t *testing.T) {
	c := NewCompleter()
	all := c.AllCompletions()
	if len(all) < 50 {
		t.Errorf("should have 50+ completions, got %d", len(all))
	}
}

func TestExtractLastWord(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"let x = pr", "pr"},
		{"print(le", "le"},
		{"arr[idx", "idx"},
		{"", ""},
		{"  ", ""},
		{"fn foo", "foo"},
	}
	for _, tt := range tests {
		got := ExtractLastWord(tt.input)
		if got != tt.want {
			t.Errorf("ExtractLastWord(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}