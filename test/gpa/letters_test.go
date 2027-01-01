package gpa_test

import (
	"testing"
	"time"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/gpa"
)

func grade(name string, weight float64, word string) gpa.Part {
	return gpa.Part{Name: name, Weight: weight, Word: word}
}

// A letter is neither counted nor pending, and leaves the total unknown.
func TestNeedWithALetter(t *testing.T) {
	f := gpa.Need(gpa.Course{Cutoffs: usual, Parts: []gpa.Part{mark("Mid", 30, 24), grade("Project", 30, "A-"), {Name: "End", Weight: 40, Final: true}}})
	if f.Counted != 30 || f.Earned != 24 || f.Pending != 40 || f.Weight != 40 {
		t.Errorf("sums = %+v, want 24 of 30 counted and 40 pending", f)
	}
	if len(f.Rows) != 0 || f.Rate != nil || f.Now != "" {
		t.Errorf("rows %+v, rate %v, now %q; want none", f.Rows, f.Rate, f.Now)
	}
	// Even with everything out.
	if f := gpa.Need(gpa.Course{Cutoffs: usual, Parts: []gpa.Part{mark("Mid", 60, 48), grade("Project", 40, "A")}}); len(f.Rows) != 0 || f.Now != "" || f.Pending != 0 {
		t.Errorf("all out = %+v, want no rows", f)
	}
	// A letter for all of it, and one with no weight, which changes nothing.
	if f := gpa.Need(gpa.Course{Cutoffs: usual, Parts: []gpa.Part{grade("Studio", 100, "A")}}); len(f.Rows) != 0 || f.Rate != nil || f.Pending != 0 {
		t.Errorf("only a letter = %+v", f)
	}
	if f := gpa.Need(gpa.Course{Cutoffs: usual, Parts: []gpa.Part{mark("Mid", 50, 40), grade("Attendance", 0, "A"), {Name: "End", Weight: 50}}}); len(f.Rows) != len(usual) || f.Now != "A-" {
		t.Errorf("a letter worth nothing = %+v, want it as without", f)
	}
}

// When no value of the letter changes the grade, it's known.
func TestNeedWhenTheLetterCantChangeIt(t *testing.T) {
	// 88 in: an A with nothing for the other two parts.
	f := gpa.Need(gpa.Course{Cutoffs: usual, Parts: []gpa.Part{mark("Work", 90, 88), grade("Viva", 5, "B"), {Name: "End", Weight: 5}}})
	if len(f.Rows) != len(usual) || f.Rows[0].Odds != gpa.Done || f.Now != "A" || f.Rate == nil {
		t.Errorf("a safe A = %+v", f)
	}
	// 71 in, 3 for the letter and none to come: from 71 to 74 it's a B.
	f = gpa.Need(gpa.Course{Cutoffs: usual, Parts: []gpa.Part{mark("Work", 97, 71), grade("Viva", 3, "A")}})
	if len(f.Rows) != len(usual) || f.Rows[2].Odds != gpa.Impossible || f.Rows[3].Odds != gpa.Done || f.Now != "B" {
		t.Errorf("a settled B = %+v", f)
	}
	// What's to come can still change the grade, but at this rate the letter can't: 80 to 82 is an A-.
	f = gpa.Need(gpa.Course{Cutoffs: usual, Parts: []gpa.Part{mark("Work", 48, 40), grade("Viva", 2, "A"), {Name: "End", Weight: 50}}})
	if len(f.Rows) != 0 || f.Now != "A-" || f.Rate == nil || !near(*f.Rate, 83.333) {
		t.Errorf("an open course = %+v, want no rows and A- at this rate", f)
	}
}

