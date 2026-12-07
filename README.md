# go-basics

My Go learning assignments in one repository.

## Setup

Requires Go 1.26 or newer.

```bash
git clone https://github.com/YOUR_GITHUB_USERNAME/go-basics.git
cd go-basics
go test ./...
```

## Structure

| Path | What it is |
| --- | --- |
| `cmd/profile` | Variables, `var`, `:=`, `const`, `fmt.Printf` |
| `cmd/temperature` | Celsius to Fahrenheit using `os.Args` |
| `cmd/wordfreq` | Top 10 word frequencies from a text file |
| `cmd/shapes` | Interfaces, struct embedding, type switch |
| `cmd/calc` | Command line calculator with error handling |
| `cmd/urlcheck` | Concurrent URL status checker |
| `collections` | `RotateLeft` and `Unique` |
| `calc` | Calculator logic and errors |

## Running

```bash
go run ./cmd/profile
go run ./cmd/temperature 37        # 98.60
go run ./cmd/wordfreq README.md
go run ./cmd/shapes
go run ./cmd/calc 10 / 2           # 5
go run ./cmd/calc 10 "*" 2         # quote * so the shell does not expand it
go run ./cmd/urlcheck -file urls.txt -workers 5 -timeout 5s
```

## Slices share a backing array

A slice is a small header (pointer, length, capacity) that points to an array.
Slicing or assigning a slice does not copy the data, so both slices see the same elements.

```go
a := []int{1, 2, 3, 4}
b := a[:2]
b[0] = 99
fmt.Println(a) // [99 2 3 4]
```

`append` can also surprise you. If `b` still has spare capacity, it writes into the shared array:

```go
b = append(b, 100)
fmt.Println(a) // [99 2 100 4]
```

`copy()` fixes this by creating a new backing array and copying the values into it:

```go
c := make([]int, len(b))
copy(c, b)
c[0] = 0
fmt.Println(a[0]) // still 99
```

`collections.RotateLeft` uses `make` and `copy` so the input slice is never changed.

## Errors

- `calc.ErrDivideByZero` is a sentinel error. `Divide` wraps it with `%w`, so check it with `errors.Is`.
- `calc.InputError` is a custom type. Get it back with `errors.As`.
- `round2` is unexported, so it can only be used inside the `calc` package (it is tested from `calc_test.go`).
