package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type options struct {
	lines bool
	words bool
	runes bool
	bytes bool
}

func formatCounts(c counts, opts options, label string) string {
	var cols []string
	if opts.lines {
		cols = append(cols, strconv.Itoa(c.lines))
	}
	if opts.words {
		cols = append(cols, strconv.Itoa(c.words))
	}
	if opts.runes {
		cols = append(cols, strconv.Itoa(c.runes))
	}
	if opts.bytes {
		cols = append(cols, strconv.Itoa(c.bytes))
	}

	line := strings.Join(cols, " ")
	if label != "" {
		return line + " " + label
	}
	return line
}

func countFile(path string) (counts, error) {
	f, err := os.Open(path)
	if err != nil {
		return counts{}, err
	}
	defer f.Close()

	return count(f)
}

func main() {
	var opts options
	flag.BoolVar(&opts.lines, "l", false, "print newline counts")
	flag.BoolVar(&opts.words, "w", false, "print word counts")
	flag.BoolVar(&opts.runes, "r", false, "print rune counts")
	flag.BoolVar(&opts.bytes, "b", false, "print byte counts")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: runecount [flags] [file...]")
		flag.PrintDefaults()
	}
	flag.Parse()

	if !opts.lines && !opts.words && !opts.runes && !opts.bytes {
		opts = options{lines: true, words: true, runes: true, bytes: true}
	}

	files := flag.Args()
	if len(files) == 0 {
		c, err := count(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "runecount: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(formatCounts(c, opts, ""))
		return
	}

	var total counts
	exitCode := 0
	for _, path := range files {
		c, err := countFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "runecount: %v\n", err)
			exitCode = 1
			continue
		}
		fmt.Println(formatCounts(c, opts, path))
		total.lines += c.lines
		total.words += c.words
		total.runes += c.runes
		total.bytes += c.bytes
	}

	if len(files) > 1 {
		fmt.Println(formatCounts(total, opts, "total"))
	}

	if exitCode != 0 {
		os.Exit(exitCode)
	}
}
