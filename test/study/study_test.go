package study_test

import (
	"testing"
	"time"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/study"
)

func at(day, hour, minute int) time.Time {
	return time.Date(2026, 11, day, hour, minute, 0, 0, campus.India)
}

// evenings is 5 pm to midnight for some days from the 23rd.
func evenings(n int) []study.Window {
	var out []study.Window
	for d := range n {
		out = append(out, study.Window{Start: at(23+d, 17, 0), End: at(24+d, 0, 0)})
	}
	return out
}

func TestPlan(t *testing.T) {
	exams := []study.Exam{
		{Code: "MAT277", Name: "End semester", At: at(28, 14, 0), Weight: 50, Topics: []string{"Markov chains", "Limit theorems"}},
		{Code: "CSE407", Name: "End semester", At: at(25, 14, 0), Weight: 40, Topics: []string{"Deadlocks", "File systems", "Paging"}},
	}
	got := study.Plan(at(23, 18, 20), exams, evenings(6))
	if len(got) == 0 {
		t.Fatal("nothing planned")
	}
	if b := got[0]; b.Code != "CSE407" || !b.Start.Equal(at(23, 18, 20)) || b.What != "Deadlocks" || b.Why != "End semester in 2 days, worth 40%" {
		t.Errorf("first = %+v, want the nearer exam's first topic, now", b)
	}
	day, n := map[int]time.Duration{}, map[string]int{}
	for i, b := range got {
		n[b.Code]++
		day[b.Start.Day()] += b.End.Sub(b.Start)
		if b.End.Hour() >= 23 && b.End.Minute() > 0 || b.End.Day() != b.Start.Day() {
			t.Errorf("a sitting ends at %v", b.End)
		}
		if b.Code == "CSE407" && b.End.After(exams[1].At) {
			t.Errorf("CSE407 is studied after its exam: %v", b.Start)
		}
		if i > 0 && b.Start.Before(got[i-1].End) {
			t.Errorf("%v overlaps the one before", b.Start)
		}
	}
	for d, sum := range day {
		if sum > 4*time.Hour {
			t.Errorf("%v on the %dth, want 4h at most", sum, d)
		}
	}
	// 2 topics and 5 to revise; 3 topics and 4 to revise.
	if n["MAT277"] != 7 || n["CSE407"] != 7 {
		t.Errorf("sittings = %v, want 7 each", n)
	}
}

func TestPlanWithoutTimeOrExams(t *testing.T) {
	exam := []study.Exam{{Code: "CSE407", Name: "Quiz 2", At: at(24, 9, 0)}}
	for name, got := range map[string][]study.Block{
		"no exams":        study.Plan(at(23, 9, 0), nil, evenings(3)),
		"no time":         study.Plan(at(23, 9, 0), exam, nil),
		"exam is over":    study.Plan(at(24, 10, 0), exam, evenings(3)),
		"20 minutes":      study.Plan(at(23, 9, 0), exam, []study.Window{{Start: at(23, 10, 0), End: at(23, 10, 20)}}),
		"months to go":    study.Plan(at(23, 9, 0), []study.Exam{{Code: "CSE407", At: at(23+40, 9, 0)}}, evenings(2)),
		"middle of night": study.Plan(at(23, 1, 0), exam, []study.Window{{Start: at(23, 1, 0), End: at(23, 6, 0)}}),
	} {
		if len(got) != 0 {
			t.Errorf("%s: planned %+v", name, got)
		}
	}
	if got := study.Plan(at(23, 9, 0), exam, evenings(1)); len(got) != 2 || got[0].What != "Revision" || got[0].Why != "Quiz 2 tomorrow" {
		t.Errorf("a quiz without topics or weight = %+v", got)
	}
}
