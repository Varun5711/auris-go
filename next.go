package campus

import "time"

// NextSemester is what the student is registered for in the semester to come, before its timetable is out.
type NextSemester struct {
	Session string     // "Winter 2027"; empty when the page names none
	Courses []Enrolled // empty before registration
}

// Enrolled is one course of it.
type Enrolled struct {
	Code    string
	Name    string
	Section string // "Section 1", or empty
	Credits float64
	Slots   []Slot    // empty until it has a time. They have no room or professor
	Exam    time.Time // the end-semester exam; zero until it's scheduled, midnight when only its day is out
}
