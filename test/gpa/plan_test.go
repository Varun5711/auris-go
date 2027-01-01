package gpa_test

import (
	"math"
	"slices"
	"testing"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/gpa"
)

// sixDone is six semesters of an invented degree: 351.81 grade points over 124 credits, 2.84. Two of its courses are
// ones to repeat: a D over 3 credits and a C over 4.
func sixDone() campus.Transcript {
	t := campus.Transcript{Scale: 4}
	for i, s := range []struct {
		name    string
		credits float64
		sgpa    float64
	}{{"Monsoon 2023", 21, 2.61}, {"Winter 2024", 21, 2.7}, {"Monsoon 2024", 21, 2.92}, {"Winter 2025", 21, 2.78}, {"Monsoon 2025", 20, 2.95}, {"Winter 2026", 20, 3.08}} {
		sem := campus.Semester{Name: s.name, SGPA: s.sgpa}
		rest, points := s.credits, s.credits*s.sgpa
		if i == 0 {
			sem.Results = []campus.Result{{Code: "MAT101", Name: "Linear Algebra", Credits: 3, Grade: "D", Points: new(1.7)}, {Code: "CSE102", Name: "Data Structures", Credits: 4, Grade: "C", Points: new(2.0)}}
			rest, points = rest-7, points-3*1.7-4*2
		}
		sem.Results = append(sem.Results, campus.Result{Code: "ALL10" + s.name[len(s.name)-1:] + s.name[:1], Name: s.name, Credits: rest, Points: new(points / rest)})
		t.Semesters = append(t.Semesters, sem)
	}
	t.CGPA = 2.84
	return t
}

// The numbers are worked out by hand: 3.00 over 167 credits is 501 points, 149.19 more over 43 credits.
func TestRoad(t *testing.T) {
	two := []gpa.Ahead{{Credits: 22}, {Credits: 21}}
	set := func(first float64) []gpa.Ahead { return []gpa.Ahead{{Credits: 22, SGPA: &first}, {Credits: 21}} }
	for _, c := range []struct {
		what    string
		goal    float64
		ahead   []gpa.Ahead
		repeats map[string]float64
		needed  float64
		each    []float64
		top     float64
	}{
		{"both the same", 3, two, nil, 149.19 / 43, []float64{149.19 / 43, 149.19 / 43}, 3.13},
		{"one set", 3, set(3.3), nil, 149.19 / 43, []float64{3.3, (149.19 - 72.6) / 21}, 3.13},
		{"set too low", 3, set(1), nil, 149.19 / 43, []float64{(149.19 - 84) / 22, 4}, 3.13},
		{"out of reach", 3.4, two, nil, (3.4*167 - 351.81) / 43, []float64{4, 4}, 3.13},
		{"two repeated", 3, two, map[string]float64{"MAT101": 3.3, "CSE102": 3.7}, (149.19 - 4.8 - 6.8) / 43, []float64{137.59 / 43, 137.59 / 43}, 3.2},
		{"repeated for less", 3, two, map[string]float64{"MAT101": 1}, 149.19 / 43, []float64{149.19 / 43, 149.19 / 43}, 3.13},
		{"already there", 1, two, nil, (167 - 351.81) / 43, []float64{0, 0}, 3.13},
	} {
		r := gpa.NewRoad(sixDone(), c.goal, c.ahead, c.repeats)
		if math.Abs(r.Needed-c.needed) > 1e-6 || math.Abs(r.Top-c.top) > 1e-9 {
			t.Errorf("%s: needed %v, top %v; want %v, %v", c.what, r.Needed, r.Top, c.needed, c.top)
		}
		for i, want := range c.each {
			if math.Abs(r.Each[i]-want) > 1e-6 {
				t.Errorf("%s: semester %d = %v, want %v", c.what, i, r.Each[i], want)
			}
		}
	}
}

// A last semester that's set has nothing to make up for it: the finish says where that ends.
func TestRoadLastSemester(t *testing.T) {
	r := gpa.NewRoad(sixDone(), 3, []gpa.Ahead{{Credits: 43, SGPA: new(3.29)}}, nil)
	if want := down2((351.81 + 3.29*43) / 167); r.Each[0] != 3.29 || r.Finish != want {
		t.Errorf("each = %v, finish = %v; want 3.29 and %v", r.Each, r.Finish, want)
	}
	if r := gpa.NewRoad(sixDone(), 3, []gpa.Ahead{{Credits: 22}, {Credits: 21}}, nil); r.Finish != 3 {
		t.Errorf("finish = %v, want the goal", r.Finish)
	}
}

// Marks that are out can keep this semester down: then the next one has to be higher, and the most is lower.
func TestRoadKeepsToTheMarks(t *testing.T) {
	r := gpa.NewRoad(sixDone(), 3, []gpa.Ahead{{Credits: 22, Courses: []gpa.Course{{Code: "A", Credits: 22, Points: new(3.0)}}}, {Credits: 21}}, nil)
	if want := (149.19 - 66) / 21; r.Each[0] != 3 || math.Abs(r.Each[1]-want) > 1e-6 || r.Most[0] != 3 {
		t.Errorf("each = %v, most = %v; want 3 and %v", r.Each, r.Most, want)
	}
	if want := down2((351.81 + 66 + 84) / 167); r.Top != want {
		t.Errorf("top = %v, want %v", r.Top, want)
	}
}

