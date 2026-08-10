package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pwgen", flag.ContinueOnError)
	fs.SetOutput(stderr)

	length := fs.Int("length", 16, "characters per password")
	seed := fs.Int64("seed", 0, "seed for the deterministic source")
	charset := fs.String("charset", "alnum", "named charset or literal characters")
	count := fs.Int("count", 1, "how many passwords to print")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	set, err := ResolveCharset(*charset)
	if err != nil {
		fmt.Fprintf(stderr, "pwgen: %v\n", err)
		return 2
	}
	if *count < 1 {
		fmt.Fprintln(stderr, "pwgen: count must be at least 1")
		return 2
	}
	for i := 0; i < *count; i++ {
		pw, err := Generate(Options{Length: *length, Seed: *seed + int64(i), Charset: set})
		if err != nil {
			fmt.Fprintf(stderr, "pwgen: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, pw)
	}
	return 0
}
