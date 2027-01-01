package gpa_test

import (
	"math"
	"testing"
	"time"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/gpa"
)

// The Grades prototype's student: 3.16 over 75 credits, 19 this semester, 130 for the degree.
var (
	proto        = campus.Transcript{CGPA: 3.16, Scale: 4, Credits: 75}
	protoDegree  = []campus.Requirement{{Name: "Major core", Required: 52, Completed: 32, Enrolled: 7}, {Name: "Maths and science", Required: 28, Completed: 24, Enrolled: 4}, {Name: "Electives", Required: 26, Completed: 7, Enrolled: 3}, {Name: "General education", Required: 24, Completed: 12, Enrolled: 5}}
	protoCourses = []gpa.Course{
		{Code: "CSE332", Credits: 4, Cutoffs: usual, Parts: []gpa.Part{mark("Quizzes", 15, 11), mark("Labs", 15, 13.5), mark("Mid", 30, 21), {Name: "End", Weight: 40, Final: true}}},
		{Code: "MAT202", Credits: 4, Cutoffs: usual, Parts: []gpa.Part{mark("Quiz 1", 10, 8), {Name: "Quiz 2", Weight: 10}, mark("Assignments", 20, 17), mark("Mid", 25, 15.5), {Name: "End", Weight: 35, Final: true}}},
		{Code: "CSE541", Credits: 3, Cutoffs: usual, Parts: []gpa.Part{mark("Assignments", 20, 18), mark("Mid", 20, 16), {Name: "Project", Weight: 30}, {Name: "End", Weight: 30, Final: true}}},
		{Code: "DES210", Credits: 3, Cutoffs: usual, Parts: []gpa.Part{mark("Review 1", 25, 21), mark("Review 2", 25, 23), {Name: "Final review", Weight: 50}}},
		{Code: "MGT111", Credits: 3, Cutoffs: usual, Parts: []gpa.Part{{Name: "Presentation", Scored: new(16.0), Max: 20}, {Name: "Quiz", Scored: new(0.0), Max: 10, Absent: true}}},
		{Code: "FAC211", Credits: 2, Points: new(3.0)},
	}
)

// mark is a part marked out of its weight.
func mark(name string, weight, got float64) gpa.Part {
	return gpa.Part{Name: name, Weight: weight, Scored: &got, Max: weight}
}

func TestByEnd(t *testing.T) {
	if c := gpa.NewChase(proto, 3.25, protoCourses); c.Best != 3.3 {
		t.Errorf("best after this semester = %v, want 3.30", c.Best)
	}
	e := gpa.ByEnd(proto, 3.25, protoCourses, protoDegree)
	if e.ToGo != 55 || e.Top != 3.5 || !near(e.Needed, 3.373) {
		t.Errorf("by the end = %+v, want 55 credits, 3.50 at most and 3.37 on average", e)
	}
	if e := gpa.ByEnd(proto, 3.25, protoCourses, nil); e != (gpa.End{}) {
		t.Errorf("without the degree = %+v, want nothing known", e)
	}
	// 6 credits too many in one requirement don't fill the other.
	if e := gpa.ByEnd(proto, 3.25, nil, []campus.Requirement{{Required: 20, Completed: 26}, {Required: 30, Completed: 20}}); e.ToGo != 10 {
		t.Errorf("to go = %v, want 10", e.ToGo)
	}
	// More this semester than the degree still asks for.
	if e := gpa.ByEnd(proto, 3.25, protoCourses, []campus.Requirement{{Required: 80, Completed: 75}}); e.ToGo != 19 || e.Top != 3.3 {
		t.Errorf("last semester = %+v, want this semester's 19 credits and its best", e)
	}
}

