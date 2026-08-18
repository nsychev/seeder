// Package pattern generates random passwords by given templates.
//
// Supported syntax:
//
//	[A-Za-z0-9]  character class, with ranges and escapes
//	\w \d        shorthand classes (also usable inside [...])
//	\uXXXX       a Unicode code point, usable as a range endpoint
//	<word>       a random lowercase English dictionary word
//	{n} {m,n}    repeat the preceding token n, or between m and n, times
//	\x           any other escaped character is a literal
//	x            any other character is a literal
package pattern

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nsychev/seeder/internal/words"
)

// maxRepeat bounds {m,n} so a typo cannot ask for a gigabyte of output.
const maxRepeat = 100000

type kind int

const (
	kindLiteral kind = iota
	kindClass
	kindWord
)

type node struct {
	kind kind
	lit  rune
	set  []rune
	min  int
	max  int
}

type Pattern struct {
	nodes []node
}

// Compile parses a password template.
func Compile(s string) (*Pattern, error) {
	p := &parser{src: []rune(s)}
	nodes, err := p.parse()
	if err != nil {
		return nil, err
	}
	return &Pattern{nodes: nodes}, nil
}

// Generate returns one random password by the pattern.
func (p *Pattern) Generate() (string, error) {
	var b strings.Builder
	for _, n := range p.nodes {
		count, err := repeatCount(n)
		if err != nil {
			return "", err
		}
		for range count {
			switch n.kind {
			case kindLiteral:
				b.WriteRune(n.lit)
			case kindClass:
				r, err := pick(n.set)
				if err != nil {
					return "", err
				}
				b.WriteRune(r)
			case kindWord:
				w, err := pick(words.List)
				if err != nil {
					return "", err
				}
				b.WriteString(w)
			}
		}
	}
	return b.String(), nil
}

func repeatCount(n node) (int, error) {
	if n.min == n.max {
		return n.min, nil
	}
	extra, err := randInt(n.max - n.min + 1)
	if err != nil {
		return 0, err
	}
	return n.min + extra, nil
}

// pick returns a uniformly random element of items.
func pick[T any](items []T) (T, error) {
	var zero T
	i, err := randInt(len(items))
	if err != nil {
		return zero, err
	}
	return items[i], nil
}

// randInt returns a uniformly random integer in [0, n).
func randInt(n int) (int, error) {
	if n <= 0 {
		return 0, fmt.Errorf("cannot pick from an empty set")
	}
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0, fmt.Errorf("read randomness: %w", err)
	}
	return int(v.Int64()), nil
}

type parser struct {
	src []rune
	pos int
}

func (p *parser) parse() ([]node, error) {
	var nodes []node
	for p.pos < len(p.src) {
		n, err := p.parseAtom()
		if err != nil {
			return nil, err
		}
		if err := p.parseQuantifier(&n); err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("empty pattern")
	}
	return nodes, nil
}

func (p *parser) parseAtom() (node, error) {
	n := node{min: 1, max: 1}
	switch c := p.src[p.pos]; c {
	case '[':
		set, err := p.parseClass()
		if err != nil {
			return n, err
		}
		n.kind, n.set = kindClass, set
	case '<':
		if !p.consumeWordToken() {
			return n, p.errorf(p.pos, "unknown token: only <word> is supported")
		}
		n.kind = kindWord
	case '\\':
		set, lit, isClass, err := p.parseEscape()
		if err != nil {
			return n, err
		}
		if isClass {
			n.kind, n.set = kindClass, set
		} else {
			n.kind, n.lit = kindLiteral, lit
		}
	case ']', '}':
		return n, p.errorf(p.pos, "unexpected %q", string(c))
	case '{':
		return n, p.errorf(p.pos, "quantifier {...} must follow a token")
	default:
		p.pos++
		n.kind, n.lit = kindLiteral, c
	}
	return n, nil
}

func (p *parser) consumeWordToken() bool {
	const tok = "<word>"
	if strings.HasPrefix(string(p.src[p.pos:]), tok) {
		p.pos += len([]rune(tok))
		return true
	}
	return false
}

// parseEscape consumes a backslash escape at the current position. It returns
// either a shorthand class (isClass) or a single literal rune.
func (p *parser) parseEscape() (set []rune, lit rune, isClass bool, err error) {
	start := p.pos
	p.pos++ // '\'
	if p.pos >= len(p.src) {
		return nil, 0, false, p.errorf(start, "trailing backslash")
	}
	c := p.src[p.pos]
	p.pos++

	switch c {
	case 'w':
		return wordRunes, 0, true, nil
	case 'd':
		return digitRunes, 0, true, nil
	case 's', 'S', 'W', 'D':
		return nil, 0, false, p.errorf(start, `\%c is not supported`, c)
	case 'u':
		if p.pos+4 > len(p.src) {
			return nil, 0, false, p.errorf(start, `\u needs four hex digits, e.g. \u4E00`)
		}
		digits := string(p.src[p.pos : p.pos+4])
		v, convErr := strconv.ParseUint(digits, 16, 32)
		if convErr != nil {
			return nil, 0, false, p.errorf(start, `invalid \u escape: \u%s`, digits)
		}
		p.pos += 4
		r := rune(v)
		if !utf8.ValidRune(r) {
			return nil, 0, false, p.errorf(start, `\u%s is not a valid code point`, digits)
		}
		return nil, r, false, nil
	}
	return nil, c, false, nil
}

