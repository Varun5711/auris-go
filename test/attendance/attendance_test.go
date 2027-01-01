package attendance_test

import (
	"math"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/attendance"
	"github.com/Varun5711/auris-go/auris"
)

var rule = attendance.Rule{Required: 75}

func on(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02", s, campus.India)
	if err != nil {
		panic(err)
	}
	return t
}

// timetable is the invented student's.
func timetable(t *testing.T) campus.Timetable {
	t.Helper()
	f, err := os.Open("../pages/auris-timetable.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, err := auris.ReadTimetable(f)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestStand(t *testing.T) {
	for _, c := range []struct {
		name                   string
		present, absent, total int
		ahead                  int
		budget, left, recover  int
		verdict                attendance.Verdict
	}{
		{"41 of 54 is safe with none left", 41, 13, 54, 0, 13, 0, 0, attendance.No},
		{"one more class doesn't buy a skip", 41, 13, 54, 1, 13, 0, 0, attendance.No},
		{"below, with 3 in a row to be back", 6, 3, 9, 3, 2, 0, 3, attendance.No},
		{"exactly 75%", 39, 13, 52, 0, 13, 0, 0, attendance.No},
		{"the last one", 17, 6, 23, 6, 7, 1, 1, attendance.Last},
		{"three left", 11, 0, 11, 3, 3, 3, 0, attendance.Pricey},
		{"plenty", 29, 3, 32, 9, 10, 7, 0, attendance.Free},
		{"before the first class", 0, 0, 0, 30, 7, 7, 0, attendance.Free},
		{"no classes at all", 0, 0, 0, 0, 0, 0, 0, attendance.Unknown},
	} {
		s := attendance.Stand(campus.Attendance{Present: c.present, Absent: c.absent, Total: c.total}, c.ahead, rule)
		if s.Budget != c.budget || s.Left != c.left || s.Recover != c.recover || s.Verdict() != c.verdict {
			t.Errorf("%s: budget %d, left %d, recover %d, %s; want %d, %d, %d, %s", c.name, s.Budget, s.Left, s.Recover, s.Verdict(), c.budget, c.left, c.recover, c.verdict)
		}
	}
	if p := attendance.Stand(campus.Attendance{Present: 41, Absent: 13, Total: 54}, 0, rule).AfterSkipping(0); math.Round(p*100) != 7593 {
		t.Errorf("41 of 54 = %.2f%%, want 75.93%%", p)
	}
}

// Recover is the fewest classes that get there: one less doesn't.
func TestRecoverIsTheFewest(t *testing.T) {
	for held := 1; held <= 60; held++ {
		for present := range held {
			s := attendance.Stand(campus.Attendance{Present: present, Absent: held - present, Total: held}, 0, rule)
			ok := func(n int) bool { return 4*(present+n) >= 3*(held+n) }
			if !ok(s.Recover) || s.Recover > 0 && ok(s.Recover-1) {
				t.Fatalf("%d of %d: recover %d isn't the fewest", present, held, s.Recover)
			}
		}
	}
}

// Missing spends skips and goes under 0; going to a class never earns one.
func TestSteps(t *testing.T) {
	s := attendance.Stand(campus.Attendance{Present: 17, Absent: 6, Total: 23}, 6, rule) // 1 left
	for n, want := range []attendance.Step{{Percent: 100 * 17.0 / 23, Left: 1}, {Percent: 100 * 17.0 / 24, Left: 0}, {Percent: 100 * 17.0 / 25, Left: -1}} {
		if got := s.Miss(n); got != want {
			t.Errorf("miss %d = %+v, want %+v", n, got, want)
		}
	}
	if got, want := s.Attend(2), (attendance.Step{Percent: 100 * 19.0 / 25, Left: 1}); got != want {
		t.Errorf("attend 2 = %+v, want %+v", got, want)
	}
	if got := attendance.Stand(campus.Attendance{}, 30, rule); got.Attend(0).Percent != 0 || got.Attend(1).Percent != 100 || got.Miss(1).Percent != 0 {
		t.Errorf("before the first class: %+v, %+v, %+v", got.Attend(0), got.Attend(1), got.Miss(1))
	}
}

func TestAuthorisedAndFullAttendance(t *testing.T) {
	a := campus.Attendance{Present: 18, Absent: 4, Authorised: 1, Total: 23}
	if s := attendance.Stand(a, 6, rule); s.Used != 5 || s.Left != 2 {
		t.Errorf("used %d, left %d; want 5, 2", s.Used, s.Left)
	}
	if s := attendance.Stand(a, 6, attendance.Rule{Required: 75, AuthorisedCount: true}); s.Used != 4 || s.Left != 3 || s.Attended != 19 {
		t.Errorf("counted: used %d, left %d, attended %d; want 4, 3, 19", s.Used, s.Left, s.Attended)
	}
	if s := attendance.Stand(a, 6, attendance.Rule{Required: 100}); s.Recover != 7 || s.Reach >= 100 {
		t.Errorf("100%% after an absence: recover %d, reach %v; want more than the 6 left", s.Recover, s.Reach)
	}
	if s := attendance.Guess(campus.Attendance{Present: 5, Total: 5}, 3, rule); !s.Estimate || s.Planned != 30 {
		t.Errorf("guess = %+v, want 30 planned", s)
	}
}

// From the timetable: no classes on holidays or in the exam week, and cancelled ones aren't counted.
func TestClassesAhead(t *testing.T) {
	tt := timetable(t)
	diwali := []attendance.Holiday{{Date: on("2026-11-09"), Name: "Diwali"}}
	got := attendance.Ahead(attendance.Classes(tt, diwali, on("2026-11-01"), on("2026-11-30")), on("2026-11-01"))
	for code, want := range map[string]int{"CSE407": 1, "MGT111": 6, "MAT277": 4, "HST160": 2} {
		if got[code] != want {
			t.Errorf("%s has %d ahead, want %d", code, got[code], want)
		}
	}
	if c := attendance.Classes(tt, nil, on("2026-09-21"), on("2026-09-27")); len(c) != 0 {
		t.Errorf("%d classes in the exam week", len(c))
	}
	wed := attendance.Classes(tt, nil, on("2026-11-04"), on("2026-11-04"))
	if len(wed) != 3 || !wed[1].Cancelled || wed[1].Code != "MAT277" {
		t.Errorf("Wednesday = %+v, want MAT277 cancelled between two", wed)
	}
}

func TestSkippableAndGaps(t *testing.T) {
	week := attendance.Classes(timetable(t), nil, on("2026-11-03"), on("2026-11-06"))
	got := attendance.Skippable(week, map[string]attendance.Standing{"CSE350": {Left: 1}, "CSE407": {}})
	if len(got) != 1 || got[0].Code != "CSE350" || got[0].Start.Weekday() != time.Tuesday {
		t.Errorf("skippable = %+v, want only Tuesday's CSE350", got)
	}
	gaps := attendance.Gaps(week, on("2026-11-04"), "09:00", "18:00")
	var free time.Duration
	for _, g := range gaps {
		free += g.End.Sub(g.Start)
	}
	if len(gaps) != 3 || free != 6*time.Hour {
		t.Errorf("Wednesday's gaps = %v, %v free; want 3 and 6h", gaps, free)
	}
}

func TestWorst(t *testing.T) {
	f, err := os.Open("../pages/auris-classes-101.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	records, err := auris.ReadClasses(f)
	if err != nil {
		t.Fatal(err)
	}
	if w := attendance.Worst(records); w == nil || *w != (attendance.SlotScore{Day: time.Tuesday, Start: "09:30", Held: 11, Skipped: 7}) {
		t.Errorf("worst = %+v, want Tuesday 09:30, 7 of 11", w)
	}
	if w := attendance.Worst(records[:3]); w != nil {
		t.Errorf("worst of 3 classes = %+v, want none", w)
	}
}

// ENR215 is on Saturdays, so a weekend is Sunday alone: a holiday on Monday or Tuesday is 3 days for one day
// of classes, and one on Wednesday isn't worth it.
func TestBreaks(t *testing.T) {
	tt := timetable(t)
	hs := []attendance.Holiday{{Date: on("2026-10-20"), Name: "Dussehra"}, {Date: on("2026-09-14"), Name: "Ganesh Chaturthi"}, {Date: on("2026-10-07"), Name: "A Wednesday"}}
	from, to := on("2026-09-01"), on("2026-11-20")
	st := map[string]attendance.Standing{"CSE407": {Budget: 13, Used: 13}}
	got := attendance.Breaks(attendance.Classes(tt, hs, from, to), hs, st, from, to, func(time.Time) bool { return false })
	if len(got) != 2 {
		t.Fatalf("%d breaks, want 2: %+v", len(got), got)
	}
	if b := got[0]; b.Days != 3 || !b.From.Equal(on("2026-09-12")) || len(b.Costs) != 1 || b.Costs[0].Code != "ENR215" {
		t.Errorf("Ganesh Chaturthi = %+v, want Saturday to Monday for ENR215", b)
	}
	if b := got[1]; b.Days != 3 || !b.From.Equal(on("2026-10-18")) || b.Why != "Dussehra on Tuesday" || len(b.Costs) != 4 || b.Costs[0].LeftAfter != -1 {
		t.Errorf("Dussehra = %+v", b)
	}
}

// A habit is 3 skips or more of one weekly class, and a third of them or more; its classes are oldest first.
func TestHabitOf(t *testing.T) {
	friday := on("2026-08-07").Add(9*time.Hour + 30*time.Minute)
	list := func(marks string) []campus.Record {
		var out []campus.Record
		for i, m := range marks {
			out = append(out, campus.Record{At: friday.AddDate(0, 0, 7*i), Status: map[rune]campus.Status{'p': campus.Present, 'a': campus.Absent, 'x': campus.Authorised}[m]})
		}
		slices.Reverse(out) // a page can be newest first
		return out
	}
	for marks, want := range map[string]string{"apappapap": "apappapap", "aappppppp": "", "aaapppppp": "aaapppppp", "aaappppppp": "", "aaxxpp": "", "aaaxxx": "aaappp", "": ""} {
		got := ""
		if h := attendance.HabitOf(list(marks)); h != nil {
			for _, skipped := range h.Classes {
				got += map[bool]string{true: "a", false: "p"}[skipped]
			}
			if h.Day != time.Friday || h.Start != "09:30" || h.Held != len(marks) {
				t.Errorf("%s: %+v", marks, h)
			}
		}
		if got != want {
			t.Errorf("%q = %q, want %q", marks, got, want)
		}
	}
}
