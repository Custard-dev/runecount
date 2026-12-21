package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
)

var version string

func resolveVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

type options struct {
	lines   bool
	words   bool
	runes   bool
	bytes   bool
	maxLine bool
	json    bool
}

type countRow struct {
	label  string
	counts counts
}

type jsonCount struct {
	File    string `json:"file,omitempty"`
	Lines   *int   `json:"lines,omitempty"`
	Words   *int   `json:"words,omitempty"`
	Runes   *int   `json:"runes,omitempty"`
	Bytes   *int   `json:"bytes,omitempty"`
	MaxLine *int   `json:"max_line,omitempty"`
}

func (o options) fields(c counts) []string {
	var cols []string
	if o.lines {
		cols = append(cols, strconv.Itoa(c.lines))
	}
	if o.words {
		cols = append(cols, strconv.Itoa(c.words))
	}
	if o.runes {
		cols = append(cols, strconv.Itoa(c.runes))
	}
	if o.bytes {
		cols = append(cols, strconv.Itoa(c.bytes))
	}
	if o.maxLine {
		cols = append(cols, strconv.Itoa(c.maxLine))
	}
	return cols
}

func formatRows(rows []countRow, opts options) []string {
	if len(rows) == 0 {
		return nil
	}

	grid := make([][]string, len(rows))
	var widths []int
	for i, row := range rows {
		cols := opts.fields(row.counts)
		grid[i] = cols
		if widths == nil {
			widths = make([]int, len(cols))
		}
		for j, col := range cols {
			if len(col) > widths[j] {
				widths[j] = len(col)
			}
		}
	}

	out := make([]string, len(rows))
	for i, cols := range grid {
		padded := make([]string, len(cols))
		for j, col := range cols {
			padded[j] = fmt.Sprintf("%*s", widths[j], col)
		}
		line := strings.Join(padded, " ")
		if rows[i].label != "" {
			line += " " + rows[i].label
		}
		out[i] = line
	}
	return out
}

func toJSONCount(label string, c counts, opts options) jsonCount {
	item := jsonCount{File: label}
	if opts.lines {
		v := c.lines
		item.Lines = &v
	}
	if opts.words {
		v := c.words
		item.Words = &v
	}
	if opts.runes {
		v := c.runes
		item.Runes = &v
	}
	if opts.bytes {
		v := c.bytes
		item.Bytes = &v
	}
	if opts.maxLine {
		v := c.maxLine
		item.MaxLine = &v
	}
	return item
}

func writeJSON(w io.Writer, rows []countRow, total *counts, opts options) error {
	if len(rows) == 0 {
		return nil
	}
	enc := json.NewEncoder(w)
	if total != nil {
		items := make([]jsonCount, len(rows))
		for i, row := range rows {
			items[i] = toJSONCount(row.label, row.counts, opts)
		}
		payload := struct {
			Files []jsonCount `json:"files"`
			Total jsonCount   `json:"total"`
		}{
			Files: items,
			Total: toJSONCount("", *total, opts),
		}
		return enc.Encode(payload)
	}
	return enc.Encode(toJSONCount(rows[0].label, rows[0].counts, opts))
}

func countFile(path string) (counts, error) {
	f, err := os.Open(path)
	if err != nil {
		return counts{}, err
	}
	defer f.Close()

	return count(f)
}

func countInput(path string, stdin io.Reader) (counts, error) {
	if path == "-" {
		return count(stdin)
	}
	return countFile(path)
}

func expandShortFlags(args []string) []string {
	out := make([]string, 0, len(args))
	for i, arg := range args {
		if len(arg) == 0 || arg[0] != '-' || arg == "-" || arg == "--" {
			return append(out, args[i:]...)
		}
		if len(arg) > 2 && isShortFlagCluster(arg[1:]) {
			for j := 1; j < len(arg); j++ {
				out = append(out, "-"+arg[j:j+1])
			}
			continue
		}
		out = append(out, arg)
	}
	return out
}

func isShortFlagCluster(s string) bool {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case 'l', 'w', 'r', 'b', 'L':
		default:
			return false
		}
	}
	return true
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var opts options
	var showVersion bool
	fs := flag.NewFlagSet("runecount", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.BoolVar(&opts.lines, "l", false, "print newline counts")
	fs.BoolVar(&opts.words, "w", false, "print word counts")
	fs.BoolVar(&opts.runes, "r", false, "print rune counts")
	fs.BoolVar(&opts.bytes, "b", false, "print byte counts")
	fs.BoolVar(&opts.maxLine, "L", false, "print maximum line length in runes")
	fs.BoolVar(&opts.json, "json", false, "print counts as JSON")
	fs.BoolVar(&showVersion, "version", false, "print version")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: runecount [flags] [file...]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(expandShortFlags(args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if showVersion {
		fmt.Fprintf(stdout, "runecount %s\n", resolveVersion())
		return 0
	}

	if !opts.lines && !opts.words && !opts.runes && !opts.bytes && !opts.maxLine {
		opts.lines = true
		opts.words = true
		opts.runes = true
		opts.bytes = true
	}

	files := fs.Args()
	if len(files) == 0 {
		c, err := count(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "runecount: %v\n", err)
			return 1
		}
		rows := []countRow{{counts: c}}
		if opts.json {
			if err := writeJSON(stdout, rows, nil, opts); err != nil {
				fmt.Fprintf(stderr, "runecount: %v\n", err)
				return 1
			}
			return 0
		}
		fmt.Fprintln(stdout, formatRows(rows, opts)[0])
		return 0
	}

	var rows []countRow
	var total counts
	exitCode := 0
	for _, path := range files {
		c, err := countInput(path, stdin)
		if err != nil {
			fmt.Fprintf(stderr, "runecount: %v\n", err)
			exitCode = 1
			continue
		}
		rows = append(rows, countRow{label: path, counts: c})
		total.lines += c.lines
		total.words += c.words
		total.runes += c.runes
		total.bytes += c.bytes
		if c.maxLine > total.maxLine {
			total.maxLine = c.maxLine
		}
	}

	var totalPtr *counts
	if len(files) > 1 && len(rows) > 0 {
		totalPtr = &total
	}

	if opts.json {
		if err := writeJSON(stdout, rows, totalPtr, opts); err != nil {
			fmt.Fprintf(stderr, "runecount: %v\n", err)
			return 1
		}
		return exitCode
	}

	if totalPtr != nil {
		rows = append(rows, countRow{label: "total", counts: total})
	}
	for _, line := range formatRows(rows, opts) {
		fmt.Fprintln(stdout, line)
	}
	return exitCode
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
