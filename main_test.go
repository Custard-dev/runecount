package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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
	want := counts{lines: 2, words: 2, runes: 10, bytes: 16, maxLine: 5}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	if _, err := countFile(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Error("expected error for missing file, got nil")
	}
}

func TestFormatRows(t *testing.T) {
	c := counts{lines: 2, words: 5, runes: 24, bytes: 30}

	cases := []struct {
		name string
		rows []countRow
		opts options
		want string
	}{
		{
			name: "all fields with label",
			rows: []countRow{{label: "sample.txt", counts: c}},
			opts: options{lines: true, words: true, runes: true, bytes: true},
			want: "2 5 24 30 sample.txt",
		},
		{
			name: "runes only without label",
			rows: []countRow{{counts: c}},
			opts: options{runes: true},
			want: "24",
		},
		{
			name: "lines and words for total",
			rows: []countRow{{label: "total", counts: c}},
			opts: options{lines: true, words: true},
			want: "2 5 total",
		},
		{
			name: "multiple rows aligned",
			rows: []countRow{
				{label: "a.txt", counts: c},
				{label: "b.txt", counts: counts{lines: 10, words: 100, runes: 1200, bytes: 1500}},
				{label: "total", counts: counts{lines: 12, words: 105, runes: 1224, bytes: 1530}},
			},
			opts: options{lines: true, words: true, runes: true, bytes: true},
			want: strings.Join([]string{
				" 2   5   24   30 a.txt",
				"10 100 1200 1500 b.txt",
				"12 105 1224 1530 total",
			}, "\n"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := strings.Join(formatRows(tc.rows, tc.opts), "\n"); got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	fileA := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(fileA, []byte("one two\n"), 0o644); err != nil {
		t.Fatalf("write a.txt: %v", err)
	}
	fileB := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(fileB, []byte("three four five\nsix\n"), 0o644); err != nil {
		t.Fatalf("write b.txt: %v", err)
	}

	t.Run("file and stdin hyphen aligned", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{fileA, "-"}, strings.NewReader("alpha beta gamma\n"), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
		}
		want := "1 2  8  8 " + fileA + "\n" +
			"1 3 17 17 -\n" +
			"2 5 25 25 total\n"
		if stdout.String() != want {
			t.Errorf("got:\n%q\nwant:\n%q", stdout.String(), want)
		}
	})

	t.Run("json stdin includes zero fields", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--json"}, strings.NewReader(""), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
		}
		var got map[string]int
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal json: %v (%q)", err, stdout.String())
		}
		if len(got) != 4 || got["lines"] != 0 || got["words"] != 0 || got["runes"] != 0 || got["bytes"] != 0 {
			t.Errorf("got %v, want all zero fields", got)
		}
	})

	t.Run("json single flag omits other fields", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-r", "--json"}, strings.NewReader("日本語"), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
		}
		var got map[string]int
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal json: %v", err)
		}
		if len(got) != 1 || got["runes"] != 3 {
			t.Errorf("got %v, want map[runes:3]", got)
		}
	})

	t.Run("json multiple files", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--json", fileA, fileB}, strings.NewReader(""), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
		}
		var got struct {
			Files []struct {
				File  string `json:"file"`
				Lines int    `json:"lines"`
				Words int    `json:"words"`
				Runes int    `json:"runes"`
				Bytes int    `json:"bytes"`
			} `json:"files"`
			Total struct {
				Lines int `json:"lines"`
				Words int `json:"words"`
				Runes int `json:"runes"`
				Bytes int `json:"bytes"`
			} `json:"total"`
		}
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal json: %v (%q)", err, stdout.String())
		}
		if len(got.Files) != 2 || got.Files[0].File != fileA || got.Files[1].File != fileB {
			t.Fatalf("unexpected files: %+v", got.Files)
		}
		if got.Total.Lines != 3 || got.Total.Words != 6 || got.Total.Runes != 28 || got.Total.Bytes != 28 {
			t.Errorf("unexpected total: %+v", got.Total)
		}
	})

	t.Run("missing file returns non-zero", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		missing := filepath.Join(dir, "missing.txt")
		code := run([]string{missing, fileA}, strings.NewReader(""), &stdout, &stderr)
		if code != 1 {
			t.Errorf("exit code = %d, want 1", code)
		}
		if stderr.Len() == 0 {
			t.Error("expected error message on stderr")
		}
		if !strings.Contains(stdout.String(), fileA) {
			t.Errorf("expected %s in stdout, got %q", fileA, stdout.String())
		}
	})

	t.Run("max line length across multiple files", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-L", fileA, fileB}, strings.NewReader(""), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
		}
		want := " 7 " + fileA + "\n" +
			"15 " + fileB + "\n" +
			"15 total\n"
		if stdout.String() != want {
			t.Errorf("got:\n%q\nwant:\n%q", stdout.String(), want)
		}
	})

	t.Run("max line length json", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-L", "-json"}, strings.NewReader("ab\n日本語\n"), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
		}
		var got map[string]int
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal json: %v (%q)", err, stdout.String())
		}
		if len(got) != 1 || got["max_line"] != 3 {
			t.Errorf("got %v, want map[max_line:3]", got)
		}
	})

	t.Run("version flag", func(t *testing.T) {
		orig := version
		version = "v0.1.0"
		t.Cleanup(func() { version = orig })

		var stdout, stderr bytes.Buffer
		code := run([]string{"-version"}, strings.NewReader(""), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
		}
		if stdout.String() != "runecount v0.1.0\n" {
			t.Errorf("got %q, want %q", stdout.String(), "runecount v0.1.0\n")
		}
	})

	t.Run("help returns zero", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-h"}, strings.NewReader(""), &stdout, &stderr)
		if code != 0 {
			t.Errorf("exit code = %d, want 0", code)
		}
		if !strings.Contains(stderr.String(), "Usage: runecount") {
			t.Errorf("expected usage in stderr, got %q", stderr.String())
		}
	})

	t.Run("combined short flags", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-lw", fileA}, strings.NewReader(""), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
		}
		want := "1 2 " + fileA + "\n"
		if stdout.String() != want {
			t.Errorf("got %q, want %q", stdout.String(), want)
		}
	})

	t.Run("combined short flags with json and max line", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-rL", "-json"}, strings.NewReader("ab\n日本語\n"), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
		}
		var got map[string]int
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal json: %v (%q)", err, stdout.String())
		}
		if len(got) != 2 || got["runes"] != 7 || got["max_line"] != 3 {
			t.Errorf("got %v, want map[runes:7 max_line:3]", got)
		}
	})

	t.Run("combined short flags with unknown char fails", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-lx"}, strings.NewReader(""), &stdout, &stderr)
		if code != 2 {
			t.Errorf("exit code = %d, want 2", code)
		}
	})

	t.Run("stop expanding short flags after --", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-l", "--", "-rw"}, strings.NewReader(""), &stdout, &stderr)
		if code != 1 {
			t.Errorf("exit code = %d, want 1", code)
		}
		if !strings.Contains(stderr.String(), "-rw") {
			t.Errorf("expected -rw treated as filename in stderr, got %q", stderr.String())
		}
	})
}
