package campus

// Course is one course this semester, from the cards on the courses page.
type Course struct {
	Code      string
	Name      string
	Section   string // "Section 1", or empty
	Professor string // or empty
	Credits   float64
	CourseID  string // with SessionID, what the classes and outline pages are asked by
	SessionID string
}

// Outline is a course's outline page. Either part can be empty: not every professor fills in both.
type Outline struct {
	Parts  []Part
	Topics []Topic
}

// Part is one graded part of a course.
type Part struct {
	Component string  // "Other Components"
	Name      string  // "Quiz 1"
	Weight    float64 // 30 is 30%
}

// Topic is one row of the session plan.
type Topic struct {
	Session string // "1", or "1-4"
	Title   string
	Detail  string
	Reading string // what to read for it, as written: "Chapter 9"; empty when nothing is listed
	Dates   string // as written; often blank
}
