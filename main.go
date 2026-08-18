package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/nsychev/seeder/internal/pattern"
)

const defaultPattern = "<word>-<word>-<word>-<word>-<word>"

// version is overridden at build time via -ldflags "-X main.version=...".
var version = "dev"

const usage = `seeder generates random passwords.

Usage:
  seeder [pattern]

The default pattern is "%s".

Pattern syntax:
  [A-Za-z0-9]  character class, with ranges and escapes
  \w \d        shorthand classes (also usable inside [...])
  \uXXXX       a Unicode code point, e.g. [\u4E00-\u9FFF]
  <word>       a random lowercase English dictionary word
  {n} {m,n}    repeat the preceding token n, or between m and n, times
  \x           any other escaped character is a literal

Examples:
  seeder                      five-random-dictionary-words-result
  seeder '[A-Za-z0-9]{32}'    eeHmtkJxgwHTTHhMIyJyTzPUrtwqXcG3
  seeder '<word>'             underground
`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "seeder:", err)
		os.Exit(1)
	}
}

func run() error {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), usage, defaultPattern)
	}
	flag.Parse()

	if *showVersion {
		fmt.Println("seeder", version)
		return nil
	}

	if flag.NArg() > 1 {
		flag.Usage()
		return fmt.Errorf("expected at most one pattern, got %d", flag.NArg())
	}

	spec := defaultPattern
	if flag.NArg() == 1 {
		spec = flag.Arg(0)
	}

	p, err := pattern.Compile(spec)
	if err != nil {
		return err
	}
	password, err := p.Generate()
	if err != nil {
		return err
	}
	fmt.Println(password)
	return nil
}
