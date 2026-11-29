package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCountsAcrossLineEndingsAndFiles(t *testing.T) {
	dir := t.TempDir()
	counts := make(map[string]*Result)
	long := " ERROR " + strings.Repeat("x", 54)
	for index, newline := range []string{"\n", "\r\n"} {
		name := filepath.Join(dir, []string{"first.log", "second.log"}[index])
		lines := []string{"info", "time [worker] [host] [id] ERROR short", "time [worker] [host] [id] ERROR short", "time [worker] [host] [id]" + long + newline}
		if err := os.WriteFile(name, []byte(strings.Join(lines, newline)), 0600); err != nil {
			t.Fatal(err)
		}
		if n := readFile(name, counts); n != 3 {
			t.Fatalf("count = %d, want 3", n)
		}
	}
	if len(counts) != 2 {
		t.Fatalf("got %d groups, want 2", len(counts))
	}
	short := counts[" ERROR short"]
	if short == nil || short.Frequency != 4 || short.LineNumber != 2 || filepath.Base(short.LogFile) != "first.log" {
		t.Fatalf("short message: %+v", short)
	}
	if got := counts[long[:50]]; got == nil || got.Frequency != 2 {
		t.Fatalf("long message: %+v", got)
	}
}
