package repl

import "testing"

func TestHistoryAdd(t *testing.T) {
	h := &History{entries: make([]string, 0)}
	h.Add("let x = 1")
	h.Add("let y = 2")
	if h.Len() != 2 {
		t.Errorf("len = %d", h.Len())
	}
}

func TestHistoryNoDuplicates(t *testing.T) {
	h := &History{entries: make([]string, 0)}
	h.Add("let x = 1")
	h.Add("let x = 1")
	if h.Len() != 1 {
		t.Errorf("len = %d, expected 1 (no duplicates)", h.Len())
	}
}

func TestHistorySkipEmpty(t *testing.T) {
	h := &History{entries: make([]string, 0)}
	h.Add("")
	h.Add("   ")
	if h.Len() != 0 {
		t.Error("should skip empty lines")
	}
}

func TestHistoryNavigation(t *testing.T) {
	h := &History{entries: make([]string, 0)}
	h.Add("first")
	h.Add("second")
	h.Add("third")

	s, ok := h.Previous()
	if !ok || s != "third" {
		t.Errorf("prev = %q", s)
	}
	s, ok = h.Previous()
	if !ok || s != "second" {
		t.Errorf("prev = %q", s)
	}
	s, ok = h.Next()
	if !ok || s != "third" {
		t.Errorf("next = %q", s)
	}
}

func TestHistorySearch(t *testing.T) {
	h := &History{entries: make([]string, 0)}
	h.Add("let x = 1")
	h.Add("print(x)")
	h.Add("let y = 2")

	s, ok := h.Search("let")
	if !ok || s != "let y = 2" {
		t.Errorf("search = %q", s)
	}
	_, ok = h.Search("nonexistent")
	if ok {
		t.Error("should not find nonexistent")
	}
}

func TestHistoryEntries(t *testing.T) {
	h := &History{entries: make([]string, 0)}
	h.Add("a")
	h.Add("b")
	entries := h.Entries()
	if len(entries) != 2 {
		t.Errorf("entries = %d", len(entries))
	}
	entries[0] = "modified"
	if h.entries[0] != "a" {
		t.Error("Entries should return a copy")
	}
}

func TestHistoryMaxSize(t *testing.T) {
	h := &History{entries: make([]string, 0)}
	for i := 0; i < 1100; i++ {
		h.Add("line")
		h.entries = append(h.entries, "unique") // force growth
	}
	h.Add("final")
	if h.Len() > maxHistorySize+10 {
		t.Errorf("should cap at maxHistorySize, got %d", h.Len())
	}
}