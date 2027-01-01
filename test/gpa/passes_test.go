package gpa_test

import (
	"math"
	"strings"
	"testing"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/gpa"
)

// withoutPasses is the transcript as if the passes were never on it.
func withoutPasses(t campus.Transcript) campus.Transcript {
	out := t
	out.Semesters = nil
	for _, s := range t.Semesters {
		kept := s
		kept.Results = nil
		for _, r := range s.Results {
			if r.Grade != "P" && r.Grade != "S" {
				kept.Results = append(kept.Results, r)
			}
		}
		out.Semesters = append(out.Semesters, kept)
	}
	return out
}

// AURIS writes 0.00 points for a P and an S and leaves them out of its own averages, so these do too.
func TestPassesAreNotZeroes(t *testing.T) {
	tr, courses := semester(t)
	cgpa, credits := gpa.CGPA(tr)
	if math.Abs(cgpa-tr.CGPA) > 0.005 || cgpa == tr.CGPA || credits != 74 || tr.Credits != 75 {
		t.Errorf("so far %v over %v of %v credits; want the exact mean behind %v, over 74 of 75", cgpa, credits, tr.Credits, tr.CGPA)
	}
	passes := 0
	for _, s := range tr.Semesters {
		sum, of := 0.0, 0.0
		for _, r := range s.Results {
			if r.Points == nil {
				passes++
				continue
			}
			sum += *r.Points * r.Credits
			of += r.Credits
		}
		if !near(sum/of, s.SGPA) {
			t.Errorf("%s comes to %.3f, AURIS prints %.2f", s.Name, sum/of, s.SGPA)
		}
	}
	if passes != 2 {
		t.Errorf("%d passes, want a P and an S", passes)
	}

	bare := withoutPasses(tr)
	a, b := gpa.NewChase(tr, 3.25, courses), gpa.NewChase(bare, 3.25, courses)
	if a.Best != b.Best || a.NeededNow != b.NeededNow || a.NeededInTwo != b.NeededInTwo || a.Odds != b.Odds {
		t.Errorf("chase = %+v, without the passes %+v", a, b)
	}
	degree := []campus.Requirement{{Required: 160, Completed: 75}}
	if a, b := gpa.ByEnd(tr, 3.25, courses, degree), gpa.ByEnd(bare, 3.25, courses, degree); a != b || a.ToGo != 85 {
		t.Errorf("by the end = %+v, without the passes %+v; want the same, with their credits done", a, b)
	}
	for _, a := range gpa.Areas(tr) {
		if a.Name == "SPT" || a.Name == "CDC" || a.Points == 0 {
			t.Errorf("an area from a pass: %+v", a)
		}
	}
	if a, b := gpa.Patterns(tr), gpa.Patterns(bare); strings.Join(a, "\n") != strings.Join(b, "\n") || len(a) == 0 {
		t.Errorf("patterns = %q, without the passes %q", a, b)
	}
}

// A pass is in its semester's report with its credits, and is never the best or the worst.
func TestReportsWithPasses(t *testing.T) {
	tr, _ := semester(t)
	got := gpa.Reports(tr, nil)
	if r := got[4]; r.Name != "Monsoon 2024" || r.Worst != "PHY101" || r.Best != "FAC111" || r.Credits != 16.5 || len(r.Results) != 6 {
		t.Errorf("Monsoon 2024 = %+v", r)
	}
	if r := got[3]; r.Name != "Winter 2025" || r.Worst != "PHY102" || r.Credits != 16.5 || len(r.Results) != 6 {
		t.Errorf("Winter 2025 = %+v", r)
	}
	// Nothing but passes so far: there's no CGPA behind them.
	only := campus.Transcript{Scale: 4, Credits: 3, Semesters: []campus.Semester{{Results: []campus.Result{{Code: "SPT101", Credits: 3, Grade: "P"}}}}}
	if _, credits := gpa.CGPA(only); credits != 0 {
		t.Errorf("%v credits behind the CGPA with only a pass, want 0", credits)
	}
	if c := gpa.NewChase(only, 3, []gpa.Course{{Code: "A", Credits: 4, Cutoffs: usual}}); c.Best != 4 || c.NeededNow != 3 {
		t.Errorf("chase after only a pass = %+v, want 3 needed and 4 at best", c)
	}
}
