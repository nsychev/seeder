// Package words provides the embedded English dictionary for the <word>
// pattern token.
package words

import (
	_ "embed"
	"strings"
)

//go:embed words.txt
var raw string

// List holds every dictionary word, lowercase, in sorted order.
var List = strings.Fields(raw)
