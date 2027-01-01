package auris

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/Varun5711/auris-go"
)

var (
	examTime     = regexp.MustCompile(`^(\d{1,2}):(\d{2})(?::\d{2})? ?([AP]M)?(?: ?[–-] ?(\d{1,2}):\d{2}(?::\d{2})? ?([AP]M)?)?$`)
	examSections = regexp.MustCompile(`^(End|Mid) Semester Exams`)
)

// startOf is when a sitting starts, "14:00". In "02:00 - 05:00 PM" the start is after noon too; in
// "11:00 - 01:00 PM" it isn't.
func startOf(s string) (string, bool) {
	m := examTime.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	h, half := atoi(m[1]), m[3]
	if half == "" && m[5] != "" {
		half = m[5]
		if h%12 > atoi(m[4])%12 {
			half = map[string]string{"PM": "AM", "AM": "PM"}[m[5]]
		}
	}
	if half != "" {
		h %= 12
	}
	if half == "PM" {
		h += 12
	}
	return fmt.Sprintf("%02d:%s", h, m[2]), h < 24
}

// ReadExams reads the exam schedule, soonest first. An exam without a date yet is left out.
func ReadExams(r io.Reader) ([]campus.Exam, error) {
	doc, err := parse(r)
	if err != nil {
		return nil, err
	}
	tables := tablesOf(doc, "Course", "Date", "Time", "Venue")
	if err := known(doc, examSections, tables); err != nil {
		return nil, err
	}
	out, err := read(doc, tables, "exams", func(t table, r row) (campus.Exam, bool, error) {
		e := campus.Exam{Kind: "End semester", Venue: r.text("Venue")}
		switch {
		case strings.HasPrefix(t.heading, "Mid"):
			e.Kind = "Mid semester"
		case !strings.HasPrefix(t.heading, "End"):
			return e, false, changed("exams under %q", t.heading)
		}
		if blank(e.Venue) {
			e.Venue = ""
		}
		if blank(r.text("Date")) {
			return e, false, nil
		}
		var err error
		if e.Code, _, err = r.course("Course"); err != nil {
			return e, false, err
		}
		clock := ""
		if s := r.text("Time"); !blank(s) {
			var ok bool
			if clock, ok = startOf(s); !ok {
				return e, false, changed("%q isn't a time", s)
			}
		}
		e.At, err = moment(r.text("Date"), clock)
		return e, true, err
	})
	slices.SortStableFunc(out, func(a, b campus.Exam) int { return a.At.Compare(b.At) })
	return out, err
}
