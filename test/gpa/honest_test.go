package gpa_test

import (
	"math"
	"testing"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/gpa"
)

// Without an outline nobody knows what the marks weigh, so no grade is promised or ruled out.
func TestNoRowsWithoutWeights(t *testing.T) {
	marks := []campus.Mark{{Component: "Quiz 1", Scored: new(18.0), Max: 20}, {Component: "Assignment", Scored: new(45.0), Max: 50}, {Component: "Mid Sem", Scored: new(35.0), Max: 50}}
	parts, sure := gpa.Parts(campus.Outline{}, marks)
	if n := gpa.Need(gpa.Course{Parts: parts, Cutoffs: usual}); sure || len(parts) != 3 || len(n.Rows) != 0 || n.Earned != 0 {
		t.Errorf("sure %v, need %+v; want the marks and no rows", sure, n)
	}
	heavy := []gpa.Part{{Name: "Mid", Weight: 70, Scored: new(70.0), Max: 70}, {Name: "End", Weight: 60, Max: 60, Final: true}}
	if n := gpa.Need(gpa.Course{Parts: heavy, Cutoffs: usual}); len(n.Rows) != 0 {
		t.Errorf("weights of 130%% gave %+v", n.Rows)
	}
	// A course nothing is known of has everything to come.
	if n := gpa.Need(gpa.Course{Cutoffs: usual}); len(n.Rows) == 0 || n.Pending != 100 {
		t.Errorf("no parts = %+v, want all of it pending", n)
	}
}

// One of three assignments fills a third of the part, not all of it.
func TestNumberedMarksShareAPart(t *testing.T) {
	outline := campus.Outline{Parts: []campus.Part{{Component: "End Semester Examination", Name: "Written exam", Weight: 40}, {Component: "Mid Semester Examination", Name: "Written exam", Weight: 30}, {Component: "Other Components", Name: "Assignment", Weight: 30}}}
	for name, c := range map[string]struct {
		marks   []campus.Mark
		counted float64
	}{
		"one of three listed":        {[]campus.Mark{{Component: "Assignment 1", Scored: new(10.0), Max: 10}, {Component: "Assignment 2", Max: 10}, {Component: "Assignment 3", Max: 10}}, 10},
		"only the first listed":      {[]campus.Mark{{Component: "Assignment 1", Scored: new(10.0), Max: 10}}, 10},
		"two of two, scaled":         {[]campus.Mark{{Component: "Assignment 1", Scored: new(20.0), Max: 20}, {Component: "Assignment 2", Scored: new(20.0), Max: 20}}, 30},
		"one of two, scaled":         {[]campus.Mark{{Component: "Assignment 1", Scored: new(20.0), Max: 20}, {Component: "Assignment 2", Max: 20}}, 15},
		"the part's own, unnumbered": {[]campus.Mark{{Component: "Assignment", Scored: new(10.0), Max: 10}}, 30},
	} {
		parts, _ := gpa.Parts(outline, c.marks)
		n := gpa.Need(gpa.Course{Parts: parts, Cutoffs: usual})
		sum := 0.0
		for _, p := range parts {
			sum += p.Weight
		}
		if math.Abs(n.Counted-c.counted) > 0.01 || math.Abs(n.Earned-c.counted) > 0.01 || math.Abs(sum-100) > 0.01 {
			t.Errorf("%s: counted %.1f, earned %.1f, weights %.1f; want %.1f counted of 100", name, n.Counted, n.Earned, sum, c.counted)
		}
	}
}

// Marks already in can rule a target out, whatever the SGPA it needs looks like.
func TestChaseKnowsTheMarks(t *testing.T) {
	low := gpa.Course{Code: "A", Credits: 4, Cutoffs: usual, Parts: []gpa.Part{{Name: "Mid", Weight: 30, Scored: new(6.0), Max: 30}, {Name: "Quiz", Weight: 30, Scored: new(6.0), Max: 30}, {Name: "End", Weight: 40, Max: 40, Final: true}}}
	other := low
	other.Code = "B"
	// 12 locked in and 40 to come is 52 at most: a D, 1.7.
	c := gpa.NewChase(campus.Transcript{CGPA: 3, Scale: 4, Credits: 40}, 3.05, []gpa.Course{low, other})
	if want := (3*40 + 1.7*8) / 48.0; c.Odds != gpa.Impossible || len(c.Split) != 0 || c.Best != down2(want) {
		t.Errorf("chase = %+v, want impossible with a best of %.3f", c, want)
	}
	// Weights that aren't known rule nothing out.
	unknown := gpa.Course{Code: "U", Credits: 4, Cutoffs: usual, Parts: []gpa.Part{{Name: "Quiz", Scored: new(2.0), Max: 20}}}
	if c := gpa.NewChase(campus.Transcript{CGPA: 3, Scale: 4, Credits: 40}, 3.05, []gpa.Course{unknown}); c.Odds == gpa.Impossible || len(c.Split) != 1 || c.Best < 3.09 {
		t.Errorf("unknown weights = %+v, want it still possible", c)
	}
}

// A course that's graded before the transcript has it still counts, and can't be changed any more.
func TestGradedCoursesCount(t *testing.T) {
	tr := campus.Transcript{CGPA: 3, Scale: 4, Credits: 60}
	courses := []gpa.Course{{Code: "E", Credits: 4, Cutoffs: usual}, {Code: "F", Credits: 12, Points: new(2.0)}}
	c := gpa.NewChase(tr, 3.1, courses)
	if want := (3.1*76 - 180) / 16; math.Abs(c.NeededNow-want) > 0.001 || c.Odds != gpa.Impossible {
		t.Errorf("chase = %+v, want %.3f needed and impossible: 12 credits are fixed at 2", c, want)
	}
	if want := (180 + 24 + 16) / 76.0; c.Best != down2(want) {
		t.Errorf("best = %.3f, want %.3f", c.Best, want)
	}
	o := gpa.Try(tr, courses, map[string]float64{"E": 100})
	if o.SGPA != 2.5 || math.Abs(o.CGPA-220/76.0) > 0.001 || len(o.Grades) != 1 {
		t.Errorf("try = %+v, want the graded course in the averages and not in the guesses", o)
	}
}
