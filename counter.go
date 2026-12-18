package main

import (
	"bufio"
	"errors"
	"io"
	"unicode"
)

type counts struct {
	lines   int
	words   int
	runes   int
	bytes   int
	maxLine int
}

// count reads from r and counts '\n' lines, words, UTF-8 runes, bytes, and max line length in runes.
func count(r io.Reader) (counts, error) {
	reader := bufio.NewReader(r)
	var c counts
	inWord := false
	lineRunes := 0
	pendingCR := false

	for {
		ch, size, err := reader.ReadRune()
		if size > 0 {
			c.bytes += size
			c.runes++
			if ch == '\n' {
				c.lines++
				pendingCR = false
				if lineRunes > c.maxLine {
					c.maxLine = lineRunes
				}
				lineRunes = 0
			} else {
				if pendingCR {
					lineRunes++
					pendingCR = false
				}
				if ch == '\r' {
					pendingCR = true
				} else {
					lineRunes++
				}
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

	if pendingCR {
		lineRunes++
	}
	if lineRunes > c.maxLine {
		c.maxLine = lineRunes
	}

	return c, nil
}
