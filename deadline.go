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

// Work is what Moodle says about handing something in.
type Work string

// What Moodle can say. It says nothing about a quiz.
const (
	WorkUnknown Work = ""        // it doesn't say
	WorkOpen    Work = "open"    // it takes work, and hasn't got the student's; a draft is no more than that
	WorkIn      Work = "in"      // handed in
	WorkNowhere Work = "nowhere" // it takes nothing for this one: it's done in the room, or isn't taken any more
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
	Work   Work
	Opens  time.Time // when a quiz can be started; zero when the month doesn't say
}
