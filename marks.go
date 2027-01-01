package campus

import "time"

// Mark is one row of the marks page.
type Mark struct {
	Code      string
	Name      string
	Type      string    // "Mid Semester Examination"
	Component string    // "Quiz 1"
	Scored    *float64  // nil until it's out, or when it's a Word; 0 when Absent
	Max       float64   // 0 when a Word's isn't a number
	Word      string    // a letter grade as written, "A-": it's out, and nobody knows what it's worth
	Absent    bool      // written "AB": it counts as 0 and won't be marked later
	Check     time.Time // midnight on the verification deadline, the last day to say it's wrong; zero when it isn't known
}

// Out is whether the professor has marked it.
func (m Mark) Out() bool { return m.Scored != nil || m.Word != "" }

// Score is "35.5/40".
type Score struct {
	Got float64
	Max float64
}

// Grade is one row of the grades page.
type Grade struct {
	Code       string
	Name       string
	Credits    float64
	EndSem     *Score // nil until it's out, as are the rest
	MidSem     *Score
	Other      *Score
	Total      *Score
	Interim    string   // before the attendance drop, or empty
	Attendance *float64 // 74.5 is 74.5%
	Drop       string   // what attendance took, as written, "1"; empty when it took nothing
	Final      string   // after the attendance drop; empty until the course is graded
	Points     *float64 // nil without a Final, and for a pass
}

// GradeItem is one row of a course's grade page. It's what Moodle says: AURIS's marks are the ones that count.
type GradeItem struct {
	Kind     string   // "Quiz", as written, or empty
	Name     string   // "Quiz 1"
	Total    bool     // a sum of other items, the course total included
	Scored   *float64 // out of Max; nil when it isn't graded yet, or Word is set
	Word     string   // a grade that isn't points, as written: "Good" or "85 %"
	Max      *float64 // nil when it isn't known, as are the rest
	Weight   *float64 // 25 is 25%
	Percent  *float64 // 85 is 85%
	Share    *float64 // of the course total, in percent
	Feedback string   // the professor's words, to 500 characters. Show it as text: it may have a "<" they typed
}
