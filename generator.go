package main

import (
	"errors"
	"fmt"
	"math/rand"
)

var (
	ErrEmptyCharset = errors.New("charset must not be empty")
	ErrBadLength    = errors.New("length must be at least 1")
)

var namedCharsets = map[string]string{
	"lower":   "abcdefghijklmnopqrstuvwxyz",
	"upper":   "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
	"digits":  "0123456789",
	"symbols": "!@#$%^&*()-_=+[]{}<>",
	"alnum":   "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789",
	"all":     "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()-_=+[]{}<>",
}

// Options describes one password request.
type Options struct {
	Length  int
	Seed    int64
	Charset string
}

// ResolveCharset turns a charset name into the actual character set. Names that
// are not known are treated as literal characters so callers can pass their own
// small alphabet.
func ResolveCharset(name string) (string, error) {
	if name == "" {
		return "", ErrEmptyCharset
	}
	if set, ok := namedCharsets[name]; ok {
		return set, nil
	}
	for _, r := range name {
		if r == ' ' || r == '\t' || r == '\n' {
			return "", fmt.Errorf("charset %q contains whitespace", name)
		}
	}
	return name, nil
}

// Generate builds a password by drawing characters from the charset with a
// source seeded by opts.Seed, so equal options always give equal output.
func Generate(opts Options) (string, error) {
	if opts.Length < 1 {
		return "", ErrBadLength
	}
	if opts.Charset == "" {
		return "", ErrEmptyCharset
	}
	src := rand.New(rand.NewSource(opts.Seed))
	out := make([]byte, opts.Length)
	for i := range out {
		out[i] = opts.Charset[src.Intn(len(opts.Charset))]
	}
	return string(out), nil
}