// A letter rules nothing out in the chase, and isn't guessed at in a what-if unless it can't matter.
func TestLettersInTheChase(t *testing.T) {
	tr := campus.Transcript{CGPA: 3, Scale: 4, Credits: 40}
	// 20 in, 30 to come and 50 for the letter: 100 at most, 50 without the letter.
	c := gpa.Course{Code: "L", Credits: 4, Cutoffs: usual, Parts: []gpa.Part{mark("Mid", 20, 20), grade("Project", 50, "A-"), {Name: "End", Weight: 30}}}
	if got := gpa.NewChase(tr, 3.05, []gpa.Course{c}); got.Best != 3.09 || got.Odds == gpa.Impossible || len(got.Split) != 1 {
		t.Errorf("chase = %+v, want an A still possible", got)
	}
	// 5 of 40 in: with everything for the letter and the rest, 65 at most.
	low := gpa.Course{Code: "LOW", Credits: 4, Cutoffs: usual, Parts: []gpa.Part{mark("Mid", 40, 5), grade("Project", 20, "A"), {Name: "End", Weight: 40}}}
	if got := gpa.NewChase(tr, 3, []gpa.Course{low}); got.Best != down2((3*40+2.7*4)/44) {
		t.Errorf("best = %v, want a B- at most", got.Best)
	}
	if o := gpa.Try(tr, []gpa.Course{c}, map[string]float64{"L": 80}); len(o.Grades) != 0 || o.CGPA != 3 {
		t.Errorf("a guess with the letter open = %+v, want no grade", o)
	}
	safe := gpa.Course{Code: "S", Credits: 4, Cutoffs: usual, Parts: []gpa.Part{mark("Work", 90, 88), grade("Viva", 5, "B"), {Name: "End", Weight: 5}}}
	if o := gpa.Try(tr, []gpa.Course{safe}, map[string]float64{"S": 0}); o.Grades["S"] != "A" || o.SGPA != 4 {
		t.Errorf("a guess with the grade settled = %+v, want an A", o)
	}
}

func TestPartsWithLetters(t *testing.T) {
	day := time.Date(2026, 11, 10, 0, 0, 0, 0, campus.India)
	o := campus.Outline{Parts: []campus.Part{{Name: "Project", Weight: 40}, {Name: "Assignment", Weight: 30}, {Component: "End Semester Examination", Weight: 30}}}
	parts, sure := gpa.Parts(o, []campus.Mark{{Component: "Project", Word: "A-", Check: day}})
	if p := parts[0]; !sure || len(parts) != 3 || p.Word != "A-" || p.Scored != nil || p.Weight != 40 || !p.Check.Equal(day) {
		t.Errorf("project = %+v, sure %v; want the letter on it", p, sure)
	}
	// Among numbered marks nobody knows how much of the part is the letter's. No mark is lost, and the weights hold.
	parts, sure = gpa.Parts(o, []campus.Mark{{Component: "Assignment 1", Scored: new(8.0), Max: 10}, {Component: "Assignment 2", Word: "A", Max: 4}, {Component: "Assignment 3", Word: "B+"}, {Component: "Assignment 4", Max: 10}})
	if sure || len(parts) != 5 || parts[1].Word != "A, B+" || parts[1].Weight != 30 || parts[1].Scored != nil {
		t.Fatalf("assignments = %+v, sure %v", parts, sure)
	}
	if p := parts[2]; p.Name != "Assignment 1" || *p.Scored != 8 || p.Weight != 0 {
		t.Errorf("assignment 1 = %+v, want its 8 with no weight", p)
	}
	if f := gpa.Need(gpa.Course{Cutoffs: usual, Parts: parts}); f.Pending != 70 || f.Counted != 0 || len(f.Rows) != 0 {
		t.Errorf("need = %+v, want 70 pending and no rows", f)
	}
	if _, sure := gpa.Parts(o, []campus.Mark{{Component: "Poster", Word: "A"}}); sure {
		t.Error("a letter without a part is sure")
	}
	if parts, sure := gpa.Parts(campus.Outline{}, []campus.Mark{{Component: "Project", Word: "A-"}}); sure || parts[0].Word != "A-" {
		t.Errorf("without an outline = %+v", parts)
	}
}
