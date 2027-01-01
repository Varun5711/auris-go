package gpa

import (
	"math"
	"slices"
	"strings"
	"unicode"

	"github.com/Varun5711/auris-go"
)

// Chase is a CGPA target and how it stands.
type Chase struct {
	NeededNow   float64 // this semester's SGPA
	NeededInTwo float64 // each, over this semester and one more as big
	Best        float64 // the highest CGPA possible after this semester, rounded down so that it can be reached
	Odds        Odds    // empty without courses: there is nothing to chase with yet. Marks can make it impossible
	Split       []Split // of the courses that aren't graded; empty when it can't be done
}

// Split is one course's share of the target.
type Split struct {
	Code    string
	Credits float64
	Grade   string
}

// Outcome is what a guess comes to.
type Outcome struct {
	Grades map[string]string // by course code; a course that wasn't guessed isn't here, nor one a letter leaves open
	SGPA   float64           // of the courses here and those graded
	CGPA   float64
}

// counted is the courses behind the CGPA: those with a grade point, for a pass has none. Of one that was repeated it's
// the best grade, once.
func counted(t campus.Transcript) []campus.Result {
	var out []campus.Result
	for _, s := range t.Semesters {
		for _, r := range s.Results {
			if r.Points == nil {
				continue
			}
			i := slices.IndexFunc(out, func(o campus.Result) bool { return r.Name != "" && oneCourse(o.Code, o.Name, r.Code, r.Name) })
			if i < 0 {
				out = append(out, r)
			} else if *r.Points > *out[i].Points {
				out[i] = r
			}
		}
	}
	return out
}

// oneCourse is whether two courses are one. AURIS gives some that differ the same code, and writes one's name in more than
// one way; a name that's only the code says nothing.
func oneCourse(code, name, other, called string) bool {
	flat := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, s)
	}
	unsaid := func(name string) bool { return name == "" || flat(name) == flat(code) }
	return code != "" && code == other && (unsaid(name) || unsaid(called) || flat(name) == flat(called))
}

// taken is whether a finished course is one of these, taken again.
func taken(r campus.Result, again []Course) bool {
	return slices.ContainsFunc(again, func(c Course) bool { return oneCourse(c.Code, c.Name, r.Code, r.Name) })
}

// behind is the grade points so far and the credits they're over, without those of courses being taken again: only
// their new grade will count.
func behind(t campus.Transcript, taking []Course) (points, credits float64) {
	cgpa, credits := CGPA(t)
	points = cgpa * credits
	for _, r := range counted(t) {
		if taken(r, taking) {
			points -= *r.Points * r.Credits
			credits -= r.Credits
		}
	}
	return points, credits
}

// CGPA is the CGPA and the credits behind it. AURIS prints two places, and a best worked out from 3.16 may be
// out of reach when it's really 3.155: so it's the exact mean of the grades, unless the two don't agree. Without any
// courses the credits are the printed total.
func CGPA(t campus.Transcript) (cgpa, credits float64) {
	sum, courses := 0.0, 0
	for _, s := range t.Semesters {
		courses += len(s.Results)
	}
	if courses == 0 {
		return t.CGPA, t.Credits
	}
	for _, r := range counted(t) {
		credits += r.Credits
		sum += *r.Points * r.Credits
	}
	if credits > 0 && math.Abs(sum/credits-t.CGPA) < 0.01 {
		return sum / credits, credits
	}
	return t.CGPA, credits
}

// down2 is a CGPA rounded down to two places. The bit added keeps 3.3 from coming out as 3.29.
func down2(v float64) float64 { return math.Floor(v*100+1e-6) / 100 }

// load is what this semester's courses can still bring: their credits, and the most grade points.
func load(courses []Course, scale float64) (credits, points float64) {
	for _, c := range courses {
		credits += c.Credits
		points += c.best(scale) * c.Credits
	}
	return credits, points
}

// scaleOf is the highest grade point, 4 when the transcript doesn't say.
func scaleOf(t campus.Transcript) float64 {
	if t.Scale == 0 {
		return 4
	}
	return t.Scale
}

// End is a CGPA target at graduation.
type End struct {
	ToGo   float64 // credits left in the degree, this semester's included; 0 when it isn't known or none are
	Needed float64 // the average over ToGo; 0 or less is safe
	Top    float64 // the highest CGPA possible by then, rounded down so that it can be reached; 0 when ToGo is
}

// ByEnd works out what a target takes over the rest of the degree. Extra credits in one requirement don't fill
// another. Every credit to come is taken as graded: a pass would leave fewer to raise the CGPA with.
func ByEnd(t campus.Transcript, target float64, courses []Course, degree []campus.Requirement) End {
	left := 0.0
	for _, r := range degree {
		left += max(0, r.Required-r.Completed)
	}
	if left == 0 {
		return End{}
	}
	scale := scaleOf(t)
	points, done := behind(t, courses)
	sem, best := load(courses, scale)
	left = max(left, sem) // what's taken this semester counts even when the degree asks for less
	return End{
		ToGo:   left,
		Needed: (target*(done+left) - points) / left,
		Top:    down2((points + best + scale*(left-sem)) / (done + left)),
	}
}

