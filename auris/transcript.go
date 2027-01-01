package auris

import (
	"cmp"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/Varun5711/auris-go"
)

var (
	gpaOf        = regexp.MustCompile(`(\d+\.\d+) ?/ ?(\d+(?:\.\d+)?)`)
	totalCredits = regexp.MustCompile(`Total Credits\D{0,20}(\d+(?:\.\d+)?)`)
	semesterName = regexp.MustCompile(`^(\w+)(?: Semester)?,? (\d{4})`)
	terms        = map[string]int{"Winter": 1, "Spring": 2, "Summer": 3, "Monsoon": 4}
)

// ReadTranscript reads the transcript.
func ReadTranscript(r io.Reader) (campus.Transcript, error) {
	doc, err := parse(r)
	if err != nil {
		return campus.Transcript{}, err
	}
	tables := tablesOf(doc, "Course Code", "Credits", "Grade", "Grade Points")
	text := textOf(doc.Selection)
	if empty(doc) {
		return campus.Transcript{}, nil
	}
	g, c := gpaOf.FindStringSubmatch(text), totalCredits.FindStringSubmatch(text)
	if g == nil || c == nil || len(tables) == 0 {
		return campus.Transcript{}, changed("no GPA, credits or semesters on the transcript")
	}
	var out campus.Transcript
	for to, s := range map[*float64]string{&out.CGPA: g[1], &out.Scale: g[2], &out.Credits: c[1]} {
		if *to, err = amount(s); err != nil {
			return campus.Transcript{}, err
		}
	}
	for _, t := range tables {
		s, err := semesterOf(t)
		if err != nil {
			return campus.Transcript{}, err
		}
		out.Semesters = append(out.Semesters, s)
	}
	slices.SortStableFunc(out.Semesters, func(a, b campus.Semester) int { return byTerm(a.Name, b.Name) })
	return out, nil
}

// byTerm orders "Winter 2026" before "Monsoon 2026".
func byTerm(a, b string) int {
	at, ay, _ := strings.Cut(a, " ")
	bt, by, _ := strings.Cut(b, " ")
	return cmp.Or(cmp.Compare(ay, by), cmp.Compare(terms[at], terms[bt]))
}

func semesterOf(t table) (campus.Semester, error) {
	m := semesterName.FindStringSubmatch(t.heading)
	if m == nil {
		return campus.Semester{}, changed("%q isn't a semester", t.heading)
	}
	s := campus.Semester{Name: m[1] + " " + m[2]}
	rows, err := t.rows()
	if err != nil {
		return campus.Semester{}, err
	}
	for _, r := range rows {
		c := campus.Result{Name: r.text("Course Title"), Grade: r.text("Grade")}
		if c.Code, _, err = r.course("Course Code"); err != nil {
			return campus.Semester{}, err
		}
		if c.Credits, err = amount(r.text("Credits")); err != nil {
			return campus.Semester{}, err
		}
		if c.Points, err = pointsOf(c.Grade, r.text("Grade Points")); err != nil {
			return campus.Semester{}, err
		}
		s.Results = append(s.Results, c)
	}
	found := 0
	for _, tr := range t.at.ChildrenFiltered("tfoot").ChildrenFiltered("tr").EachIter() {
		words := linesOf(tr) // "Semester Totals", "21.5", "SGPA", "3.12"
		for label, to := range map[string]*float64{"SGPA": &s.SGPA, "CGPA": &s.CGPA} {
			if i := slices.Index(words, label); i >= 0 && i < len(words)-1 {
				if *to, err = amount(words[i+1]); err != nil {
					return campus.Semester{}, err
				}
				found++
			}
		}
	}
	if found != 2 {
		return campus.Semester{}, changed("%s has no SGPA and CGPA", s.Name)
	}
	return s, nil
}
