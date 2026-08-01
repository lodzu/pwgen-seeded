package main

import (
	"strings"
	"testing"
)

func TestGenerateLength(t *testing.T) {
	cases := []struct {
		name   string
		opts   Options
		length int
	}{
		{name: "short", opts: Options{Length: 4, Seed: 1, Charset: "abc"}, length: 4},
		{name: "default size", opts: Options{Length: 16, Seed: 2, Charset: "alnum"}, length: 16},
		{name: "long", opts: Options{Length: 64, Seed: 3, Charset: "all"}, length: 64},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Generate(tc.opts)
			if err != nil {
				t.Fatalf("Generate returned error: %v", err)
			}
			if len(got) != tc.length {
				t.Fatalf("got %d characters, want %d", len(got), tc.length)
			}
		})
	}
}

func TestGenerateIsDeterministic(t *testing.T) {
	opts := Options{Length: 20, Seed: 42, Charset: "alnum"}
	first, err := Generate(opts)
	if err != nil {
		t.Fatalf("first call failed: %v", err)
	}
	second, err := Generate(opts)
	if err != nil {
		t.Fatalf("second call failed: %v", err)
	}
	if first != second {
		t.Fatalf("same seed gave %q then %q", first, second)
	}
}

func TestGenerateUsesOnlyCharset(t *testing.T) {
	set := "abc"
	pw, err := Generate(Options{Length: 50, Seed: 7, Charset: set})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	for _, r := range pw {
		if !strings.ContainsRune(set, r) {
			t.Fatalf("character %q is outside the charset", r)
		}
	}
}

func TestGenerateErrors(t *testing.T) {
	cases := []struct {
		name string
		opts Options
		want error
	}{
		{name: "zero length", opts: Options{Length: 0, Seed: 1, Charset: "abc"}, want: ErrBadLength},
		{name: "negative length", opts: Options{Length: -3, Seed: 1, Charset: "abc"}, want: ErrBadLength},
		{name: "empty charset", opts: Options{Length: 8, Seed: 1, Charset: ""}, want: ErrEmptyCharset},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Generate(tc.opts)
			if err != tc.want {
				t.Fatalf("got error %v, want %v", err, tc.want)
			}
		})
	}
}

func TestResolveCharset(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "lower name", input: "lower", want: "abcdefghijklmnopqrstuvwxyz"},
		{name: "digits name", input: "digits", want: "0123456789"},
		{name: "literal", input: "abc123", want: "abc123"},
		{name: "empty", input: "", wantErr: true},
		{name: "spaces", input: "a b", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveCharset(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error for %q", tc.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
