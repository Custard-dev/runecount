# runecount

[![CI](https://github.com/Custard-dev/runecount/actions/workflows/ci.yml/badge.svg)](https://github.com/Custard-dev/runecount/actions/workflows/ci.yml)

Count lines, words, UTF-8 runes, and bytes from files or standard input.
Built while learning Go because Windows PowerShell has no built-in `wc` command and I wanted a quick way to check Japanese rune counts.

## Install

```powershell
go install github.com/Custard-dev/runecount@latest
```

Prebuilt binaries are on [Releases](https://github.com/Custard-dev/runecount/releases).

Or build from source:

```powershell
git clone https://github.com/Custard-dev/runecount.git
cd runecount
go build .
```

## Usage

```powershell
"hello world" | runecount
# 1 2 13 13
```

Pass one or more file paths (use `-` for standard input), or pipe text directly (PowerShell appends `\r\n` to piped text):

```powershell
runecount notes.txt
runecount -r notes.txt
runecount -lw notes.txt
runecount notes.txt -
runecount -json notes.txt
```

Flags (all four fields are printed by default):

- `-l`: lines (`\n`)
- `-w`: words
- `-r`: runes (UTF-8 characters)
- `-b`: bytes
- `-L`: maximum line length in runes
- `-json`: print counts as JSON
- `-version`: print version

## Test

```powershell
go test ./...
```

## License

[MIT](LICENSE)
