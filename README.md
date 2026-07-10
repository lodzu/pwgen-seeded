# pwgen-seeded

A tiny seeded password generator written in Go. Give it a length, a seed, and
a charset and it prints the same password every time for the same inputs.

```
go run . --length 20 --seed 3
```

Named charsets are `lower`, `upper`, `digits`, `symbols`, `alnum`, and `all`.
Anything else is treated as a literal set of characters.

Run the tests with `go test ./...`.