// NewChase works out what a target CGPA takes. The split gives each course a grade it can still get, raising
// the ones where the next grade is nearest.
func NewChase(t campus.Transcript, target float64, courses []Course) Chase {
	scale := scaleOf(t)
	points, done := behind(t, courses)
	sem, best := load(courses, scale)
	if sem == 0 {
		return Chase{Best: t.CGPA}
	}
	c := Chase{
		NeededNow:   (target*(done+sem) - points) / sem,
		NeededInTwo: (target*(done+2*sem) - points) / (2 * sem),
		Best:        down2((points + best) / (done + sem)),
	}
	cgpa, _ := CGPA(t)
	c.Odds = chaseOdds(c.NeededNow, cgpa, scale)
	if c.NeededNow*sem > best+slack {
		c.Odds = Impossible // whatever the SGPA looks like, the marks already in rule it out
	}
	if c.Odds != Impossible {
		c.Split = split(courses, c.NeededNow, sem)
	}
	return c
}

// best is the highest grade point the course can still end with. A letter for a mark is taken as all of its part:
// it rules nothing out.
func (c Course) best(scale float64) float64 {
	if c.Points != nil {
		return *c.Points
	}
	if len(c.Cutoffs) == 0 {
		return scale
	}
	_, _, rows := c.bare().stand()
	for _, r := range rows {
		if r.Odds != Impossible {
			return r.Points
		}
	}
	return 0
}

// chaseOdds compares the SGPA needed with the CGPA so far, on a scale of 4.
func chaseOdds(needed, cgpa, scale float64) Odds {
	up := (needed - cgpa) * 4 / scale
	switch {
	case needed > scale+slack:
		return Impossible
	case needed <= 0:
		return Done
	case up <= slack:
		return Easy
	case up <= 0.4:
		return Doable
	case up <= 0.8:
		return Hard
	}
	return Miracle
}

func split(courses []Course, needed, sem float64) []Split {
	rows, at := make([][]Needed, len(courses)), make([]int, len(courses))
	total := 0.0
	for i, c := range courses {
		if c.Points != nil {
			total += *c.Points * c.Credits
			continue
		}
		// Only what can still be had, down to what's already safe.
		_, _, r := c.bare().stand()
		r = slices.DeleteFunc(r, func(n Needed) bool { return n.Odds == Impossible })
		// An A+ that's worth no more than an A isn't asked for.
		for i := range slices.Backward(r) {
			if i > 0 && r[i-1].Points <= r[i].Points+slack {
				r = slices.Delete(r, i-1, i)
			}
		}
		if safe := slices.IndexFunc(r, func(n Needed) bool { return n.Odds == Done }); safe >= 0 {
			r = r[:safe+1]
		}
		if len(r) == 0 {
			continue
		}
		rows[i], at[i] = r, len(r)-1
		if j := slices.IndexFunc(r, func(n Needed) bool { return n.Points <= needed+slack }); j >= 0 {
			at[i] = j
		}
		total += r[at[i]].Points * c.Credits
	}
	for total < needed*sem-slack {
		next := -1
		for i := range courses {
			if at[i] > 0 && (next < 0 || rows[i][at[i]-1].Needed < rows[next][at[next]-1].Needed) {
				next = i
			}
		}
		if next < 0 {
			return nil // the marks already in rule it out
		}
		total += (rows[next][at[next]-1].Points - rows[next][at[next]].Points) * courses[next].Credits
		at[next]--
	}
	var out []Split
	for i, c := range courses {
		if len(rows[i]) > 0 {
			out = append(out, Split{c.Code, c.Credits, rows[i][at[i]].Grade})
		}
	}
	return out
}

// Try is the grades, SGPA and CGPA if everything pending in each course goes as guessed, in percent. A total
// under every cutoff is an F.
func Try(t campus.Transcript, courses []Course, guesses map[string]float64) Outcome {
	out := Outcome{Grades: map[string]string{}, CGPA: t.CGPA}
	var sum, credits float64
	var in []Course
	for _, c := range courses {
		if c.Points != nil {
			in = append(in, c)
			sum += *c.Points * c.Credits
			credits += c.Credits
			continue
		}
		p, ok := guesses[c.Code]
		if !ok || len(c.Cutoffs) == 0 {
			continue
		}
		c = c.bare()
		f, word, _ := c.stand()
		got, ok := c.gradeIf(f, word, p)
		if !ok {
			continue
		}
		in = append(in, c)
		out.Grades[c.Code] = got.Grade
		sum += got.Points * c.Credits
		credits += c.Credits
	}
	if credits > 0 {
		points, done := behind(t, in)
		out.SGPA, out.CGPA = sum/credits, (points+sum)/(done+credits)
	}
	return out
}
