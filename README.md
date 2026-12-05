# AdventOfCode
Solving Advent of Code to get familiar with using Go

## Set up a new day

From the repository root:

```bash
bash setup-day.sh "2026/Day 5"
cd "2026/Day 5"
go run .
```

The script creates `go.mod` and `main.go` using the installed stable Go version.
It refuses to overwrite either file and leaves your input and question files
unchanged. Relative day directories are resolved from the repository root;
absolute paths also work. Directory names such as `Day5` and `Day 5` are both
supported; provide the exact directory you want.

Add `Input.txt` to the day's directory, or pass another filename:

```bash
go run . "my-input.txt"
```

The generated app reads input without solving the puzzle or guessing its format:

| Accessor | Suitable inputs |
| --- | --- |
| `input.Raw` | Single instruction strings, custom delimiters, or whole-file parsing |
| `input.Lines` | Barcodes, coordinates, records, or variable-length rows |
| `input.Blocks` | Groups separated by blank or whitespace-only lines |
| `input.Tokens()` | Whitespace-separated values |
| `input.Integers()` | Whitespace-separated signed 64-bit integers; returns parsing errors |
| `input.Grid()` | Rectangular rune grids; returns errors for empty or uneven rows |

CRLF line endings are normalized. Spaces and internal blank lines are preserved
in `Raw` and `Lines`; a final newline does not add a phantom row. Integers and
grids are parsed only when you call their helpers. Comma-separated values,
ranges, and mixed records can be parsed from `Raw` or `Lines` according to each
puzzle's rules.

If question and input filenames are swapped, pass the file containing the actual
input explicitly. The script does not rename files or infer their contents.
