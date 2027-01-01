package attendance_test

import (
	"testing"
	"time"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/attendance"
)

// Under the requirement today is never "plenty", however much of the semester is left.
func TestUnderTheLineIsNeverFree(t *testing.T) {
	s := attendance.Stand(campus.Attendance{Present: 1, Absent: 3, Total: 4}, 41, attendance.Rule{Required: 75})
	if s.Left <= 3 || s.Recover == 0 || s.Verdict() != attendance.Pricey {
		t.Errorf("%+v is %s, want pricey", s, s.Verdict())
	}
}

// Some classes still to come won't be held, so one in twenty isn't counted on. What's shown and what can be
// recovered still go by the timetable.
func TestBudgetKeepsAMargin(t *testing.T) {
	for ahead, want := range map[int]int{0: 10, 1: 10, 20: 14, 21: 14, 40: 19} {
		if s := attendance.Stand(campus.Attendance{Present: 40, Total: 40}, ahead, attendance.Rule{Required: 75}); s.Budget != want || s.Planned != 40+ahead || s.Reach != 100 {
			t.Errorf("%d ahead: %+v, want a budget of %d", ahead, s, want)
		}
	}
}

// Exam days are never free, not even as the day off that makes a long weekend.
func TestBreaksLeaveExamsAlone(t *testing.T) {
	at := func(d int) time.Time {
		return time.Date(2026, 10, d, 0, 0, 0, 0, time.FixedZone("Asia/Kolkata", 19_800))
	}
	holidays := []attendance.Holiday{{Date: at(2), Name: "Gandhi Jayanti"}} // a Friday
	if got := attendance.Breaks(nil, holidays, nil, at(1), at(9), func(time.Time) bool { return true }); len(got) != 0 {
		t.Errorf("breaks in an exam week = %+v, want none", got)
	}
	monday := func(d time.Time) bool { return d.Equal(at(5)) }
	for _, b := range attendance.Breaks(nil, holidays, nil, at(1), at(9), monday) {
		if !b.To.Before(at(5)) {
			t.Errorf("break %+v runs into Monday's exam", b)
		}
	}
}
