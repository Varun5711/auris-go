package auris_test

import (
	"strings"
	"testing"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/auris"
)

// gradesPage is a grades page with one row: the cells after the course and its credits.
func gradesPage(cells string) string {
	const cols = "Course|Credits|End Semester Examination|Mid Semester Examination|Other Components|Total Combined Marks|Interim Grade Before Grade Drop|Attendance Percentage|Grade Drop|Final Grade After Grade Drop|Grade Points"
	return "<main><table><thead><tr><th>" + strings.ReplaceAll(cols, "|", "</th><th>") + "</th></tr></thead><tbody><tr><td>CSE407 Systems Programming</td><td>4</td><td>" +
		strings.ReplaceAll(cells, "|", "</td><td>") + "</td></tr></tbody></table></main>"
}

// A course that isn't graded says so with a word, and with 0.00 points that aren't points.
func TestUngradedRow(t *testing.T) {
	got, err := auris.ReadGrades(strings.NewReader(gradesPage("N/A|N/A|N/A|N/A||N/A|N/A|Pending|0.00")))
	if err != nil {
		t.Fatal(err)
	}
	if g := got[0]; g != (campus.Grade{Code: "CSE407", Name: "Systems Programming", Credits: 4}) {
		t.Errorf("an ungraded course = %+v, want nothing but the course", g)
	}
}

func TestFinalGrades(t *testing.T) {
	for _, c := range []struct {
		final, points string
		want          string
		worth         float64 // -1 for none
	}{
		{"A+", "4.00", "A+", 4}, {"A", "4.00", "A", 4}, {"B-", "2.70", "B-", 2.7}, {"F", "0.00", "F", 0},
		{"P", "0.00", "P", -1}, {"S", "0.00", "S", -1}, {"Pass", "4.00", "Pass", -1},
		{"A", "N/A", "A", -1}, {"A", "0.00", "A", -1}, // the points aren't in yet
		{"Pending", "0.00", "", -1}, {"Awaited", "3.00", "", -1}, {"I", "0.00", "", -1}, {"W", "0.00", "", -1}, {"Held", "4.00", "", -1}, {"N/A", "0.00", "", -1}, {"", "0.00", "", -1},
	} {
		got, err := auris.ReadGrades(strings.NewReader(gradesPage("33.33/40|20/30|25/30|78.33/100|" + c.final + "|99.9%|0|" + c.final + "|" + c.points)))
		if err != nil {
			t.Fatalf("%q: %v", c.final, err)
		}
		g := got[0]
		if g.Final != c.want || g.Interim != c.want || (g.Points == nil) != (c.worth < 0) || g.Points != nil && *g.Points != c.worth {
			t.Errorf("%q with %q = final %q, interim %q, points %v; want %q and %v", c.final, c.points, g.Final, g.Interim, g.Points, c.want, c.worth)
		}
		if g.EndSem == nil || g.EndSem.Got != 33.33 || *g.Attendance != 99.9 {
			t.Errorf("%q = %+v, want its marks kept", c.final, g)
		}
	}
}

// Only what's above 0 is a drop.
func TestGradeDrop(t *testing.T) {
	for written, want := range map[string]string{"0": "", "0.00": "", "N/A": "", "": "", "-": "", "No": "", "1": "1", "2": "2", "0.5": "0.5", "10": "10", "1 grade": "1 grade"} {
		got, err := auris.ReadGrades(strings.NewReader(gradesPage("N/A|N/A|N/A|N/A|A|70.0%|" + written + "|B|3.00")))
		if err != nil || got[0].Drop != want {
			t.Errorf("drop %q = %q, %v; want %q", written, got[0].Drop, err, want)
		}
	}
}

// The transcript goes by the same rule, and keeps every grade as written. The two passes are written 0.00.
func TestTranscriptPoints(t *testing.T) {
	got := fixture(t, "transcript", auris.ReadTranscript)
	for sem, name := range map[int]string{0: "P", 1: "S"} {
		rows := got.Semesters[sem].Results
		if r := rows[len(rows)-1]; r.Grade != name || r.Points != nil || r.Credits != 0.5 {
			t.Errorf("pass = %+v, want %s with its credits and no points", r, name)
		}
	}
	for grade, want := range map[string]struct {
		written string
		worth   float64 // -1 for none
	}{
		"A+": {"4.00", 4}, "D": {"1.00", 1}, "F": {"0.00", 0}, "B": {"0.00", -1}, "P": {"4.00", -1}, "S": {"0.00", -1}, "I": {"0.00", -1}, "W": {"0.00", -1}, "Pending": {"0.00", -1}, "C": {"-", -1},
	} {
		page := "<main><p>3.10/4.0</p><p>Total Credits</p><p>4</p><h4>Monsoon Semester 2026</h4><table><thead><tr><th>Course Code</th><th>Course Title</th><th>Credits</th><th>Grade</th><th>Grade Points</th></tr></thead><tbody><tr><td>CSE407</td><td>Systems Programming</td><td>4</td><td>" +
			grade + "</td><td>" + want.written + "</td></tr></tbody><tfoot><tr><td>SGPA</td><td>3.10</td></tr><tr><td>CGPA</td><td>3.10</td></tr></tfoot></table></main>"
		tr, err := auris.ReadTranscript(strings.NewReader(page))
		if err != nil {
			t.Fatalf("%s: %v", grade, err)
		}
		r := tr.Semesters[0].Results[0]
		if r.Grade != grade || (r.Points == nil) != (want.worth < 0) || r.Points != nil && *r.Points != want.worth {
			t.Errorf("%s with %s = %+v, want %v", grade, want.written, r, want.worth)
		}
	}
}
