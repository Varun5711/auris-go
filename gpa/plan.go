package gpa

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/Varun5711/auris-go"
)

// Ahead is a semester to come. Credits can be more than its courses': the rest aren't picked yet.
type Ahead struct {
	Credits float64
	Courses []Course
	SGPA    *float64 // set by the student; nil is one that takes up what's left
}

// Road is what a CGPA at graduation takes of each semester ahead.
type Road struct {
	Each   []float64 // the SGPA of each: the student's where set, and kept to what can be done
	Least  []float64 // the goal is out of reach with less, however good the others are; rounded up
	Most   []float64 // the most each can still be, rounded down
	Needed float64   // the average over all of them; over the scale can't be done
	Top    float64   // the highest CGPA still possible, rounded down
	Points float64   // grade points so far, what repeating brings too
	ToGet  float64   // grade points the goal still takes
	Done   float64   // credits behind the CGPA, without those being taken again
	Finish float64   // the CGPA with each as it's here, rounded down
}

// NewRoad works out the way to a goal. Semesters that aren't set share what's left equally, up to what each can
// still be. repeats is the grade points hoped for in a finished course, by its code: the best one counts, and its
// credits once. One that's being taken again this semester is counted from this semester.
func NewRoad(t campus.Transcript, goal float64, ahead []Ahead, repeats map[string]float64) Road {
	scale := scaleOf(t)
	var taking []Course
	for _, a := range ahead {
		taking = append(taking, a.Courses...)
	}
	points, done := behind(t, taking)
	for _, r := range counted(t) {
		if hope, again := repeats[r.Code]; again && !taken(r, taking) {
			points += max(0, hope-*r.Points) * r.Credits
		}
	}
	left, best := 0.0, 0.0
	most := make([]float64, len(ahead))
	for i, a := range ahead {
		credits, top := load(a.Courses, scale)
		most[i] = scale
		if credits > 0 && a.Credits > 0 {
			most[i] = (top + scale*max(0, a.Credits-credits)) / max(a.Credits, credits)
		}
		left += a.Credits
		best += most[i] * a.Credits
	}
	n := len(ahead)
	road := Road{Done: done, Points: points, ToGet: goal*(done+left) - points, Each: make([]float64, n), Least: make([]float64, 0, n), Most: make([]float64, 0, n)}
	if done+left > 0 {
		road.Top = down2((points + best) / (done + left))
	}
	if left == 0 {
		road.Least, road.Most = road.Least[:n], road.Most[:n]
		return road
	}
	road.Needed = road.ToGet / left

	rest, open := road.ToGet, []int{}
	for i, a := range ahead {
		road.Most = append(road.Most, down2(most[i]))
		least := 0.0
		if a.Credits > 0 {
			least = min(most[i], max(0, (road.ToGet-best+most[i]*a.Credits)/a.Credits))
		}
		road.Least = append(road.Least, up2(least))
		if a.SGPA == nil {
			open = append(open, i)
			continue
		}
		if len(ahead) == 1 {
			least = 0 // nothing else can make up for it, so it's only asked where it ends
		}
		road.Each[i] = min(max(*a.SGPA, least), most[i])
		rest -= road.Each[i] * a.Credits
	}
	// One that can't be as high as the others need gives the rest of it to them.
	slices.SortStableFunc(open, func(i, j int) int { return cmp.Compare(most[i], most[j]) })
	for k, i := range open {
		credits := 0.0
		for _, j := range open[k:] {
			credits += ahead[j].Credits
		}
		if credits > 0 {
			road.Each[i] = min(max(0, rest/credits), most[i])
		}
		rest -= road.Each[i] * ahead[i].Credits
	}
	sum := points
	for i, a := range ahead {
		sum += road.Each[i] * a.Credits
	}
	road.Finish = down2(sum / (done + left))
	return road
}

// up2 is an average rounded up to two places, so that it's enough.
func up2(v float64) float64 { return math.Ceil(v*100-1e-6) / 100 }

// Share gives each course a grade so that together they come to at least an average, as in NewChase. It's nil when
// the marks already rule it out.
func Share(courses []Course, average float64) []Split {
	credits := 0.0
	for _, c := range courses {
		credits += c.Credits
	}
	return split(courses, average, credits)
}

// Possible is the grades a course can still end with, best first, without an A+ that's worth no more than an A.
func (c Course) Possible() []Cutoff {
	_, _, rows := c.bare().stand()
	var out []Cutoff
	for _, r := range rows {
		if r.Odds == Impossible {
			continue
		}
		if n := len(out); n > 0 && out[n-1].Points <= r.Points+slack {
			out = out[:n-1]
		}
		out = append(out, Cutoff{Grade: r.Grade, Points: r.Points})
		if r.Odds == Done {
			break
		}
	}
	return out
}

const lifts = 4 // more to repeat than that is a semester of its own

// Lifts is the finished courses that would move the CGPA most if taken again: under a B, the most points to gain
// first.
func Lifts(t campus.Transcript, taking []Course) []campus.Result {
	scale := scaleOf(t)
	all := counted(t)
	out := slices.DeleteFunc(slices.Clone(all), func(r campus.Result) bool {
		twin := func(o campus.Result) bool { return o.Code == r.Code && !oneCourse(o.Code, o.Name, r.Code, r.Name) } // which of the two isn't told by a code
		return *r.Points >= 0.75*scale-slack || taken(r, taking) || slices.ContainsFunc(all, twin)
	})
	slices.SortStableFunc(out, func(a, b campus.Result) int {
		return cmp.Compare((scale-*b.Points)*b.Credits, (scale-*a.Points)*a.Credits)
	})
	return out[:min(len(out), lifts)]
}

// Length is how many semesters a degree is, by the student handbook of 2026-27: four years for an honours degree of
// 167 credits or more, five for the ones of 200 that end with a master's. 0 is one it doesn't say, such as a
// master's alone. Older batches have fewer credits in the same four years.
func Length(required float64) int {
	switch {
	case required >= 190:
		return 10
	case required >= 120:
		return 8
	}
	return 0
}

// regular is whether a semester is one of the degree's: a summer term is extra.
func regular(name string) bool {
	return strings.HasPrefix(name, "Monsoon ") || strings.HasPrefix(name, "Winter ")
}

// After is the regular semester that comes after one: "Winter 2027" after "Monsoon 2026".
func After(name string) string {
	term, y, _ := strings.Cut(name, " ")
	year, err := strconv.Atoi(y)
	if err != nil {
		return ""
	}
	if term == "Monsoon" {
		return "Winter " + strconv.Itoa(year+1)
	}
	return "Monsoon " + y
}

// Count is how many regular semesters there are from one to another, both included. From a summer it's one more: the
// summer itself.
func Count(from, to string) int {
	a, b := place(from), place(to)
	if a < 0 || b < 0 {
		return 0
	}
	extra := 0
	if !regular(from) {
		extra, a = 1, place(After(from))
	}
	return max(0, b-a+1) + extra
}

// place orders the regular semesters: "Winter 2027" is one before "Monsoon 2027".
func place(name string) int {
	term, y, _ := strings.Cut(name, " ")
	year, err := strconv.Atoi(y)
	if err != nil {
		return -1
	}
	if term == "Monsoon" {
		return 2*year + 1
	}
	return 2 * year
}

// Last is the last semester of a degree that's so many long, from the first regular one of these.
func Last(names []string, length int) string {
	i := slices.IndexFunc(names, regular)
	if i < 0 || length <= 0 {
		return ""
	}
	last := names[i]
	for range length - 1 {
		last = After(last)
	}
	return last
}
