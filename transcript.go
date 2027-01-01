package campus

// Transcript is every finished semester. A first-year's is empty.
type Transcript struct {
	CGPA      float64
	Scale     float64    // the highest grade point, 4
	Credits   float64    // as printed; it can have credits without a grade point
	Semesters []Semester // oldest first
}

// Semester is one on the transcript.
type Semester struct {
	Name    string // "Monsoon 2026"
	SGPA    float64
	CGPA    float64 // after it
	Results []Result
}

// Result is one finished course.
type Result struct {
	Code    string
	Name    string
	Credits float64
	Grade   string
	Points  *float64 // nil for anything but a letter: a pass has credits and is in no average
}
