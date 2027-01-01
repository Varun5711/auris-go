# auris-go

`auris-go` is a small Go library for AURIS and Moodle, the student portals of Ahmedabad University. It reads a page into plain Go values, and does the sums every student does in their head: can I skip this class, and what do I need in the finals?

It's made by a student, not by Ahmedabad University.

> **Status:** new, and read for now against one student's pages. Names can still change before version 1.0.

## Inspiration
AURIS has everything about a semester: attendance, timetable, marks, grades. What it leaves to you is the arithmetic. It says 78.4%. Whether that means you can sleep through Thursday, you work out yourself.

I wrote this for an app of my own, Aurizen, and took it out so that others can build on it too. The idea of giving a student portal a proper library comes from [go-amizone](https://github.com/go-amizone/go-amizone), which does it for Amity University.

**But why not scrape the page yourself, then?** You can. The pages are the hard part, though: a "Pending" that isn't a grade, a pass that gives credits and no grade points, an exam "AB" that is a zero and not a mark to wait for, counts that don't add up. Those are handled here and have tests, so you don't meet them at the end of a semester.

## What it doesn't do
It doesn't sign in, ask for a password or make a request. You give it a page you already have, and you get Go values back. A page it can't read is an error, never a guess: `auris.ErrChanged` or `moodle.ErrChanged`.

## Completeness
Far from complete, but in use: it's what Aurizen runs on.

| | There | Not there |
|---|---|---|
| **AURIS** (`auris`) | Courses, attendance and each class of it, timetable with cancelled classes and exam weeks, exams, marks, grades, transcript, course outline, degree requirements, course directory | Registration, leave, fees, events and the rest of the menu |
| **Moodle** (`moodle`) | What's due in a month, your courses' grade pages with feedback | Course content, submissions, forums, messages |
| **Attendance** (`attendance`) | Skips left, what missing some classes does, long weekends, free time | A professor's own rules |
| **Grades** (`gpa`) | What the finals need, a CGPA target, the semesters ahead, patterns in the past ones | The real cutoffs: the university doesn't publish them, so they're guesses until you put in your own |
| **Study** (`study`) | Study time spread over your free hours before exams | |

The values they share are in the root package, `campus`. The last three import neither reader, so they work on numbers from anywhere. Rules such as how long a degree is are from the student handbook of 2026-27.

## Installation
```bash
go get github.com/Varun5711/auris-go
```

## Usage
```go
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
```

This is [`examples/quickstart`](examples/quickstart/main.go), and it runs as it is:
```bash
go run ./examples/quickstart
```
There's a longer one for each package beside it. Some things to know:
- **Give it the page's `<main>` element**, as your own browser has it once you're signed in. For Moodle's calendar that's the JSON its month view loads.
- **Nothing looks at the clock.** What needs the time takes it, and dates are India's: `campus.India`.
- **A nil pointer is a number nobody knows yet.** It's never written as 0.

## Contributing
Issues and pull requests are welcome, above all when a page reads wrong. Another programme, batch or school may well have pages that look different from the ones this was written against.

**Never send a real student's page, your own included.** An error that is `ErrChanged` has a `Shape() string` too, which `errors.As` finds: what went wrong, with the page's own words masked. Send that. For a test, add the case to the invented student in `test/pages`, whose pages `go generate ./test/pages` writes.

Tests live in `test/`, never beside the code, and `go test ./...` runs them all.

## Licence
[MIT](LICENSE).

---
Made by a student of Ahmedabad University. The university has nothing to do with it, and neither do the makers of AURIS or Moodle.
