// Package gpa does the maths of marks and grades: what the finals need, the CGPA chase and past semesters.
package gpa

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Varun5711/auris-go"
)

// Odds is how likely a target is.
type Odds string

// Odds.
const (
	Done       Odds = "done"       // safe already
	Easy       Odds = "easy"       // to 50%
	Doable     Odds = "doable"     // to 75%
	Hard       Odds = "hard"       // to 90%
	Miracle    Odds = "miracle"    // to 100%
	Impossible Odds = "impossible" // over 100%
)

// Cutoff is the least total for a grade.
type Cutoff struct {
	Grade  string
	Points float64
	Min    float64 // out of 100
}

// Part is one graded part of a course, with its mark once it's out.
type Part struct {
	Name   string
	Weight float64  // 30 is 30%
	Scored *float64 // out of Max
	Max    float64
	Word   string            // a letter for a mark, "A-", with Scored nil: it's out, and never turned into points
	Final  bool              // the end-semester exam
	Absent bool              // Scored is 0 for not being there
	Check  time.Time         // midnight on the last day to say the mark is wrong; zero when it isn't known or isn't out
	Moodle *campus.GradeItem // the same part there, for its feedback; nil when none clearly is. Its numbers are never counted
}

// Course is one of this semester's.
type Course struct {
	Code    string
	Name    string // tells apart two courses with one code
	Credits float64
	Parts   []Part
	Cutoffs []Cutoff // best first
	Points  *float64 // its grade points once it's graded: they can't change any more
}

// Finals is what one course still needs.
type Finals struct {
	Earned  float64  // out of 100
	Counted float64  // the weight those marks came from
	Weight  float64  // the finals' own; 40 is 40%
	Pending float64  // the weight of everything still to come, finals included. A letter is in neither this nor Counted
	Rows    []Needed // best grade first; empty when a letter leaves a grade open
	Rate    *float64 // the percent scored in what's counted; nil when nothing is, the weights aren't known, or Now isn't
	Now     string   // the grade if everything pending goes at Rate; empty when Rate is nil
}

// Needed is one grade and what it takes.
type Needed struct {
	Grade  string
	Points float64
	Needed float64 // percent of all that's pending; 0 is safe, over 100 can't be done
	Odds   Odds
}

// slack keeps 85 from coming out as 84.999.
const slack = 1e-9

// usual is the university's grades and their points, from the student handbook of 2026-27, and a guess at the
// total for each. Best first.
var usual = []Cutoff{
	{"A", 4, 85}, {"A-", 3.7, 80}, {"B+", 3.3, 75}, {"B", 3, 70}, {"B-", 2.7, 65},
	{"C+", 2.3, 60}, {"C", 2, 55}, {"D", 1.7, 40},
}

// minOf is the usual total for a grade point on a scale of 4, on the line between the two around it.
func minOf(points float64) float64 {
	for i, u := range usual {
		if points < u.Points-slack {
			continue
		}
		if i == 0 {
			return u.Min
		}
		up := usual[i-1]
		return u.Min + (up.Min-u.Min)*(points-u.Points)/(up.Points-u.Points)
	}
	last := usual[len(usual)-1]
	return last.Min * points / last.Points
}

// aPlus is a guess at the total for an A+ that has an A's points.
const aPlus = 95