// A best that's shown can be reached: the top grade in everything comes to it or more, from the real grades
// and not the printed CGPA.
func TestBestCanBeReached(t *testing.T) {
	for n := 1; n <= 40; n++ {
		var results []campus.Result
		sum, credits := 0.0, 0.0
		for i := range n {
			k := usual[(i*7+n)%5]
			c := float64(1 + (i+n)%4)
			results = append(results, campus.Result{Code: "X", Credits: c, Grade: k.Grade, Points: new(k.Points)})
			sum += k.Points * c
			credits += c
		}
		tr := campus.Transcript{CGPA: math.Round(sum/credits*100) / 100, Scale: 4, Credits: credits, Semesters: []campus.Semester{{Results: results}}}
		courses := []gpa.Course{{Code: "A", Credits: 7, Cutoffs: usual}}
		real := (sum + 28) / (credits + 7)
		if b := gpa.NewChase(tr, 3, courses).Best; b > real+1e-9 || real-b >= 0.01 {
			t.Errorf("%d courses: best %v, really %v", n, b, real)
		}
		end := (sum + 4*30) / (credits + 30)
		if e := gpa.ByEnd(tr, 3, courses, []campus.Requirement{{Required: credits + 30, Completed: credits}}); e.Top > end+1e-9 || end-e.Top >= 0.01 {
			t.Errorf("%d courses: top %v, really %v", n, e.Top, end)
		}
	}
	// Grades that don't come to the printed CGPA: the printed one is AURIS's own, so it wins.
	odd := campus.Transcript{CGPA: 3.5, Scale: 4, Semesters: []campus.Semester{{Results: []campus.Result{{Credits: 10, Points: new(2.0)}}}}}
	if b := gpa.NewChase(odd, 3, []gpa.Course{{Credits: 10, Cutoffs: usual}}).Best; b != 3.75 {
		t.Errorf("best = %v, want 3.75 from the printed 3.5", b)
	}
}

func TestRate(t *testing.T) {
	// 45.5 of 60.
	if f := gpa.Need(protoCourses[0]); f.Rate == nil || !near(*f.Rate, 75.833) || f.Now != "B+" {
		t.Errorf("CSE332 = %v, %q; want 75.8 and B+", f.Rate, f.Now)
	}
	if f := gpa.Need(protoCourses[4]); f.Rate != nil || f.Now != "" {
		t.Errorf("without weights = %v, %q; want unknown", f.Rate, f.Now)
	}
	if f := gpa.Need(gpa.Course{Cutoffs: usual, Parts: []gpa.Part{{Name: "End", Weight: 100}}}); f.Rate != nil || f.Now != "" {
		t.Errorf("with nothing out = %v, %q; want unknown", f.Rate, f.Now)
	}
	if f := gpa.Need(gpa.Course{Parts: []gpa.Part{mark("Mid", 50, 40)}}); f.Rate == nil || *f.Rate != 80 || f.Now != "" {
		t.Errorf("without cutoffs = %v, %q; want 80 and no grade", f.Rate, f.Now)
	}
}

// What the page says of a mark stays with its part, and a deadline only with a mark that's out.
func TestPartsKeepAbsenceAndDeadline(t *testing.T) {
	first, second := time.Date(2026, 11, 5, 0, 0, 0, 0, campus.India), time.Date(2026, 11, 10, 0, 0, 0, 0, campus.India)
	o := campus.Outline{Parts: []campus.Part{{Name: "Quizzes", Weight: 30}, {Name: "Essay", Weight: 20}, {Name: "Viva", Weight: 50}}}
	parts, _ := gpa.Parts(o, []campus.Mark{
		{Component: "Quiz 1", Scored: new(8.0), Max: 10, Check: second}, {Component: "Quiz 2", Scored: new(0.0), Max: 10, Absent: true, Check: first}, {Component: "Quiz 3", Max: 10},
		{Component: "Essay", Scored: new(0.0), Max: 20, Absent: true, Check: second}, {Component: "Viva", Max: 50, Check: second},
	})
	if len(parts) != 4 {
		t.Fatalf("parts = %+v, want the quizzes in two", parts)
	}
	if p := parts[0]; p.Absent || !p.Check.Equal(first) || *p.Scored != 8 {
		t.Errorf("quizzes = %+v, want them there for one, and the sooner deadline", p)
	}
	if p := parts[1]; p.Absent || !p.Check.IsZero() {
		t.Errorf("quizzes to come = %+v", p)
	}
	if p := parts[2]; !p.Absent || !p.Check.Equal(second) {
		t.Errorf("essay = %+v, want absent", p)
	}
	if p := parts[3]; !p.Check.IsZero() {
		t.Errorf("viva = %+v: a mark that isn't out has nothing to check", p)
	}
}

