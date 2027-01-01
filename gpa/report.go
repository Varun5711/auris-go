package gpa

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/Varun5711/auris-go"
)

// Report is one past semester.
type Report struct {
	Name     string
	SGPA     float64
	CGPA     float64
	Credits  float64
	Change   float64 // from the SGPA before; 0 for the first
	Results  []campus.Result
	Best     string   // course code, or empty
	Worst    string   // course code, or empty when every grade is the same
	Attended *float64 // nil when it wasn't read
}

// Area is the mean grade point in one subject area.
type Area struct {
	Name    string // "CSE"
	Points  float64
	Courses int
}

// Reports is every semester, newest first. attended is percent by semester name, and can be nil.
func Reports(t campus.Transcript, attended map[string]float64) []Report {
	var out []Report
	for i, s := range t.Semesters {
		r := Report{Name: s.Name, SGPA: s.SGPA, CGPA: s.CGPA, Results: s.Results}
		if i > 0 {
			r.Change = s.SGPA - t.Semesters[i-1].SGPA
		}
		if p, ok := attended[s.Name]; ok {
			r.Attended = &p
		}
		var graded []campus.Result
		for _, c := range s.Results {
			r.Credits += c.Credits
			if c.Points != nil {
				graded = append(graded, c)
			}
		}
		if len(graded) > 0 {
			// Of equal grades, the bigger course.
			best := slices.MaxFunc(graded, func(a, b campus.Result) int {
				return cmp.Or(cmp.Compare(*a.Points, *b.Points), cmp.Compare(a.Credits, b.Credits))
			})
			worst := slices.MinFunc(graded, func(a, b campus.Result) int {
				return cmp.Or(cmp.Compare(*a.Points, *b.Points), cmp.Compare(b.Credits, a.Credits))
			})
			r.Best = best.Code
			if *worst.Points < *best.Points {
				r.Worst = worst.Code
			}
		}
		out = append(out, r)
	}
	slices.Reverse(out)
	return out
}

// graded is one course with a grade point, and the semester it was in.
type graded struct {
	campus.Result
	term string // "Monsoon"
	sem  int
	load float64 // the semester's credits
}

func gradedOf(t campus.Transcript) []graded {
	var out []graded
	for i, s := range t.Semesters {
		load := 0.0
		for _, r := range s.Results {
			load += r.Credits
		}
		term, _, _ := strings.Cut(s.Name, " ")
		for _, r := range s.Results {
			if r.Points != nil {
				out = append(out, graded{r, term, i, load})
			}
		}
	}
	return out
}

const (
	enough = 4    // courses on each side before it's a habit
	gap    = 0.25 // grade points apart, of 4, before it's worth saying
)

// Patterns is habits the transcript shows, each with at least 4 courses on both sides. They're what tends to
// go together, never why.
func Patterns(t campus.Transcript) []string {
	all := gradedOf(t)
	apart := gap
	if t.Scale > 0 {
		apart = gap * t.Scale / 4
	}
	var out []string
	// say compares the courses that fit with the rest, and says whichever side is ahead.
	say := func(fits func(graded) bool, ahead, behind string) {
		var a, b []graded
		for _, g := range all {
			if fits(g) {
				a = append(a, g)
			} else {
				b = append(b, g)
			}
		}
		if len(a) < enough || len(b) < enough {
			return
		}
		x, y := mean(a), mean(b)
		if x-y >= apart && ahead != "" {
			out = append(out, fmt.Sprintf("%s: %.2f on average, against %.2f in the rest.", ahead, x, y))
		} else if y-x >= apart && behind != "" {
			out = append(out, fmt.Sprintf("%s: %.2f on average, against %.2f in the rest.", behind, y, x))
		}
	}
	for _, a := range Areas(t) {
		say(func(g graded) bool { return areaOf(g.Code) == a.Name }, "You tend to do better in "+a.Name+" courses", "")
	}
	say(func(g graded) bool { return g.Credits >= 4 }, "You tend to do better in courses of 4 credits or more", "You tend to do better in courses under 4 credits")
	say(func(g graded) bool { return g.term == "Winter" }, "Your Winter semesters tend to go better", "Your semesters outside Winter tend to go better")
	say(func(g graded) bool { return g.load >= 20 }, "Your fuller semesters, 20 credits or more, tend to go better", "Your lighter semesters, under 20 credits, tend to go better")
	if n := len(t.Semesters); n >= 4 {
		say(func(g graded) bool { return g.sem >= n-2 }, "Your last two semesters are ahead of the ones before", "")
	}
	return out
}

func mean(gs []graded) float64 {
	sum := 0.0
	for _, g := range gs {
		sum += *g.Points
	}
	return sum / float64(len(gs))
}

// areaOf is the letters of a course code: "CSE".
func areaOf(code string) string {
	if i := strings.IndexAny(code, "0123456789"); i > 0 {
		return code[:i]
	}
	return code
}

// Areas is the mean grade point by subject area, best first.
func Areas(t campus.Transcript) []Area {
	by := map[string][]graded{}
	for _, g := range gradedOf(t) {
		by[areaOf(g.Code)] = append(by[areaOf(g.Code)], g)
	}
	out := make([]Area, 0, len(by))
	for name, gs := range by {
		out = append(out, Area{name, mean(gs), len(gs)})
	}
	slices.SortFunc(out, func(a, b Area) int {
		return cmp.Or(cmp.Compare(b.Points, a.Points), cmp.Compare(b.Courses, a.Courses), cmp.Compare(a.Name, b.Name))
	})
	return out
}
