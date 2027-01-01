package auris

import (
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/Varun5711/auris-go"
)

// letter is what counts as a letter grade: A to D with or without a sign, and F, as seen on the page. Other words, "Pending" or "NA",
// aren't marks yet; nor are E, I, P, S and W, which haven't been seen for a mark and can mean many things.
var letter = regexp.MustCompile(`^(?:[A-D] ?[+\-–−]?|F)$`)

// ReadMarks reads the marks page. None out yet is empty.
func ReadMarks(r io.Reader) ([]campus.Mark, error) {
	doc, err := parse(r)
	if err != nil {
		return nil, err
	}
	return read(doc, tablesOf(doc, "Course", "Evaluation Type", "Component", "Marks", "Max Marks"), "marks", func(_ table, r row) (campus.Mark, bool, error) {
		m := campus.Mark{Type: r.text("Evaluation Type"), Component: r.text("Component")}
		var err error
		if m.Code, m.Name, err = r.course("Course"); err != nil {
			return m, false, err
		}
		written := r.text("Marks")
		switch n, err := number(written); {
		case err == nil:
			m.Scored = n
		case away(written):
			m.Scored, m.Absent = new(float64), true
		case letter.MatchString(written):
			m.Word = written
		case strings.ContainsAny(written, "0123456789"):
			return m, false, err
		}
		m.Check = checkBy(r.text("Verification Deadline"))
		m.Max, err = amount(r.text("Max Marks"))
		if m.Word != "" && err != nil {
			m.Max, err = 0, nil // it's a number on the pages seen, but nothing is worked out from it
		}
		return m, true, err
	})
}

// checkBy reads a verification deadline. The page writes "10 Nov 2026", seen on every row in December 2026; the
// other style AURIS uses, "Nov 10, 2026", is read too, and so is a time after either. Anything else, "10/11/2026"
// or two dates included, could be read wrong, so it's zero.
func checkBy(s string) time.Time {
	found := someDate.FindAllString(s, 2)
	if len(found) != 1 {
		return time.Time{}
	}
	t, err := dateOf(found[0])
	if err != nil {
		return time.Time{}
	}
	return t
}

// away is how being absent from an exam is written. It counts as 0 and won't be marked later.
func away(s string) bool {
	switch strings.ToUpper(s) {
	case "AB", "ABS", "ABSENT":
		return true
	}
	return false
}

var scored = regexp.MustCompile(`^([\d.]+) ?/ ?([\d.]+)$`)

// scoreOf reads "35.5/40". A total without a slash is out of 100.
func scoreOf(s string) (*campus.Score, error) {
	if blank(s) || strings.HasPrefix(s, "-") {
		return nil, nil
	}
	if most, ok := strings.CutPrefix(s, "AB"); ok {
		m, err := number(strings.Trim(most, " /"))
		if err != nil || m == nil {
			return &campus.Score{}, err
		}
		return &campus.Score{Max: *m}, nil
	}
	got, most := s, "100"
	if m := scored.FindStringSubmatch(s); m != nil {
		got, most = m[1], m[2]
	}
	g, err := amount(got)
	if err != nil {
		return nil, err
	}
	m, err := amount(most)
	return &campus.Score{Got: g, Max: m}, err
}

// ReadGrades reads the grades page. None out yet is empty.
func ReadGrades(r io.Reader) ([]campus.Grade, error) {
	doc, err := parse(r)
	if err != nil {
		return nil, err
	}
	return read(doc, tablesOf(doc, "Course", "Credits", "End Semester", "Final Grade", "Grade Points"), "grades", func(_ table, r row) (campus.Grade, bool, error) {
		g := campus.Grade{Interim: gradeOf(r.text("Interim Grade")), Drop: dropOf(r.text("Grade Drop")), Final: gradeOf(r.text("Final Grade"))}
		var err error
		if g.Code, g.Name, err = r.course("Course"); err != nil {
			return g, false, err
		}
		if g.Credits, err = amount(r.text("Credits")); err != nil {
			return g, false, err
		}
		for name, to := range map[string]**campus.Score{"End Semester": &g.EndSem, "Mid Semester": &g.MidSem, "Other Components": &g.Other, "Total Combined": &g.Total} {
			if *to, err = scoreOf(r.text(name)); err != nil {
				return g, false, err
			}
		}
		if g.Attendance, err = number(r.text("Attendance")); err != nil {
			return g, false, err
		}
		g.Points, err = pointsOf(g.Final, r.text("Grade Points"))
		return g, true, err
	})
}

// pointsOf is what a grade is worth in the averages, on the grades page and the transcript: only a letter is worth
// points. AURIS writes 0.00 for the rest, a pass or a course that isn't graded, and leaves them out of its own
// CGPA. A letter with 0.00 has no points yet, unless it's an F.
func pointsOf(grade, written string) (*float64, error) {
	p, err := number(written)
	if err != nil || p == nil || !letter.MatchString(grade) || *p == 0 && grade != "F" {
		return nil, err
	}
	return p, nil
}

// gradeOf is a grade as the transcript writes it: a letter, or "P" or "S" for a pass. Any other word is not graded yet.
// "Pending" and "Awaited" are; "I" is incomplete, so it will be; "W" can be withdrawn or withheld, and a word
// that's new can be anything, so neither is taken for a result.
func gradeOf(s string) string {
	if letter.MatchString(s) || passed(s) {
		return s
	}
	return ""
}

// passed is a grade that's never worth points: its credits count towards the degree alone.
func passed(grade string) bool {
	return grade == "P" || grade == "S" || strings.EqualFold(grade, "Pass")
}

var above0 = regexp.MustCompile(`^(\d+(?:\.\d+)?)\b`)

// dropOf is a drop above 0. AURIS writes "0" for none, and "N/A" when there's nothing to say.
func dropOf(s string) string {
	m := above0.FindStringSubmatch(s)
	if m == nil || strings.Trim(m[1], "0.") == "" {
		return ""
	}
	return s
}
