package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCountFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(path, []byte("hello\n日本語\n"), 0o644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	got, err := countFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := counts{lines: 2, words: 2, runes: 10, bytes: 16}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	if _, err := countFile(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

func TestFormatCounts(t *testing.T) {
	c := counts{lines: 2, words: 5, runes: 24, bytes: 30}

	cases := []struct {
		name  string
		opts  options
		label string
		want  string
	}{
		{
			name:  "all fields with label",
			opts:  options{lines: true, words: true, runes: true, bytes: true},
			label: "sample.txt",
			want:  "2 5 24 30 sample.txt",
		},
		{
			name:  "runes only without label",
			opts:  options{runes: true},
			label: "",
			want:  "24",
		},
		{
			name:  "lines and words for total",
			opts:  options{lines: true, words: true},
			label: "total",
			want:  "2 5 total",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatCounts(c, tc.opts, tc.label); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
