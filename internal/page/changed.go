package page

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// changed is a page that couldn't be read, told twice: in full, and with nothing the page says.
type changed struct {
	error
	shape string
}

func (c *changed) Unwrap() error { return c.error }

// Shape is the error with what it quotes from the page masked: `"##.#*" isn't a number`. It's for a file that
// can be sent to someone.
func (c *changed) Shape() string { return c.shape }

var verb = regexp.MustCompile(`%[a-z]`)

// Changed is an error of a kind, a package's ErrChanged. Everything that isn't in format counts as the page's own.
func Changed(kind error, format string, args ...any) error {
	masked := make([]any, len(args))
	for i, a := range args {
		masked[i] = mask(fmt.Sprint(a))
	}
	return &changed{
		fmt.Errorf("%w: "+format, append([]any{kind}, args...)...),
		fmt.Sprintf(verb.ReplaceAllString(format, "%q"), masked...),
	}
}

const most = 40 // characters of a mask

// mask keeps what kind of characters a text has, and none of its letters or numbers.
func mask(s string) string {
	n := 0
	return strings.Map(func(r rune) rune {
		switch n++; {
		case n > most:
			return -1
		case unicode.IsUpper(r):
			return 'X'
		case unicode.IsLetter(r):
			return 'x'
		case unicode.IsNumber(r):
			return '#'
		case r > unicode.MaxASCII:
			return '?'
		}
		return r
	}, s)
}
