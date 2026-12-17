# runecount

Count lines, words, UTF-8 runes, and bytes from files or standard input.
Built while learning Go because Windows PowerShell has no built-in `wc` command and I wanted a quick way to check Japanese rune counts.

## Build

```powershell
git clone https://github.com/Custard-dev/runecount.git
cd runecount
go build .
```

## Usage

```powershell
"hello world" | .\runecount.exe
# 1 2 13 13
```

Pass one or more file paths directly, or pipe from standard input (PowerShell appends `\r\n` to piped text):

```powershell
.\runecount.exe notes.txt
.\runecount.exe -r notes.txt
```

Flags (all four fields are printed by default):

- `-l`: lines (`\n`)
- `-w`: words
- `-r`: runes (UTF-8 characters)
- `-b`: bytes

## Test

```powershell
go test ./...
```

## License

[MIT](LICENSE)
