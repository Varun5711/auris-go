package gpa_test

import (
	"io"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/auris"
	"github.com/Varun5711/auris-go/gpa"
	"github.com/Varun5711/auris-go/moodle"
)

// usual is the university's grades, with the usual guess at the total for each.
var usual = gpa.Cutoffs(campus.Transcript{Scale: 4})

// down2 is a CGPA as it's shown: rounded down to two places, without 3.3 coming out as 3.29.
func down2(v float64) float64 { return math.Floor(v*100+1e-6) / 100 }

func fixture[T any](t *testing.T, name string, read func(io.Reader) (T, error)) T {
	t.Helper()
	return page(t, "auris-"+name, read)
}

func moodleReport(t *testing.T, id string) []campus.GradeItem {
	t.Helper()
	return page(t, "moodle-report-"+id, moodle.ReadReport)
}

func page[T any](t *testing.T, name string, read func(io.Reader) (T, error)) T {
	t.Helper()
	f, err := os.Open("../pages/" + name + ".html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	v, err := read(f)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// semester is the invented student's courses this semester.
func semester(t *testing.T) (campus.Transcript, []gpa.Course) {
	t.Helper()
	tr := fixture(t, "transcript", auris.ReadTranscript)
	marks := fixture(t, "marks", auris.ReadMarks)
	var out []gpa.Course
	for _, c := range fixture(t, "courses", auris.ReadCourses) {
		mine := slices.DeleteFunc(slices.Clone(marks), func(m campus.Mark) bool { return m.Code != c.Code })
		parts, _ := gpa.Parts(fixture(t, "outline-"+c.CourseID, auris.ReadOutline), mine)
		out = append(out, gpa.Course{Code: c.Code, Credits: c.Credits, Parts: parts, Cutoffs: gpa.Cutoffs(tr)})
	}
	return tr, out
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.005 }

// Marks land on the outline's parts although the two pages name the exam differently.
func TestNeedFromPages(t *testing.T) {
	_, courses := semester(t)
	f := gpa.Need(courses[0])
	// Mid 17.5 of 25, Quiz 1 14/20 of 5, labs 42/50 of 15.
	if !near(f.Earned, 33.6) || f.Counted != 45 || f.Weight != 40 || f.Pending != 55 {
		t.Errorf("CSE407 = %+v, want 33.6 earned of 45, finals 40, pending 55", f)
	}
	if a := f.Rows[0]; a.Grade != "A" || !near(a.Needed, (85-33.6)/55*100) || a.Odds != gpa.Miracle {
		t.Errorf("A = %+v", a)
	}
}

func TestNeed(t *testing.T) {
	cutoffs := []gpa.Cutoff{{Grade: "A", Points: 4, Min: 85}, {Grade: "B", Points: 3, Min: 70}, {Grade: "C", Points: 2, Min: 55}, {Grade: "D", Points: 1, Min: 40}}
	f := gpa.Need(gpa.Course{Parts: []gpa.Part{{Weight: 60, Scored: new(42.0), Max: 60}, {Weight: 40, Final: true}}, Cutoffs: cutoffs})
	for i, want := range []struct {
		needed float64
		odds   gpa.Odds
	}{{107.5, gpa.Impossible}, {70, gpa.Doable}, {32.5, gpa.Easy}, {0, gpa.Done}} {
		if r := f.Rows[i]; !near(r.Needed, want.needed) || r.Odds != want.odds {
			t.Errorf("%s needs %.1f, %s; want %.1f, %s", r.Grade, r.Needed, r.Odds, want.needed, want.odds)
		}
	}
	over := gpa.Need(gpa.Course{Parts: []gpa.Part{{Weight: 100, Scored: new(72.0), Max: 100}}, Cutoffs: cutoffs})
	if over.Rows[0].Odds != gpa.Impossible || over.Rows[1].Odds != gpa.Done {
		t.Errorf("with nothing pending = %+v, want A gone and B safe", over.Rows)
	}
}

func TestPartsWithoutAMatch(t *testing.T) {
	o := campus.Outline{Parts: []campus.Part{{Component: "End Semester Examination", Weight: 50}, {Component: "Other Components", Name: "Quizzes", Weight: 20}, {Component: "Other Components", Name: "Final Prototype", Weight: 30}}}
	parts, sure := gpa.Parts(o, []campus.Mark{{Component: "Quiz 1", Scored: new(8.0), Max: 10}, {Component: "Quiz 2", Scored: new(5.0), Max: 10}})
	if sure || *parts[1].Scored != 13 || parts[1].Max != 20 {
		t.Errorf("quizzes = %+v, sure %v; want 13 of 20, not sure", parts[1], sure)
	}
	if !parts[0].Final || parts[2].Final {
		t.Error("only the end-semester exam is the final, not the prototype")
	}
	if _, sure := gpa.Parts(o, []campus.Mark{{Component: "Viva", Scored: new(8.0), Max: 10}}); sure {
		t.Error("a mark without a part is sure")
	}
	if parts, sure := gpa.Parts(campus.Outline{}, []campus.Mark{{Component: "Quiz 1", Scored: new(8.0), Max: 10}}); sure || len(parts) != 1 || parts[0].Weight != 0 {
		t.Errorf("without an outline = %+v, %v", parts, sure)
	}
}

// CGPA 2.8 after 60 credits, 22 now, and 3.0 to reach.
func TestChase(t *testing.T) {
	tr := campus.Transcript{CGPA: 2.8, Scale: 4, Credits: 60}
	courses := []gpa.Course{{Code: "A", Credits: 12, Cutoffs: usual}, {Code: "B", Credits: 10, Cutoffs: usual}}
	c := gpa.NewChase(tr, 3, courses)
	if !near(c.NeededNow, 3.545) || !near(c.NeededInTwo, 3.273) || c.Best != 3.12 || c.Odds != gpa.Hard {
		t.Errorf("chase = %+v, want 3.55 now, 3.27 over two, 3.12 at best, hard", c)
	}
	sum := 0.0
	for _, s := range c.Split {
		i := slices.IndexFunc(usual, func(k gpa.Cutoff) bool { return k.Grade == s.Grade })
		sum += usual[i].Points * s.Credits
	}
	if sum < c.NeededNow*22-1e-9 {
		t.Errorf("split %+v comes to %.2f, under the %.2f needed", c.Split, sum/22, c.NeededNow)
	}
	if c := gpa.NewChase(tr, 3.5, courses); c.Odds != gpa.Impossible || c.Split != nil {
		t.Errorf("3.5 = %+v, want impossible", c)
	}
	if c := gpa.NewChase(tr, 3, nil); c.Odds != "" || c.Best != 2.8 {
		t.Errorf("without courses = %+v", c)
	}
}

// A split never asks for a grade the marks have ruled out.
func TestSplitKeepsToWhatsPossible(t *testing.T) {
	low := gpa.Course{Code: "LOW", Credits: 3, Cutoffs: usual, Parts: []gpa.Part{{Weight: 60, Scored: new(30.0), Max: 60}, {Weight: 40, Final: true}}}
	free := gpa.Course{Code: "FREE", Credits: 3, Cutoffs: usual}
	c := gpa.NewChase(campus.Transcript{CGPA: 3, Scale: 4, Credits: 60}, 3.02, []gpa.Course{low, free})
	if len(c.Split) != 2 || c.Split[0].Grade == "A" || c.Split[0].Grade == "A-" || c.Split[0].Grade == "B+" {
		t.Errorf("split = %+v, LOW can get B at most", c.Split)
	}
}

func TestTry(t *testing.T) {
	tr, courses := semester(t)
	got := gpa.Try(tr, courses, map[string]float64{"CSE407": 80, "MAT277": 0})
	// CSE407: 33.6 and 44 is 77.6. MAT277: 29.5.
	if got.Grades["CSE407"] != "B+" || got.Grades["MAT277"] != "F" || len(got.Grades) != 2 {
		t.Errorf("grades = %v, want B+ and F", got.Grades)
	}
	if want := 3.3 * 4 / 7; !near(got.SGPA, want) {
		t.Errorf("SGPA = %.2f, want %.2f", got.SGPA, want)
	}
	if want := (3.16*74 + 3.3*4) / 81; !near(got.CGPA, want) {
		t.Errorf("CGPA = %.2f, want %.2f: the pass has no grade point", got.CGPA, want)
	}
}

// The transcript's own pairs win over the usual ones.
func TestCutoffs(t *testing.T) {
	got := gpa.Cutoffs(campus.Transcript{Scale: 4, Semesters: []campus.Semester{{Results: []campus.Result{{Grade: "A-", Points: new(3.75)}, {Grade: "P"}}}}})
	if got[1].Grade != "A-" || got[1].Points != 3.75 || got[1].Min <= 80 || got[1].Min >= 85 || len(got) != 8 {
		t.Errorf("cutoffs = %+v", got)
	}
	ten := gpa.Cutoffs(campus.Transcript{Scale: 10, Semesters: []campus.Semester{{Results: []campus.Result{{Grade: "AA", Points: new(10.0)}, {Grade: "BB", Points: new(7.5)}}}}})
	if len(ten) != 2 || ten[0].Min != 85 || ten[1].Min != 70 {
		t.Errorf("out of 10 = %+v", ten)
	}
}

func TestReports(t *testing.T) {
	tr, _ := semester(t)
	got := gpa.Reports(tr, map[string]float64{"Winter 2026": 82})
	if len(got) != 5 || got[0].Name != "Winter 2026" || got[0].Attended == nil || got[1].Attended != nil {
		t.Fatalf("reports = %+v", got)
	}
	if r := got[0]; r.Best != "CSE270" || r.Worst != "CSE260" || !near(r.Change, 0.03) || r.Credits != 18 {
		t.Errorf("Winter 2026 = %+v", r)
	}
	if first := got[4]; first.Change != 0 || first.Credits != 16.5 {
		t.Errorf("first semester = %+v", first)
	}
}

func TestPatternsNeedEnoughCourses(t *testing.T) {
	tr, _ := semester(t)
	got := gpa.Patterns(tr)
	if !slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "CSE courses") }) {
		t.Errorf("patterns = %q, want CSE", got)
	}
	for _, p := range got {
		if strings.Contains(p, "because") || strings.Contains(p, "PSY") {
			t.Errorf("%q says why, or comes from two courses", p)
		}
	}
	tr.Semesters = tr.Semesters[:1]
	if got := gpa.Patterns(tr); len(got) != 0 {
		t.Errorf("one semester's patterns = %q, want none", got)
	}
	if a := gpa.Areas(tr); a[0].Name != "FAC" || a[0].Points != 3.7 {
		t.Errorf("areas = %+v", a)
	}
}
