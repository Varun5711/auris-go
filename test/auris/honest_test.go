package auris_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/Varun5711/auris-go/auris"
)

func raw(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../pages/auris-" + name + ".html")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// swap changes one thing on a page, and fails when it isn't there to change.
func swap(t *testing.T, page, old, now string) string {
	t.Helper()
	if !strings.Contains(page, old) {
		t.Fatalf("no %q on the page", old)
	}
	return strings.Replace(page, old, now, 1)
}

// Absent from an exam is a 0, not a mark that's still to come.
func TestAbsentIsZero(t *testing.T) {
	marks, err := auris.ReadMarks(strings.NewReader(swap(t, raw(t, "marks"), ">17.5<", ">AB<")))
	if err != nil {
		t.Fatal(err)
	}
	if m := marks[0]; m.Scored == nil || *m.Scored != 0 || m.Max != 25 {
		t.Errorf("AB = %+v, want 0 of 25", m)
	}
}

// A section that's there and can't be read is a changed page, never "none".
func TestAHalfReadPageIsChanged(t *testing.T) {
	timetable, exams, attendance := raw(t, "timetable"), raw(t, "exams"), raw(t, "attendance")
	last := strings.LastIndex(exams, "Venue")
	for name, err := range map[string]error{
		"cancelled lectures": second(auris.ReadTimetable(strings.NewReader(swap(t, timetable, "Original Date", "Lecture Date")))),
		"exam weeks":         second(auris.ReadTimetable(strings.NewReader(swap(t, timetable, "Exam Type", "Exam")))),
		"an exam week":       second(auris.ReadTimetable(strings.NewReader(swap(t, timetable, "Sep 21, 2026 - Sep 27, 2026", "the last week of September")))),
		"mid-sem exams":      second(auris.ReadExams(strings.NewReader(exams[:last] + "Room" + exams[last+5:]))),
		"an attendance card": second(auris.ReadAttendance(strings.NewReader(swap(t, attendance, "CSE332<", "Networks<")))),
	} {
		if !errors.Is(err, auris.ErrChanged) {
			t.Errorf("%s: err = %v, want ErrChanged", name, err)
		}
	}
}

func second[T any](_ T, err error) error { return err }

// The same facts written another way.
func TestOtherSpellings(t *testing.T) {
	tt, err := auris.ReadTimetable(strings.NewReader(strings.ReplaceAll(raw(t, "timetable"), "Sep 21, 2026", "September 21, 2026")))
	if err != nil || tt.ExamWeeks[0].From.Format("2006-01-02") != "2026-09-21" {
		t.Errorf("a long month: %+v, %v", tt.ExamWeeks[:min(1, len(tt.ExamWeeks))], err)
	}
	for text, want := range map[string]string{"02:00 - 05:00 PM": "14:00", "11:00 - 01:00 PM": "11:00", "12:00 - 03:00 PM": "12:00", "2:00 PM": "14:00", "10:00 AM - 01:00 PM": "10:00"} {
		exams, err := auris.ReadExams(strings.NewReader(swap(t, raw(t, "exams"), "02:00 PM", text)))
		if err != nil {
			t.Errorf("%q: %v", text, err)
			continue
		}
		for _, e := range exams {
			if e.Code == "CSE407" && e.Kind == "End semester" && e.At.Format("15:04") != want {
				t.Errorf("%q = %s, want %s", text, e.At.Format("15:04"), want)
			}
		}
	}
	a, err := auris.ReadAttendance(strings.NewReader(swap(t, raw(t, "attendance"), "CSE332<", "CSE332 L<")))
	if err != nil || len(a) != 9 || a[3].Code != "CSE332L" {
		t.Errorf("a lab's card: %d courses, %v", len(a), err)
	}
}

// A course the student dropped has no classes.
func TestDroppedCourse(t *testing.T) {
	tt, err := auris.ReadTimetable(strings.NewReader(swap(t, raw(t, "timetable"), "Registered", "Dropped")))
	if err != nil || len(tt.Dropped) != 1 || tt.Dropped[0] != "CSE407" {
		t.Fatalf("dropped = %v, %v", tt.Dropped, err)
	}
	for _, s := range tt.Slots {
		if s.Code == "CSE407" {
			t.Errorf("still has %+v", s)
		}
	}
}
