package moodle_test

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Varun5711/auris-go/moodle"
)

func fixture[T any](t *testing.T, name string, read func(io.Reader) (T, error)) T {
	t.Helper()
	f, err := os.Open("../pages/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	v, err := read(f)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return v
}

// The id is the course's, not the student's own, which is in the same link.
func TestReadReports(t *testing.T) {
	got := fixture(t, "moodle-reports.html", moodle.ReadReports)
	if want := (moodle.Course{ID: "801", Name: "CSE407 Section 1 Monsoon 2026", Code: "CSE407"}); len(got) != 7 || got[0] != want {
		t.Errorf("%d courses, first %+v; want 7 and %+v", len(got), got[0], want)
	}
	if c := got[4]; c.ID != "807" || c.Code != "ENR215" {
		t.Errorf("fifth = %+v", c)
	}
}

func TestReadReport(t *testing.T) {
	got := fixture(t, "moodle-report-801.html", moodle.ReadReport)
	if len(got) != 5 {
		t.Fatalf("%d items, want 5: no category", len(got))
	}
	if i := got[0]; i.Kind != "Quiz" || i.Name != "Quiz 1" || *i.Scored != 15 || *i.Max != 20 || *i.Weight != 5 || *i.Percent != 75 || *i.Share != 3.75 || i.Feedback != "" {
		t.Errorf("Quiz 1 = %+v", i)
	}
	if i := got[1]; i.Scored != nil || i.Percent != nil || i.Share != nil || i.Word != "" || *i.Max != 20 {
		t.Errorf("Quiz 2 = %+v, want it not graded: not a 0", i)
	}
	if want := "Clean locking. Free the buffer in read_block before you return."; got[2].Feedback != want {
		t.Errorf("feedback = %q, want %q", got[2].Feedback, want)
	}
	if i := got[4]; !i.Total || i.Name != "Course total" || *i.Scored != 16.35 {
		t.Errorf("total = %+v", i)
	}
	if i := fixture(t, "moodle-report-805.html", moodle.ReadReport)[1]; i.Word != "Good" || i.Scored != nil || i.Max != nil {
		t.Errorf("a word for a grade = %+v", i)
	}
}

// report is a grade page with one item: these cells after its name.
func report(cols, cells string) string {
	return "<main><table><thead><tr><th>Grade item</th><th>" + strings.ReplaceAll(cols, "|", "</th><th>") + "</th></tr></thead><tbody><tr><th>Essay</th><td>" +
		strings.ReplaceAll(cells, "|", "</td><td>") + "</td></tr></tbody></table></main>"
}

// Feedback is words alone, whatever was typed or pasted into it.
func TestFeedbackIsText(t *testing.T) {
	for written, want := range map[string]string{
		`Good<b>!</b> <a href="javascript:alert(1)">Read this</a>`:        "Good! Read this",
		`<p>One</p><ul><li>two</li><li>three</li></ul>four<br>five`:       "One two three four five",
		`Fine<script>steal()</script><style>p{}</style><img onerror="x">`: "Fine",
		`<noscript><b>hidden</b></noscript><iframe>frame</iframe>Seen`:    "Seen",
		`Use &lt;stdio.h&gt;`:           "Use <stdio.h>",
		"safe\u202Eexe.txt\u0007\u2069": "safeexe.txt",
		"ક્\u200Dષ":                     "ક્\u200Dષ",
		`-`:                             "",
		`&nbsp;`:                        "",
	} {
		got, err := moodle.ReadReport(strings.NewReader(report("Grade|Feedback", "7.00|"+written)))
		if err != nil || got[0].Feedback != want {
			t.Errorf("%q = %q, %v; want %q", written, got[0].Feedback, err, want)
		}
	}
	for _, long := range []string{strings.Repeat("word ", 400), strings.Repeat("ક", 2_000)} {
		got, err := moodle.ReadReport(strings.NewReader(report("Grade|Feedback", "7.00|"+long)))
		if err != nil {
			t.Fatal(err)
		}
		if f := got[0].Feedback; utf8.RuneCountInString(f) > 500 || !utf8.ValidString(f) || !strings.HasSuffix(f, "…") || strings.HasSuffix(f, " …") {
			t.Errorf("long feedback came to %d characters: %q", utf8.RuneCountInString(f), f)
		}
	}
}

func TestReadReportGrades(t *testing.T) {
	for written, want := range map[string]struct {
		scored float64
		word   string
	}{"0.00": {}, "17.50 (A-)": {scored: 17.5}, "85.00 %": {word: "85.00 %"}, "Very good": {word: "Very good"}} {
		got, err := moodle.ReadReport(strings.NewReader(report("Grade", written)))
		if err != nil {
			t.Fatal(err)
		}
		if i := got[0]; i.Word != want.word || want.word == "" && (i.Scored == nil || *i.Scored != want.scored) {
			t.Errorf("%q = %v, %q", written, i.Scored, i.Word)
		}
	}
}

// Anything but the page is ErrChanged, and so is a row that doesn't fit. A category is neither.
func TestGradePagesRefused(t *testing.T) {
	short := "<main><table><thead><tr><th>Grade item</th><th>Range</th><th>Grade</th></tr></thead><tbody><tr><th>Essay</th><td>7</td></tr></tbody></table></main>"
	for name, page := range map[string]string{
		"empty": "", "signed out": `<main><h1>Log in</h1></main>`, "other table": `<main><table><thead><tr><th>Name</th></tr></thead></table></main>`, "short row": short,
	} {
		if got, err := moodle.ReadReport(strings.NewReader(page)); !errors.Is(err, moodle.ErrChanged) {
			t.Errorf("report, %s: %+v, %v; want ErrChanged", name, got, err)
		}
		if got, err := moodle.ReadReports(strings.NewReader(page)); !errors.Is(err, moodle.ErrChanged) {
			t.Errorf("reports, %s: %+v, %v; want ErrChanged", name, got, err)
		}
	}
	const overview = `<main><table><thead><tr><th>Course name</th><th>Grade</th></tr></thead><tbody><tr><td><a href="/course/user.php?user=4021">CSE407</a></td><td>-</td></tr></tbody></table></main>`
	if got, err := moodle.ReadReports(strings.NewReader(overview)); !errors.Is(err, moodle.ErrChanged) {
		t.Errorf("a course with only the student's id = %+v, %v", got, err)
	}
	const none = `<main><table><thead><tr><th>Grade item</th><th>Grade</th></tr></thead><tbody><tr><td></td><th>Labs</th></tr><tr><td></td><td></td></tr></tbody></table></main>`
	if got, err := moodle.ReadReport(strings.NewReader(none)); err != nil || len(got) != 0 {
		t.Errorf("a category alone = %+v, %v; want nothing", got, err)
	}
}

// cleaned is a page with its markup taken out: cells of plain text, where a new line on Moodle's page is a "\n".
const cleaned = `<main><table><thead><tr><th colspan="2">Grade item</th><th>Calculated weight</th><th>Grade</th><th>Range</th><th>Percentage</th><th>Feedback</th><th>Contribution to course total</th></tr></thead><tbody>
<tr><td rowspan="5"></td><th colspan="7">CSE407 Section 1 Monsoon 2026</th></tr>
<tr><th>Quiz
Quiz 1</th><td>5.00 %</td><td>15.00</td><td>0–20</td><td>75.00 %</td><td></td><td>3.75 %</td></tr>
<tr><th>Assignment
Lab 1</th><td>15.00 %</td><td>42.00
Grade analysis</td><td>0–50</td><td>84.00 %</td><td>Clean locking.
Use &lt;stdio.h&gt; next time.</td><td>12.60 %</td></tr>
<tr><th>Viva</th><td>10.00 %</td><td>-</td><td>0–10</td><td>-</td><td></td><td>-</td></tr>
<tr><th>Aggregation
Course total
Weighted mean of grades.</th><td>-</td><td>16.35</td><td>0–100</td><td>16.35 %</td><td></td><td>-</td></tr>
</tbody></table></main>`

func TestReadReportAsTheExtensionSendsIt(t *testing.T) {
	got, err := moodle.ReadReport(strings.NewReader(cleaned))
	if err != nil || len(got) != 4 {
		t.Fatalf("%d items, %v; want 4", len(got), err)
	}
	if i := got[0]; i.Kind != "Quiz" || i.Name != "Quiz 1" || *i.Scored != 15 || *i.Max != 20 || *i.Share != 3.75 {
		t.Errorf("Quiz 1 = %+v", i)
	}
	if i := got[1]; i.Kind != "Assignment" || i.Name != "Lab 1" || i.Scored == nil || *i.Scored != 42 || i.Word != "" || i.Feedback != "Clean locking. Use <stdio.h> next time." {
		t.Errorf("Lab 1 = %+v", i)
	}
	if i := got[2]; i.Kind != "" || i.Name != "Viva" || i.Scored != nil {
		t.Errorf("Viva = %+v", i)
	}
	if i := got[3]; !i.Total || i.Name != "Course total" {
		t.Errorf("total = %+v", i)
	}
	const overview = `<main><table><thead><tr><th>Course name</th><th>Grade</th></tr></thead><tbody><tr><td><a href="/grade/report/user/index.php?id=801">CSE407 Section 1 Monsoon 2026</a></td><td>-</td></tr></tbody></table></main>`
	if c, err := moodle.ReadReports(strings.NewReader(overview)); err != nil || len(c) != 1 || c[0].ID != "801" || c[0].Code != "CSE407" {
		t.Errorf("overview = %+v, %v", c, err)
	}
}

// The layout of the university's own report, seen on 29 December 2026: a category over every column, a row that
// only indents, one without cells, and grades left blank. Everything written in it is invented.
func TestReadReportAsTheUniversityHasIt(t *testing.T) {
	row := func(cells ...string) string { return "<tr><th>" + strings.Join(cells, "</th><td>") + "</td></tr>" }
	page := `<main><table><thead><tr><th colspan="2">Grade item</th><th>Calculated weight</th><th>Grade</th><th>Range</th><th>Percentage</th><th>Feedback</th><th>Contribution to course total</th></tr></thead><tbody>` +
		`<tr><th colspan="8">XYZ101 An Invented Course Section 1 Monsoon 2026</th></tr><tr><td rowspan="24"></td></tr>` +
		row("Assignment\nL1 Warm Up", "5.00 %", "18.50", "0–20", "92.50 %", "", "4.63 %") + "<tr></tr>" +
		row("Assignment\nL2 Hidden", "-", "", "–", "", "", "-") +
		row("Assignment\nL3 Not Yet", "-\n( Empty )", "-", "0–20", "-", "", "-") +
		row("Aggregation\nCourse total", "-", "81.25", "0–100", "81.25 %", "", "-") + `</tbody></table></main>`
	got, err := moodle.ReadReport(strings.NewReader(page))
	if err != nil || len(got) != 4 {
		t.Fatalf("ReadReport = %+v, %v, want 4 items", got, err)
	}
	if g := got[0]; g.Kind != "Assignment" || g.Name != "L1 Warm Up" || g.Scored == nil || *g.Scored != 18.5 || g.Max == nil || *g.Max != 20 || g.Weight == nil || *g.Weight != 5 {
		t.Errorf("first = %+v", g)
	}
	for _, g := range got[1:3] {
		if g.Scored != nil || g.Word != "" || g.Total {
			t.Errorf("%s has a grade: %+v", g.Name, g)
		}
	}
	if g := got[3]; !g.Total || g.Name != "Course total" || g.Scored == nil || *g.Scored != 81.25 {
		t.Errorf("total = %+v", g)
	}
}
