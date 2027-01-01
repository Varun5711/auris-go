package campus

import "time"

// Timetable is the schedule summary page.
type Timetable struct {
	Slots     []Slot   // empty before the timetable is out
	Dropped   []string // courses the student has left: they have no slots
	Cancelled []Cancelled
	ExamWeeks []ExamWeek
}

// Slot is one weekly class.
type Slot struct {
	Code      string
	Name      string
	Section   string
	Professor string
	Credits   float64
	Day       time.Weekday
	Start     string // "09:30"
	End       string
	From      time.Time // the first day it can fall on
	To        time.Time // the last, included
	Room      string
}

// Cancelled is one lecture that's off.
type Cancelled struct {
	Code  string
	Start time.Time
	End   time.Time
}

// ExamWeek is a stretch when a course has exams instead of classes.
type ExamWeek struct {
	Code string
	Kind string    // as written, "Mid Semester"
	From time.Time // midnight; zero, as To is, when the period isn't out
	To   time.Time // midnight, included
}

// Exam is one sitting.
type Exam struct {
	Code  string
	Kind  string    // "End semester" or "Mid semester"
	At    time.Time // midnight when only the day is out
	Venue string    // or empty
}
