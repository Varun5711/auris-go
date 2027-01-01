// Command quickstart says how many classes can still be skipped in each course.
package main

import (
	"fmt"
	"log"

	"github.com/Varun5711/auris-go/attendance"
	"github.com/Varun5711/auris-go/auris"
	"github.com/Varun5711/auris-go/test/pages"
)

func main() {
	page, err := pages.FS.Open("auris-attendance.html") // an invented student's; os.Open your own
	if err != nil {
		log.Fatal(err)
	}
	courses, err := auris.ReadAttendance(page)
	if err != nil {
		log.Fatal(err) // the page has changed, or it's another one
	}
	for _, c := range courses {
		s := attendance.Stand(c, 12, attendance.Rule{Required: 75}) // with 12 classes still to come
		fmt.Printf("%s: %d skips left\n", s.Code, s.Left)
	}
}
