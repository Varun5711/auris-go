package page_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Varun5711/auris-go/internal/page"
)

// The whole error is for the developer; its shape says what went wrong and nothing that the page did.
func TestShape(t *testing.T) {
	kind := errors.New("changed")
	err := fmt.Errorf("%w, in marks", page.Changed(kind, "%q isn't a number in %s, row %d", "Asha: 82.5 ★", "CSE407", 7))
	if want := `changed: "Asha: 82.5 ★" isn't a number in CSE407, row 7, in marks`; !errors.Is(err, kind) || err.Error() != want {
		t.Errorf("error = %v, want %s", err, want)
	}
	var c interface{ Shape() string }
	if !errors.As(err, &c) || c.Shape() != `"Xxxx: ##.# ?" isn't a number in "XXX###", row "#"` {
		t.Errorf("shape = %v", c)
	}
}
