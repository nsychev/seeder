# seeder

A tiny CLI that generates random passwords from a regexp-like template, using
`crypto/rand` for all randomness.

## Install

```sh
go install github.com/nsychev/seeder@latest
```

Or grab a prebuilt binary for Linux, macOS or Windows from the
[releases page](https://github.com/nsychev/seeder/releases).

## Usage

```console
$ seeder                      # default: <word>-<word>-<word>-<word>-<word>
five-random-dictionary-words-result

$ seeder '[A-Za-z0-9]{32}'
eeHmtkJxgwHTTHhMIyJyTzPUrtwqXcG3

$ seeder '<word>'
underground
```

Quote the pattern in your shell — `[`, `\` and `{` are shell metacharacters.

## Pattern syntax

| Syntax | Meaning |
| --- | --- |
| `[A-Za-z0-9]` | character class, with ranges and escapes |
| `\w` `\d` | word characters (`[A-Za-z0-9_]`) and digits |
| `\uXXXX` | a Unicode code point, usable as a range endpoint |
| `<word>` | a random lowercase English dictionary word |
| `{n}` | repeat the preceding token exactly `n` times |
| `{m,n}` | repeat the preceding token between `m` and `n` times |
| `\x` | any other escaped character is a literal |
| `x` | any other character is a literal |

Shorthand classes also work inside `[...]`, e.g. `[\d._-]`. Classes are
Unicode-aware, so `[а-я]`, `[\u4E00-\u9FFF]` and `[α-ω]` all work; a range
spanning the surrogate block skips it, so output is always valid UTF-8.

There is deliberately no whitespace shorthand and no negation: `\s`, `\S`,
`\W`, `\D` and `[^abc]` are rejected with an error rather than silently
meaning something else.

Examples:

```console
$ seeder '<word>{2}'                  # two words, no separator
picnicbroom

$ seeder '\d{4,6}'                    # a 4- to 6-digit PIN
81374

$ seeder '[\d._-]{10}'                # shorthand classes work inside [...]
48631..925

$ seeder '\w{4}-\w{4}-\w{4}'
Jd7q-mZ1x-0pTa

$ seeder '[0-9a-f]{64}'               # hexadecimal
fd9c43e3bc543571dc1b87d71a397c5ef4f819fde71fd4243eae999f03ae3e6a

$ seeder '[а-я]{12}'                  # any Unicode range works
шзтчйюоыъфвн
```

## Dictionary

The `<word>` token draws uniformly from ~35 000 lowercase English words of 4–8
letters, embedded in the binary (`internal/words/words.txt`), so five words give
roughly 76 bits of entropy.

## License

[MIT License](LICENSE) is applied to this repository.

The word list is derived from SCOWL Project. [See the copyright terms](THIRD-PARTY-NOTICES.txt)
for this list.
