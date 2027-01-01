// Command auris reads an AURIS page: the transcript, and then a page that isn't one.
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Varun5711/auris-go/auris"
	"github.com/Varun5711/auris-go/test/pages"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "auris:", err)
		os.Exit(1)
	}
}

func run() error {
	f, err := pages.FS.Open("auris-transcript.html") // yours is the page's main element, saved by you
	if err != nil {
		return err
	}
	defer f.Close()
	t, err := auris.ReadTranscript(f)
	if err != nil {
		return err
	}
	for _, s := range t.Semesters {
		fmt.Printf("%s: SGPA %.2f, %d courses\n", s.Name, s.SGPA, len(s.Results))
	}
	fmt.Printf("CGPA %.2f over %g credits\n", t.CGPA, t.Credits)

	// What can't be read is an error, never an empty answer.
	_, err = auris.ReadTranscript(strings.NewReader("<main><h2>Sign in</h2></main>"))
	fmt.Println("a sign-in page:", errors.Is(err, auris.ErrChanged))
	return nil
}
