package main

import (
	"bufio"
	"errors"
	"io"
	"unicode"
)

type counts struct {
	lines int
	words int
	runes int
	bytes int
}

// count reads from r and counts '\n' lines, words, UTF-8 runes, and bytes.
func count(r io.Reader) (counts, error) {
	reader := bufio.NewReader(r)
	var c counts
	inWord := false

	for {
		ch, size, err := reader.ReadRune()
		if size > 0 {
			c.bytes += size
			c.runes++
			if ch == '\n' {
				c.lines++
			}
			if unicode.IsSpace(ch) {
				inWord = false
			} else if !inWord {
				c.words++
				inWord = true
			}
		}

		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return counts{}, err
		}
	}

	return c, nil
}
