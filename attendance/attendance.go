// Package attendance answers "can I skip this class?". AURIS counts only from registration, so its own
// totals are the base and the timetable only says how many classes are still to come.
package attendance

import (
	"math"

	"github.com/Varun5711/auris-go"
)

// Verdict is the answer for one class.
type Verdict string

// Verdicts.
const (
	Free    Verdict = "free"    // more than three skips left, and not under the requirement now
	Pricey  Verdict = "pricey"  // three or two, or more while under the requirement
	Last    Verdict = "last"    // this is the last one
	No      Verdict = "no"      // none
	Unknown Verdict = "unknown" // nothing to count from
)

// Rule is what attendance is judged by.
type Rule struct {
	Required        float64 // 75 is 75%
	AuthorisedCount bool    // authorised absences count as present
}

// Standing is where one course is.
type Standing struct {
	Code     string
	Held     int
	Attended int      // authorised ones too when the rule counts them
	Percent  *float64 // AURIS's own; nil before the first class
	Required float64
	Planned  int // classes in the whole semester: held and still to come
	Budget   int // skips the semester allows, with a margin for classes that won't be held
	Used     int
	Left     int     // never below 0
	Recover  int     // classes to attend in a row to be back at Required; 0 when there
	Reach    float64 // the percent after attending everything left; below Required can't be recovered
	Estimate bool    // Planned is a guess: there was no timetable
}

// perCredit is how many classes a credit usually means: 3 credits are 2 classes of 90 minutes for 15 weeks.
const perCredit = 10

// slack keeps 0.25 of 52 from coming out as 12.999.
const slack = 1e-9

// margin is how many of the classes to come aren't counted on for the budget: 1 in 20, rounded up. Holidays
// the calendar doesn't have and cancelled classes make a semester shorter, and with it the budget.
func margin(ahead int) int { return (ahead + 19) / 20 }

// Stand is a course's standing with ahead classes still to come.
func Stand(a campus.Attendance, ahead int, rule Rule) Standing {
	s := Standing{Code: a.Code, Held: a.Total, Attended: a.Present, Percent: a.Percent, Required: rule.Required, Planned: a.Total + ahead, Used: a.Absent}
	if rule.AuthorisedCount {
		s.Attended += a.Authorised
	} else {
		s.Used += a.Authorised
	}
	miss := (100 - rule.Required) / 100 // the share that may be missed
	s.Budget = int(miss*float64(s.Planned-margin(ahead)) + slack)
	s.Left = max(0, s.Budget-s.Used)
	if s.Planned > 0 {
		s.Reach = percent(s.Attended+ahead, s.Planned)
	}
	short := rule.Required/100*float64(s.Held) - float64(s.Attended)
	switch {
	case short <= slack:
	case miss <= 0:
		s.Recover = ahead + 1 // 100% is gone for good
	default:
		s.Recover = int(math.Ceil(short/miss - slack))
	}
	return s
}

// Guess is Stand without a timetable: it takes the classes a course of these credits usually has.
func Guess(a campus.Attendance, credits float64, rule Rule) Standing {
	s := Stand(a, max(0, int(credits*perCredit)-a.Total), rule)
	s.Estimate = true
	return s
}

// percent multiplies first, so that a whole number comes out as one: 7 of 10 is 70, not 69.99.
func percent(part, whole int) float64 { return 100 * float64(part) / float64(whole) }

// AfterSkipping is the percent once the next n classes are skipped.
func (s Standing) AfterSkipping(n int) float64 {
	if s.Held+n == 0 {
		return 0
	}
	return percent(s.Attended, s.Held+n)
}

// Step is where a course would stand after some of its next classes.
type Step struct {
	Percent float64
	Left    int // below 0 is that many too many
}

// Miss is where a course would stand after missing its next n classes.
func (s Standing) Miss(n int) Step { return Step{s.AfterSkipping(n), s.Budget - s.Used - n} }

// Attend is where a course would stand after going to its next n classes. Going earns no skips: they were counted
// on from the start.
func (s Standing) Attend(n int) Step {
	if s.Held+n == 0 {
		return Step{Left: s.Budget - s.Used}
	}
	return Step{percent(s.Attended+n, s.Held+n), s.Budget - s.Used}
}

// Verdict is the answer for the next class.
func (s Standing) Verdict() Verdict {
	switch {
	case s.Planned == 0:
		return Unknown
	case s.Left == 0:
		return No
	case s.Left == 1:
		return Last
	case s.Left <= 3 || s.Recover > 0:
		return Pricey
	}
	return Free
}
