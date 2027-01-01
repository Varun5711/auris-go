package campus

import "time"

// Attendance is one course's so far.
type Attendance struct {
	Code       string
	Present    int
	Absent     int
	Authorised int // not on the page: what's left of Total
	Total      int
	Percent    *float64 // AURIS's own; nil before the first class
}

// Status is how a class was marked.
type Status string

// How a class can be marked.
const (
	Present    Status = "present"
	Absent     Status = "absent"
	Authorised Status = "authorised" // on leave: some count it as present
)

// Record is one class that was held.
type Record struct {
	At     time.Time
	Status Status
}