// A repeated course is in the average once, with its best grade; being taken again now, it's in this semester's.
func TestRepeatedOnce(t *testing.T) {
	again := sixDone()
	again.Semesters[5].Results = append(again.Semesters[5].Results, campus.Result{Code: "MAT101", Name: "Linear Algebra", Credits: 3, Grade: "B", Points: new(3.0)})
	again.CGPA = 2.87
	if cgpa, credits := gpa.CGPA(again); credits != 124 || math.Abs(cgpa-(351.81+3*1.3)/124) > 1e-6 {
		t.Errorf("so far %v over %v", cgpa, credits)
	}
	r := gpa.NewRoad(sixDone(), 3, []gpa.Ahead{{Credits: 22, Courses: []gpa.Course{{Code: "MAT101", Credits: 3}}}, {Credits: 21}}, nil)
	if want := 3*(124-3+43) - (351.81 - 5.1); math.Abs(r.ToGet-want) > 1e-6 {
		t.Errorf("to get = %v, want %v", r.ToGet, want)
	}
}

// What moves the CGPA most comes first. A B isn't worth a semester's work, one being taken again is on its way, and a
// code that two courses share doesn't say which.
func TestLifts(t *testing.T) {
	r := func(code, name string, credits, points float64) campus.Result {
		return campus.Result{Code: code, Name: name, Credits: credits, Points: &points}
	}
	tr := campus.Transcript{Scale: 4, Semesters: []campus.Semester{{Results: []campus.Result{
		r("MAT101", "Linear Algebra", 3, 1.7), r("CSE102", "Data Structures", 4, 2), r("PHY101", "Physics", 3, 2), r("CSE103", "Digital Logic", 4, 2.3),
		r("ENR104", "Workshop", 1, 2), r("CSE105", "Algorithms", 4, 3), r("GER111", "Water", 3, 1.7), r("GER111", "Neighbourhood", 3, 2), r("ENR106", "Circuits", 4, 1.7),
	}}}}
	var codes []string
	for _, l := range gpa.Lifts(tr, []gpa.Course{{Code: "ENR106", Name: "Circuits"}}) {
		codes = append(codes, l.Code)
	}
	if want := []string{"CSE102", "MAT101", "CSE103", "PHY101"}; !slices.Equal(codes, want) {
		t.Errorf("lifts = %v, want %v", codes, want)
	}
}

// The handbook's four years are eight semesters, and a summer isn't one.
func TestTerms(t *testing.T) {
	for required, want := range map[float64]int{167: 8, 175: 8, 146: 8, 200: 10, 60: 0, 0: 0} {
		if got := gpa.Length(required); got != want {
			t.Errorf("Length(%v) = %d, want %d", required, got, want)
		}
	}
	if got := gpa.Last([]string{"Summer 2023", "Monsoon 2023", "Winter 2024"}, 8); got != "Winter 2027" {
		t.Errorf("last = %q", got)
	}
	for _, c := range []struct {
		from, to string
		want     int
	}{{"Monsoon 2026", "Winter 2027", 2}, {"Winter 2027", "Winter 2027", 1}, {"Monsoon 2027", "Winter 2027", 0}, {"Summer 2026", "Winter 2027", 3}, {"Monsoon 2023", "Winter 2027", 8}, {"", "Winter 2027", 0}} {
		if got := gpa.Count(c.from, c.to); got != c.want {
			t.Errorf("from %q to %q = %d, want %d", c.from, c.to, got, c.want)
		}
	}
	if a, b := gpa.After("Monsoon 2026"), gpa.After("Summer 2027"); a != "Winter 2027" || b != "Monsoon 2027" {
		t.Errorf("after = %q, %q", a, b)
	}
}

// A course being taken again is counted once however its name is written, and the plan, the chase and a guess agree.
func TestTakenAgain(t *testing.T) {
	want := (3*(121.0+43) - (351.81 - 5.1)) / 43 // Linear Algebra's 3 credits at a D are this semester's now
	for _, name := range []string{"Linear Algebra", "LINEAR  ALGEBRA", "MAT101", ""} {
		now := []gpa.Course{{Code: "MAT101", Name: name, Credits: 22}}
		r := gpa.NewRoad(sixDone(), 3, []gpa.Ahead{{Credits: 22, Courses: now}, {Credits: 21}}, nil)
		if math.Abs(r.Needed-want) > 1e-6 {
			t.Errorf("%q: the plan needs %v, want %v", name, r.Needed, want)
		}
		if c, e := gpa.NewChase(sixDone(), 3, now), gpa.ByEnd(sixDone(), 3, now, []campus.Requirement{{Required: 43}}); math.Abs(e.Needed-want) > 1e-6 || math.Abs(c.NeededNow-(3*(121.0+22)-346.71)/22) > 1e-6 {
			t.Errorf("%q: the chase needs %v now and %v by the end, want %v", name, c.NeededNow, e.Needed, want)
		}
	}
	// Nothing to come has no credits to divide by.
	if r := gpa.NewRoad(sixDone(), 3, []gpa.Ahead{{}}, nil); len(r.Each) != 1 || len(r.Most) != 1 || len(r.Least) != 1 {
		t.Errorf("a semester of no credits = %+v", r)
	}
}