// From the invented student's pages: Moodle has 15 for a quiz AURIS has 14 for, and nothing moves.
func TestWithMoodleFromPages(t *testing.T) {
	_, courses := semester(t)
	c := courses[0]
	before := gpa.Need(c)
	items := moodleReport(t, "801")
	parts, rest := gpa.WithMoodle(c.Parts, items)
	c.Parts = parts
	if after := gpa.Need(c); after.Earned != before.Earned || after.Counted != before.Counted || *after.Rate != *before.Rate {
		t.Errorf("Moodle moved the marks: %+v, was %+v", after, before)
	}
	by := map[string]gpa.Part{}
	for _, p := range parts {
		by[p.Name] = p
	}
	if p := by["Quiz 1"]; p.Moodle == nil || *p.Moodle.Scored != 15 || *p.Scored != 14 {
		t.Errorf("Quiz 1 = %+v, want AURIS's 14 beside Moodle's 15", p)
	}
	if p := by["Lab Assignments"]; p.Moodle == nil || p.Moodle.Feedback == "" {
		t.Errorf("labs = %+v, want the feedback", p)
	}
	if by["Project"].Moodle != nil || len(rest) != 2 || rest[0].Name != "OS Project: Scheduler" || !rest[1].Total {
		t.Errorf("rest = %+v, want the project on its own and the total", rest)
	}
}

func TestWithMoodleOnlyWhenClear(t *testing.T) {
	for _, c := range []struct {
		part, item string
		want       bool
	}{
		{"Quiz 1", "quiz 01", true},
		{"Quiz 1", "Quiz1", true},
		{"Assignment 1", "Assignment 1: Sockets", true},
		{"Assignment 1", "Assignment 1 - Sockets", true},
		{"Mid Semester Examination", "Mid-Sem Exam", true},
		{"Mid Semester Examination", "Midsem", true},
		{"End Semester Examination", "End Sem", true},
		{"Quiz 1", "Quiz 10", false},
		{"Quiz 1", "Quiz 1 - 2", false},
		{"Quizzes", "Quiz 1", false},
		{"Project", "Project Proposal", false},
		{"Mid Semester Examination", "Mid-sem revision quiz", false},
		{"Assignment", "Assignment 1", false},
		{"Quiz", "Quiz total", false},
	} {
		parts, rest := gpa.WithMoodle([]gpa.Part{{Name: c.part, Weight: 10}}, []campus.GradeItem{{Name: c.item, Total: c.item == "Quiz total", Scored: new(5.0)}})
		if got := parts[0].Moodle != nil; got != c.want || got == (len(rest) == 1) || parts[0].Scored != nil {
			t.Errorf("%q and %q: matched %v, rest %d, mark %v; want %v and no mark", c.part, c.item, got, len(rest), parts[0].Scored, c.want)
		}
	}
	two := []campus.GradeItem{{Name: "Assignment 1: Sockets"}, {Name: "Assignment 1: Report"}}
	if parts, rest := gpa.WithMoodle([]gpa.Part{{Name: "Assignment 1"}}, two); parts[0].Moodle != nil || len(rest) != 2 {
		t.Errorf("two items for one part = %+v, want neither", parts)
	}
	if parts, rest := gpa.WithMoodle([]gpa.Part{{Name: "Quiz"}, {Name: "Quiz"}}, []campus.GradeItem{{Name: "Quiz"}}); parts[0].Moodle != nil || parts[1].Moodle != nil || len(rest) != 1 {
		t.Errorf("one item for two parts = %+v, want neither", parts)
	}
}
