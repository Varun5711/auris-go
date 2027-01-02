package auris

import (
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"

	"github.com/Varun5711/auris-go"
)

var (
	semester  = regexp.MustCompile(`\b(Winter|Monsoon|Summer)(?: Semester| Term)? (\d{4})\b`)
	inSection = regexp.MustCompile(`\bSection \w+`)
	nextSlot  = regexp.MustCompile(`\b(Mon|Tue|Wed|Thu|Fri|Sat|Sun)[a-z]* (\d{2}:\d{2}) ?[–-] ?(\d{2}:\d{2}) ?\((\d{1,2} [A-Z][a-z]{2,8})(?: (\d{4}))? ?[–-] ?(\d{1,2} [A-Z][a-z]{2,8}) (\d{4})\)`)
	clocks    = regexp.MustCompile(`\d{1,2}:\d{2}`)
	nextExam  = regexp.MustCompile(`^(?:[A-Z][a-z]{2,8},? )?(\d{1,2} [A-Z][a-z]{2,8} \d{4})(?:,? (\d{2}:\d{2}))?$`)
)

// ReadNextSemester reads the courses page's tab for the semester to come. Before registration it has no table, and that's
// no course, not an error.
func ReadNextSemester(r io.Reader) (campus.NextSemester, error) {
	doc, err := parse(r)
	if err != nil {
		return campus.NextSemester{}, err
	}
	var out campus.NextSemester
	for _, h := range doc.Find("h1,h2,h3,h4,h5").EachIter() {
		if m := semester.FindStringSubmatch(textOf(h)); m != nil {
			out.Session = m[1] + " " + m[2]
			break
		}
	}
	tables := tablesOf(doc, "Course", "Credits", "Section", "End")
	if len(tables) == 0 {
		// A table of courses with other columns is one that was changed, and a page of something else isn't this one.
		if len(tablesOf(doc, "Course", "Credits")) > 0 || out.Session == "" && !none.MatchString(textOf(doc.Selection)) {
			return campus.NextSemester{}, changed("no table of next semester's courses")
		}
		return out, nil
	}
	out.Courses, err = read(doc, tables[:1], "next semester's courses", enrolledOf)
	return out, err
}

func enrolledOf(_ table, r row) (campus.Enrolled, bool, error) {
	// The code, the name, and a link to the outline, each on its own.
	who := linesOf(r.cell("Course"))
	if len(who) < 2 {
		return campus.Enrolled{}, false, changed("%q isn't a course", r.text("Course"))
	}
	code, rest, ok := codeOf(who[0])
	if !ok || rest != "" {
		return campus.Enrolled{}, false, changed("%q isn't a course", r.text("Course"))
	}
	c := campus.Enrolled{Code: code, Name: who[1], Section: inSection.FindString(r.text("Section"))}
	var err error
	if c.Credits, err = amount(r.text("Credits")); err != nil {
		return c, false, err
	}
	if c.Slots, err = nextSlotsOf(c, r.cell("Section")); err != nil {
		return c, false, err
	}
	c.Exam, err = nextExamOf(c.Code, r.text("End"))
	return c, true, err
}

// nextSlotsOf is every class time in a cell. One that can't be read is an error: a class mustn't go missing.
func nextSlotsOf(c campus.Enrolled, cell *goquery.Selection) ([]campus.Slot, error) {
	text := textOf(cell)
	found := nextSlot.FindAllStringSubmatch(text, -1)
	if 2*len(found) != len(clocks.FindAllString(text, -1)) {
		return nil, changed("a class time for %s can't be read", c.Code)
	}
	var out []campus.Slot
	for _, m := range found {
		s := campus.Slot{Code: c.Code, Name: c.Name, Section: c.Section, Credits: c.Credits, Start: m[2], End: m[3]}
		for name, day := range weekdays {
			if strings.HasPrefix(name, m[1]) {
				s.Day = day
			}
		}
		to, err := dateOf(m[6] + " " + m[7])
		if err != nil {
			return nil, err
		}
		year := m[5]
		if year == "" { // it's written once when both are in it
			year = m[7]
		}
		from, err := dateOf(m[4] + " " + year)
		if err != nil {
			return nil, err
		}
		if s.From, s.To = from, to; from.After(to) || s.Start >= s.End {
			return nil, changed("a class time for %s can't be read", c.Code)
		}
		out = append(out, s)
	}
	return out, nil
}

func nextExamOf(code, text string) (time.Time, error) {
	if blank(text) || none.MatchString(text) {
		return time.Time{}, nil
	}
	m := nextExam.FindStringSubmatch(text)
	if m == nil {
		return time.Time{}, changed("the exam of %s can't be read", code)
	}
	return moment(m[1], m[2])
}
