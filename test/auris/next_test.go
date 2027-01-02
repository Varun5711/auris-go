package auris_test

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/auris"
)

func TestReadNextSemester(t *testing.T) {
	f, err := os.Open("../pages/auris-next.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, err := auris.ReadNextSemester(f)
	if err != nil {
		t.Fatal(err)
	}
	if got.Session != "Winter 2027" || len(got.Courses) != 6 {
		t.Fatalf("session %q with %d courses", got.Session, len(got.Courses))
	}
	c := got.Courses[0]
	if c.Code != "CSE424" || c.Name != "Compilers" || c.Section != "Section 2" || c.Credits != 4 || len(c.Slots) != 3 || !c.Exam.Equal(time.Date(2027, 5, 4, 14, 0, 0, 0, campus.India)) {
		t.Errorf("first = %+v", c)
	}
	if s := c.Slots[2]; s.Day != time.Thursday || s.Start != "08:00" || s.End != "10:00" || !s.From.Equal(time.Date(2027, 1, 6, 0, 0, 0, 0, campus.India)) || !s.To.Equal(time.Date(2027, 4, 18, 0, 0, 0, 0, campus.India)) {
		t.Errorf("slot = %+v", s)
	}
	if c := got.Courses[5]; len(c.Slots) != 0 || !c.Exam.IsZero() || c.Credits != 1.5 {
		t.Errorf("without a time = %+v", c)
	}
}

func nextPage(times, exam string) string {
	return `<main><h2>Winter Semester 2027</h2><table><thead><tr><th>Course</th><th>Credits</th><th>Section and class times</th><th>End-semester exam</th></tr></thead>
<tbody><tr><td><div>CSE424</div><div>Compilers</div><a>View outline</a></td><td>4</td><td>` + times + `</td><td>` + exam + `</td></tr></tbody></table></main>`
}

// Before registration there's nothing, and that's no error. What can't be read is one: no class goes missing.
func TestReadNextSemesterHonestly(t *testing.T) {
	read := func(s string) (campus.NextSemester, error) { return auris.ReadNextSemester(strings.NewReader(s)) }
	if got, err := read(`<main><h2>Winter Semester 2027</h2><h3>Registered Courses</h3></main>`); err != nil || len(got.Courses) != 0 || got.Session != "Winter 2027" {
		t.Errorf("before registration = %+v, %v", got, err)
	}
	fine := "Section 1 Mon 08:00–09:30 (6 Jan – 18 Apr 2027)"
	if got, err := read(nextPage("Section 1 Mon 08:00–09:30 (21 Dec 2026 – 18 Apr 2027)", "4 May 2027")); err != nil || got.Courses[0].Slots[0].From.Year() != 2026 || got.Courses[0].Exam.Hour() != 0 {
		t.Errorf("over New Year = %+v, %v", got, err)
	}
	for name, page := range map[string]string{
		"another page":        `<main><h1>Dashboard</h1><p>Hello</p></main>`,
		"other columns":       `<main><h2>Winter Semester 2027</h2><table><thead><tr><th>Course</th><th>Credits</th><th>When</th></tr></thead><tbody></tbody></table></main>`,
		"a time without days": nextPage("Section 1 08:00–09:30", "-"),
		"one of two unread":   nextPage(fine+" Tuesday at 10:00", "-"),
		"backwards":           nextPage("Section 1 Mon 09:30–08:00 (6 Jan – 18 Apr 2027)", "-"),
		"no name":             strings.Replace(nextPage(fine, "-"), "<div>Compilers</div><a>View outline</a>", "", 1),
		"an odd exam":         nextPage(fine, "sometime in May"),
	} {
		if got, err := read(page); !errors.Is(err, auris.ErrChanged) {
			t.Errorf("%s = %+v, %v; want ErrChanged", name, got, err)
		}
	}
}