// Cutoffs is a guess at the totals for each grade, best first. The grades and points are the student's own where
// the transcript, or this semester's grades, has them. An A+ is there only then: its points differ from place to
// place. Always an estimate: the university doesn't publish the totals, and a professor can curve.
func Cutoffs(t campus.Transcript, now ...campus.Grade) []Cutoff {
	scale := t.Scale
	if scale == 0 {
		scale = 4
	}
	points := map[string]float64{}
	if scale == 4 { // another scale's grades aren't these
		for _, u := range usual {
			points[u.Grade] = u.Points
		}
	}
	for _, s := range t.Semesters {
		for _, r := range s.Results {
			if r.Points != nil && *r.Points > 0 {
				points[r.Grade] = *r.Points
			}
		}
	}
	for _, g := range now {
		if g.Points != nil && *g.Points > 0 {
			points[g.Final] = *g.Points
		}
	}
	out := make([]Cutoff, 0, len(points))
	for g, p := range points {
		k := Cutoff{g, p, minOf(p * 4 / scale)}
		if a, ok := points["A"]; ok && g == "A+" && k.Min <= minOf(a*4/scale) {
			k.Min = aPlus
		}
		out = append(out, k)
	}
	slices.SortFunc(out, func(a, b Cutoff) int {
		return cmp.Or(cmp.Compare(b.Points, a.Points), cmp.Compare(b.Min, a.Min), cmp.Compare(a.Grade, b.Grade))
	})
	return out
}

var (
	endSem = regexp.MustCompile(`(?i)\bend[- ]?sem|\bfinals?( \w+)? exam`)
	midSem = regexp.MustCompile(`(?i)\bmid[- ]?(sem|term)`)
	digit  = regexp.MustCompile(`\d`)
	symbol = regexp.MustCompile(`[^a-z0-9]+`)
)

// Parts puts the marks on the outline's parts. sure is false when a mark had no part of its own, or the
// weights don't come to 100. Without an outline each mark is a part with no weight: nobody knows it.
func Parts(o campus.Outline, marks []campus.Mark) (parts []Part, sure bool) {
	if len(o.Parts) == 0 {
		for _, m := range marks {
			p := Part{Name: m.Component, Final: endSem.MatchString(m.Type + " " + m.Component)}
			p.take(m)
			parts = append(parts, p)
		}
		return parts, false
	}
	sum := 0.0
	for _, p := range o.Parts {
		label := p.Component + " " + p.Name
		name := p.Name
		if endSem.MatchString(p.Component) || midSem.MatchString(p.Component) || name == "" {
			name = p.Component
		}
		parts = append(parts, Part{Name: name, Weight: p.Weight, Max: p.Weight, Final: endSem.MatchString(label)})
		sum += p.Weight
	}
	sure = sum > 100-slack && sum < 100+slack
	taken := make([]bool, len(parts))
	shares := map[int]*shared{}        // parts with numbered marks under them
	letters := map[int][]campus.Mark{} // every mark of a part that has a letter
	for _, m := range marks {
		if i, _ := partFor(parts, m); i >= 0 && m.Word != "" {
			letters[i] = nil
		}
	}
	for _, m := range marks {
		i, own := partFor(parts, m)
		if i < 0 {
			sure = sure && !m.Out()
			continue
		}
		numbered := digit.MatchString(m.Component) && !digit.MatchString(parts[i].Name) && !midSem.MatchString(m.Type) && !endSem.MatchString(m.Type)
		if _, ok := letters[i]; ok {
			letters[i] = append(letters[i], m)
			sure = sure && own && !numbered && len(letters[i]) == 1
			continue
		}
		if numbered {
			if shares[i] == nil {
				shares[i] = &shared{}
			}
			shares[i].add(m)
			sure = sure && m.Scored == nil
			continue
		}
		switch {
		case !taken[i]:
			parts[i].take(m)
			taken[i] = m.Scored != nil
		case m.Scored != nil: // Quiz 1 and Quiz 2 under "Quizzes"
			both := *parts[i].Scored + *m.Scored
			parts[i].Scored, parts[i].Max = &both, parts[i].Max+m.Max
			parts[i].Absent = parts[i].Absent && m.Absent
			parts[i].Check = sooner(parts[i].Check, m.Check)
			own = false
		}
		sure = sure && (own || m.Scored == nil)
	}
	for i := range slices.Backward(parts) {
		if ms := letters[i]; len(ms) > 0 {
			parts = slices.Replace(parts, i, i+1, lettered(parts[i], ms)...)
			continue
		}
		if s := shares[i]; s != nil && s.most > 0 && !taken[i] {
			parts = slices.Replace(parts, i, i+1, s.split(parts[i])...)
		}
	}
	return parts, sure
}

