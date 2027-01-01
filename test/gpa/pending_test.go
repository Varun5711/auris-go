package gpa_test

import (
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/auris"
	"github.com/Varun5711/auris-go/gpa"
)

// thisSemester is this semester's courses with what the grades page says of each, put together: one
// that's graded has its points, and one graded without points isn't in the averages.
func thisSemester(t *testing.T, page string) []gpa.Course {
	t.Helper()
	list, err := auris.ReadGrades(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]campus.Grade{}
	for _, g := range list {
		by[g.Code] = g
	}
	_, courses := semester(t)
	var out []gpa.Course
	for _, c := range courses {
		switch g := by[c.Code]; {
		case g.Final == "":
			out = append(out, c)
		case g.Points != nil:
			out = append(out, gpa.Course{Code: c.Code, Credits: c.Credits, Points: g.Points})
		}
	}
	return out
}

// The rows of courses that aren't graded change nothing: the CGPA, the chase and the what-if are as without them.
func TestUngradedRowsChangeNothing(t *testing.T) {
	b, err := os.ReadFile("../pages/auris-grades.html")
	if err != nil {
		t.Fatal(err)
	}
	with := string(b)
	pending := regexp.MustCompile(`(?m)^<tr>.*<td>Pending</td><td>0\.00</td>.*</tr>\n`)
	if n := len(pending.FindAllString(with, -1)); n != 8 {
		t.Fatalf("%d ungraded rows in the fixture, want 8", n)
	}
	tr, _ := semester(t)
	a, z := thisSemester(t, with), thisSemester(t, pending.ReplaceAllString(with, ""))
	if len(a) != 9 || !reflect.DeepEqual(a, z) {
		t.Fatalf("%d courses with the rows and %d without, want the same 9", len(a), len(z))
	}
	points := 0
	for _, c := range a {
		if c.Points != nil {
			points++
		}
	}
	if points != 1 {
		t.Errorf("%d courses have points, want only CDC501", points)
	}
	if x, y := gpa.NewChase(tr, 3.25, a), gpa.NewChase(tr, 3.25, z); !reflect.DeepEqual(x, y) || x.Odds == gpa.Impossible {
		t.Errorf("chase with the rows %+v, without %+v", x, y)
	}
	guess := map[string]float64{"CSE407": 80, "ENR215": 90}
	if x, y := gpa.Try(tr, a, guess), gpa.Try(tr, z, guess); !reflect.DeepEqual(x, y) || len(x.Grades) != 2 {
		t.Errorf("what-if with the rows %+v, without %+v", x, y)
	}
	if x := gpa.Try(tr, a, nil); x.SGPA != 4 || x.CGPA < tr.CGPA {
		t.Errorf("with no guess = %+v, want CDC501's A alone", x)
	}
}

// An A+ is listed once the student's own pages say what it's worth, and never before.
func TestAPlus(t *testing.T) {
	has := func(cut []gpa.Cutoff) (gpa.Cutoff, bool) {
		for i, k := range cut {
			if i > 0 && (k.Min >= cut[i-1].Min || k.Points > cut[i-1].Points) {
				t.Errorf("%+v comes after %+v", k, cut[i-1])
			}
			if k.Grade == "A+" {
				return k, true
			}
		}
		return gpa.Cutoff{}, false
	}
	if k, ok := has(gpa.Cutoffs(campus.Transcript{Scale: 4})); ok {
		t.Errorf("%+v was guessed", k)
	}
	on := campus.Transcript{Scale: 4, Semesters: []campus.Semester{{Results: []campus.Result{{Grade: "A+", Credits: 4, Points: new(4.0)}}}}}
	if k, ok := has(gpa.Cutoffs(on)); !ok || k.Points != 4 || k.Min <= 85 {
		t.Errorf("from the transcript = %+v, %v", k, ok)
	}
	if k, ok := has(gpa.Cutoffs(campus.Transcript{Scale: 4}, campus.Grade{Final: "A+", Points: new(4.0)}, campus.Grade{Final: "P"}, campus.Grade{})); !ok || k.Points != 4 {
		t.Errorf("from this semester's grades = %+v, %v", k, ok)
	}
	// Worth the same as an A, it's never what the chase asks for.
	c := gpa.NewChase(campus.Transcript{CGPA: 3, Scale: 4, Credits: 20}, 3.5, []gpa.Course{{Code: "X", Credits: 20, Cutoffs: gpa.Cutoffs(on)}})
	if len(c.Split) != 1 || c.Split[0].Grade != "A" {
		t.Errorf("split = %+v, want an A", c.Split)
	}
	if o := gpa.Try(on, []gpa.Course{{Code: "X", Credits: 4, Cutoffs: gpa.Cutoffs(on)}}, map[string]float64{"X": 97}); o.Grades["X"] != "A+" || o.SGPA != 4 {
		t.Errorf("97%% = %+v, want an A+", o)
	}
}
