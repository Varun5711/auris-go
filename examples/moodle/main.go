// Command moodle reads what's due from a month of Moodle's calendar.
package main

import (
	"fmt"
	"os"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/moodle"
	"github.com/Varun5711/auris-go/test/pages"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "moodle:", err)
		os.Exit(1)
	}
}

func run() error {
	f, err := pages.FS.Open("moodle-month-2026-11.json")
	if err != nil {
		return err
	}
	defer f.Close()
	due, err := moodle.ReadMonth(f)
	if err != nil {
		return err
	}
	for _, d := range due {
		if d.Kind == campus.DueInClass {
			continue // done in the room, so there's nothing to hand in
		}
		fmt.Printf("%s  %s: %s\n", campus.SpokenDate(d.Due), d.Code, d.Title)
	}
	return nil
}
