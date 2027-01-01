package campus

import "time"

// DueKind is what's due.
type DueKind string

// What can be due.
const (
	DueAssignment DueKind = "assignment" // handed in
	DueQuiz       DueKind = "quiz"       // when it closes
	DueProject    DueKind = "project"    // a part of one too
	DueInClass    DueKind = "in-class"   // done in the room, not homework
	DueOther      DueKind = "other"      // nothing that says which
)

// Deadline is one thing due.
type Deadline struct {
	ID     int64 // Moodle's event, the same every sync
	Title  string
	Code   string // the course code, or empty when the course's name has none
	Course string // Moodle's own short name for the course
	Kind   DueKind
	Due    time.Time
	URL    string // https only, or empty
}
