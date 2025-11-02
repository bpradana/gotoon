package gotoon

import (
	"strings"
	"testing"
)

func expectLines(t *testing.T, doc string, want ...string) {
	t.Helper()
	lines := strings.Split(doc, "\n")
	if len(lines) != len(want) {
		t.Fatalf("line count mismatch: got %d, want %d\nGot:\n%s\nWant:\n%s",
			len(lines), len(want), doc, strings.Join(want, "\n"))
	}
	for i, line := range want {
		if lines[i] != line {
			t.Fatalf("line %d mismatch:\n got: %q\nwant: %q\nFull:\n%s",
				i+1, lines[i], line, doc)
		}
	}
}

func containsLine(lines []string, target string) bool {
	for _, line := range lines {
		if line == target {
			return true
		}
	}
	return false
}