// take puts one mark on the part.
func (p *Part) take(m campus.Mark) {
	p.Scored, p.Max, p.Word, p.Absent, p.Check = m.Scored, m.Max, m.Word, m.Absent, time.Time{}
	if m.Out() {
		p.Check = m.Check
	}
}

// lettered is a part with a letter among its marks. How much of it is the letter's isn't known, so the part keeps
// its whole weight as the letter, "A-, B" for two, and its other marks come after it with no weight.
func lettered(p Part, marks []campus.Mark) []Part {
	if len(marks) == 1 {
		p.take(marks[0])
		return []Part{p}
	}
	p.Max = 0
	out := []Part{p}
	for _, m := range marks {
		if m.Word == "" {
			o := Part{Name: m.Component}
			o.take(m)
			out = append(out, o)
			continue
		}
		if out[0].Word != "" {
			out[0].Word += ", "
		}
		out[0].Word += m.Word
		out[0].Check = sooner(out[0].Check, m.Check)
	}
	return out
}

// sooner is the first of two deadlines: after it, one of the marks under a part can't be questioned.
func sooner(a, b time.Time) time.Time {
	if a.IsZero() || !b.IsZero() && b.Before(a) {
		return b
	}
	return a
}

// shared is the numbered marks under one part: "Assignment 1" and "Assignment 2" under "Assignment".
type shared struct {
	got   float64 // scored so far
	most  float64 // what the ones that are out are out of
	all   float64 // what every one listed is out of
	there bool    // for at least one that's out
	check time.Time
}

func (s *shared) add(m campus.Mark) {
	s.all += m.Max
	if m.Scored != nil {
		s.got += *m.Scored
		s.most += m.Max
		s.there = s.there || !m.Absent
		s.check = sooner(s.check, m.Check)
	}
}

// split is the part as what's out and what isn't, by the marks each is out of. When those listed come to less
// than the part's weight, more are expected.
func (s *shared) split(p Part) []Part {
	out := p
	out.Scored, out.Max, out.Absent, out.Check = &s.got, s.most, !s.there, s.check
	out.Weight = p.Weight * s.most / max(s.all, p.Weight)
	rest := p
	if rest.Weight = p.Weight - out.Weight; rest.Weight <= slack {
		return []Part{out}
	}
	rest.Name, rest.Max = p.Name+", still to come", rest.Weight
	return []Part{out, rest}
}

// partFor is the part a mark belongs to, or -1. own is false when the part may hold other marks too.
func partFor(parts []Part, m campus.Mark) (i int, own bool) {
	label := m.Type + " " + m.Component
	is := func(fits func(Part) bool) bool { i = slices.IndexFunc(parts, fits); return i >= 0 }
	name := words(m.Component)
	switch {
	case is(func(p Part) bool { return words(p.Name) == name }),
		endSem.MatchString(label) && is(func(p Part) bool { return p.Final }),
		midSem.MatchString(label) && is(func(p Part) bool { return midSem.MatchString(p.Name) }),
		is(func(p Part) bool {
			return strings.Contains(words(p.Name), name) || strings.Contains(name, words(p.Name))
		}):
		return i, true
	}
	// "Quiz 1" goes under "Quizzes" when no other part starts that way.
	found := -1
	for j, p := range parts {
		if digit.MatchString(p.Name) || stem(p.Name) != stem(m.Component) {
			continue
		}
		if found >= 0 {
			return -1, false
		}
		found = j
	}
	return found, false
}

// words is a name's words in lower case with a space on each side, so that "Quiz 1" isn't in "Quiz 10".
func words(s string) string {
	return " " + strings.TrimSpace(symbol.ReplaceAllString(strings.ToLower(s), " ")) + " "
}

func stem(s string) string {
	w := strings.TrimSpace(words(s))
	return w[:min(4, len(w))]
}

