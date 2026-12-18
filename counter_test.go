package main

import (
	"strings"
	"testing"
)

func TestCount(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  counts
	}{
		{
			name:  "empty",
			input: "",
			want:  counts{lines: 0, words: 0, runes: 0, bytes: 0, maxLine: 0},
		},
		{
			name:  "single line without newline",
			input: "hello world",
			want:  counts{lines: 0, words: 2, runes: 11, bytes: 11, maxLine: 11},
		},
		{
			name:  "multiple lines",
			input: "hello\nworld\n",
			want:  counts{lines: 2, words: 2, runes: 12, bytes: 12, maxLine: 5},
		},
		{
			name:  "windows crlf lines",
			input: "hello\r\nworld\r\n",
			want:  counts{lines: 2, words: 2, runes: 14, bytes: 14, maxLine: 5},
		},
		{
			name:  "japanese with spaces",
			input: "こんにちは 世界\n",
			want:  counts{lines: 1, words: 2, runes: 9, bytes: 23, maxLine: 8},
		},
		{
			name:  "fullwidth space",
			input: "日本語　テスト\n",
			want:  counts{lines: 1, words: 2, runes: 8, bytes: 22, maxLine: 7},
		},
		{
			name:  "mixed ascii and japanese",
			input: "半角abcと全角あいう\n",
			want:  counts{lines: 1, words: 1, runes: 12, bytes: 28, maxLine: 11},
		},
		{
			name:  "whitespace only",
			input: "   \t \n\n",
			want:  counts{lines: 2, words: 0, runes: 7, bytes: 7, maxLine: 5},
		},
		{
			name:  "longest line without trailing newline",
			input: "ab\n日本語テスト",
			want:  counts{lines: 1, words: 2, runes: 9, bytes: 21, maxLine: 6},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := count(strings.NewReader(tc.input))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
