package repl

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

const maxHistorySize = 1000

type History struct {
	entries  []string
	filePath string
	pos      int
}

func NewHistory() *History {
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, ".prism_history")
	h := &History{
		filePath: path,
		entries:  make([]string, 0),
	}
	h.load()
	h.pos = len(h.entries)
	return h
}

func (h *History) Add(line string) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return
	}
	if len(h.entries) > 0 && h.entries[len(h.entries)-1] == trimmed {
		return
	}
	h.entries = append(h.entries, trimmed)
	if len(h.entries) > maxHistorySize {
		h.entries = h.entries[len(h.entries)-maxHistorySize:]
	}
	h.pos = len(h.entries)
}

func (h *History) Previous() (string, bool) {
	if h.pos <= 0 {
		return "", false
	}
	h.pos--
	return h.entries[h.pos], true
}

func (h *History) Next() (string, bool) {
	if h.pos >= len(h.entries)-1 {
		h.pos = len(h.entries)
		return "", false
	}
	h.pos++
	return h.entries[h.pos], true
}

func (h *History) Entries() []string {
	cp := make([]string, len(h.entries))
	copy(cp, h.entries)
	return cp
}

func (h *History) Len() int {
	return len(h.entries)
}

func (h *History) Reset() {
	h.pos = len(h.entries)
}

func (h *History) Search(prefix string) (string, bool) {
	for i := len(h.entries) - 1; i >= 0; i-- {
		if strings.HasPrefix(h.entries[i], prefix) {
			return h.entries[i], true
		}
	}
	return "", false
}

func (h *History) load() {
	f, err := os.Open(h.filePath)
	if err != nil {
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			h.entries = append(h.entries, line)
		}
	}
	if len(h.entries) > maxHistorySize {
		h.entries = h.entries[len(h.entries)-maxHistorySize:]
	}
}

func (h *History) Save() error {
	f, err := os.Create(h.filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	for _, entry := range h.entries {
		w.WriteString(entry)
		w.WriteByte('\n')
	}
	return w.Flush()
}