// out says whether the part's mark can be counted.
func (p Part) out() bool { return p.Scored != nil && p.Max > 0 }

// Need works out what each grade takes: the same percent in everything that's pending. When nothing is, a
// grade is either safe or 101. There are no rows when what the parts weigh isn't known. A letter can be worth
// anything from none of its part to all of it, so with one there are rows, or a Now, only when that changes no grade.
func Need(c Course) Finals {
	if !c.weighed() {
		return Finals{}
	}
	f, word, rows := c.stand()
	open := func(n Needed) bool { return n.Odds != Done && n.Odds != Impossible }
	if word <= slack || !slices.ContainsFunc(rows, open) {
		f.Rows = rows
	}
	if f.Counted > 0 {
		rate := f.Earned / f.Counted * 100
		if now, ok := c.gradeIf(f, word, rate); ok {
			f.Rate, f.Now = &rate, now.Grade
		}
	}
	return f
}

// stand is what's in and what's to come, the weight that has letters for marks, and what each grade may take. A
// grade is safe only if it is with nothing for the letters, and out of reach only if it is with everything.
func (c Course) stand() (f Finals, word float64, rows []Needed) {
	for _, p := range c.Parts {
		switch {
		case p.Word != "":
			word += p.Weight
		case p.out():
			f.Counted += p.Weight
			f.Earned += p.Weight * *p.Scored / p.Max
		}
		if p.Final {
			f.Weight += p.Weight
		}
	}
	f.Pending = max(0, 100-f.Counted-word)
	takes := func(least, earned float64) float64 {
		switch {
		case earned >= least-slack:
			return 0
		case f.Pending <= slack:
			return 101
		}
		return (least - earned) / f.Pending * 100
	}
	for _, k := range c.Cutoffs {
		n := Needed{Grade: k.Grade, Points: k.Points, Needed: takes(k.Min, f.Earned+word)}
		if n.Odds = OddsOf(n.Needed); n.Odds != Impossible {
			n.Needed = takes(k.Min, f.Earned)
			if n.Odds = OddsOf(n.Needed); n.Odds == Impossible {
				n.Odds = Miracle // only the letters could bring it
			}
		}
		rows = append(rows, n)
	}
	return f, word, rows
}

// gradeIf is the grade when everything pending goes at a rate, in percent. ok is false when a letter could make
// it another.
func (c Course) gradeIf(f Finals, word, rate float64) (k Cutoff, ok bool) {
	total := f.Earned + f.Pending*rate/100
	k = gradeAt(c.Cutoffs, total)
	return k, word <= slack || k.Grade != "" && k == gradeAt(c.Cutoffs, total+word)
}

// gradeAt is the grade for a total, best first. Under every cutoff it's an F; without any it isn't known.
func gradeAt(cutoffs []Cutoff, total float64) Cutoff {
	if len(cutoffs) == 0 {
		return Cutoff{}
	}
	if i := slices.IndexFunc(cutoffs, func(k Cutoff) bool { return total >= k.Min-slack }); i >= 0 {
		return cutoffs[i]
	}
	return Cutoff{Grade: "F"}
}

// weighed is whether its parts have weights that can be right. A course without parts has: all of it is to come.
func (c Course) weighed() bool {
	sum := 0.0
	for _, p := range c.Parts {
		sum += p.Weight
	}
	return len(c.Parts) == 0 || sum > 0 && sum <= 100+slack
}

// bare is the course for sums that need a grade from it: unweighed marks rule nothing in or out.
func (c Course) bare() Course {
	if !c.weighed() {
		c.Parts = nil
	}
	return c
}

// OddsOf puts a needed percent in words.
func OddsOf(needed float64) Odds {
	switch {
	case needed <= 0:
		return Done
	case needed <= 50:
		return Easy
	case needed <= 75:
		return Doable
	case needed <= 90:
		return Hard
	case needed <= 100+slack:
		return Miracle
	}
	return Impossible
}