func (p *parser) parseClass() ([]rune, error) {
	start := p.pos
	p.pos++ // '['

	if p.pos < len(p.src) && p.src[p.pos] == '^' {
		return nil, p.errorf(p.pos, "negated character classes are not supported")
	}

	seen := map[rune]bool{}
	closed := false
	for p.pos < len(p.src) {
		if p.src[p.pos] == ']' {
			p.pos++
			closed = true
			break
		}

		lo, loSet, err := p.parseClassItem()
		if err != nil {
			return nil, err
		}
		if loSet != nil { // \w or \d: a set, never a range endpoint
			for _, r := range loSet {
				seen[r] = true
			}
			continue
		}

		// Range: lo '-' hi, unless '-' is the last character of the class.
		if p.pos+1 < len(p.src) && p.src[p.pos] == '-' && p.src[p.pos+1] != ']' {
			p.pos++ // '-'
			hi, hiSet, err := p.parseClassItem()
			if err != nil {
				return nil, err
			}
			if hiSet != nil {
				return nil, p.errorf(start, "a shorthand class cannot be a range endpoint")
			}
			if hi < lo {
				return nil, p.errorf(start, "invalid range %q-%q", string(lo), string(hi))
			}
			for r := lo; r <= hi; r++ {
				if utf8.ValidRune(r) { // skip the surrogate range
					seen[r] = true
				}
			}
			continue
		}
		seen[lo] = true
	}
	if !closed {
		return nil, p.errorf(start, "unterminated character class")
	}
	if len(seen) == 0 {
		return nil, p.errorf(start, "empty character class")
	}
	return sortedRunes(seen), nil
}

// parseClassItem consumes one member of a character class: either a literal
// rune, or a shorthand class (returned as a non-nil rune set).
func (p *parser) parseClassItem() (rune, []rune, error) {
	if p.src[p.pos] != '\\' {
		c := p.src[p.pos]
		p.pos++
		return c, nil, nil
	}
	set, lit, isClass, err := p.parseEscape()
	if err != nil {
		return 0, nil, err
	}
	if isClass {
		return 0, set, nil
	}
	return lit, nil, nil
}

// parseQuantifier reads an optional {n} or {m,n} suffix into n.
func (p *parser) parseQuantifier(n *node) error {
	if p.pos >= len(p.src) || p.src[p.pos] != '{' {
		return nil
	}
	start := p.pos
	end := -1
	for i := p.pos + 1; i < len(p.src); i++ {
		if p.src[i] == '}' {
			end = i
			break
		}
	}
	if end < 0 {
		return p.errorf(start, "unterminated quantifier, expected '}'")
	}
	body := string(p.src[start+1 : end])
	p.pos = end + 1

	lo, hi, found := strings.Cut(body, ",")
	min, err := strconv.Atoi(strings.TrimSpace(lo))
	if err != nil || min < 0 {
		return p.errorf(start, "invalid quantifier {%s}", body)
	}
	max := min
	if found {
		max, err = strconv.Atoi(strings.TrimSpace(hi))
		if err != nil || max < min {
			return p.errorf(start, "invalid quantifier {%s}", body)
		}
	}
	if max > maxRepeat {
		return p.errorf(start, "quantifier {%s} exceeds the limit of %d", body, maxRepeat)
	}
	n.min, n.max = min, max
	return nil
}

func (p *parser) errorf(pos int, format string, args ...any) error {
	return fmt.Errorf("%s (at position %d)", fmt.Sprintf(format, args...), pos+1)
}

var (
	digitRunes = runeRange('0', '9')
	wordRunes  = slices.Concat(
		runeRange('0', '9'),
		runeRange('A', 'Z'),
		[]rune{'_'},
		runeRange('a', 'z'),
	)
)

func runeRange(lo, hi rune) []rune {
	out := make([]rune, 0, hi-lo+1)
	for r := lo; r <= hi; r++ {
		out = append(out, r)
	}
	return out
}

func sortedRunes(set map[rune]bool) []rune {
	out := make([]rune, 0, len(set))
	for r := range set {
		out = append(out, r)
	}
	slices.Sort(out)
	return out
}
