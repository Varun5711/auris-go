// Package study spreads the study before exams over the time that's free.
package study

import (
	"fmt"
	"slices"
	"time"

	"github.com/Varun5711/auris-go"
)

// Exam is something to study for.
type Exam struct {
	Code   string
	Name   string // "End semester", "Quiz 2"
	At     time.Time
	Weight float64 // 40 is 40%; 0 when it isn't known
	Topics []string
}

// Window is free time.
type Window struct {
	Start time.Time
	End   time.Time
}

// Block is one sitting.
type Block struct {
	Code  string
	Start time.Time
	End   time.Time
	What  string // a topic, or "Revision"
	Why   string // "End semester in 5 days, worth 40%"
}

const (
	sitting  = 50 * time.Minute
	shortest = 25 * time.Minute // a gap under this isn't worth sitting down for
	rest     = 10 * time.Minute
	dayMost  = 4 * time.Hour
	early    = 7  // o'clock
	late     = 23 // o'clock
	ahead    = 21 // days before an exam that its study starts
)

// subject is an exam and how many sittings it has had.
type subject struct {
	Exam
	given int
}

// most is the sittings an exam gets: one for each topic, then revision by its weight.
func (s subject) most() int { return len(s.Topics) + max(2, int(s.Weight/10)) }

// pull is how much an exam wants the next sitting: more for its weight, less for each day away and for
// each sitting it already has.
func (s subject) pull(at time.Time) float64 {
	w := s.Weight
	if w <= 0 {
		w = 10
	}
	return w / float64(1+daysTo(s.At, at)) / float64(1+s.given)
}

// Plan fills the free time from now until the last exam, soonest first. Sittings are 50 minutes, 4 hours a
// day at most, between 7 am and 11 pm, and in the 3 weeks before the exam. An exam gets one for each topic
// and a few to revise, so free time can be left over.
func Plan(now time.Time, exams []Exam, free []Window) []Block {
	subjects := make([]subject, len(exams))
	for i, e := range exams {
		subjects[i].Exam = e
	}
	free = slices.Clone(free)
	slices.SortFunc(free, func(a, b Window) int { return a.Start.Compare(b.Start) })
	var out []Block
	at := now.In(campus.India).Truncate(time.Minute)
	studied := map[time.Time]time.Duration{}
	for _, w := range free {
		if w.Start.After(at) {
			at = w.Start.In(campus.India)
		}
		for w.End.Sub(at) >= shortest {
			day := campus.Day(at)
			left := min(sitting, w.End.Sub(at), day.Add(late*time.Hour).Sub(at), dayMost-studied[day.UTC()])
			if left < shortest {
				at = day.AddDate(0, 0, 1).Add(early * time.Hour)
				continue
			}
			if at.Hour() < early {
				at = day.Add(early * time.Hour)
				continue
			}
			s := next(subjects, at, at.Add(left))
			if s == nil {
				at = at.Add(sitting)
				continue
			}
			out = append(out, s.block(at, at.Add(left)))
			studied[day.UTC()] += left
			at = at.Add(left + rest)
		}
	}
	return out
}

// next is the exam that wants this sitting most, or nil.
func next(subjects []subject, start, end time.Time) *subject {
	var best *subject
	for i := range subjects {
		s := &subjects[i]
		if end.After(s.At) || daysTo(s.At, start) > ahead || s.given >= s.most() {
			continue
		}
		if best == nil || s.pull(start) > best.pull(start) {
			best = s
		}
	}
	return best
}

func (s *subject) block(start, end time.Time) Block {
	b := Block{Code: s.Code, Start: start, End: end, What: "Revision", Why: s.Name + " " + inDays(daysTo(s.At, start))}
	if s.given < len(s.Topics) {
		b.What = s.Topics[s.given]
	}
	if s.Weight > 0 {
		b.Why += fmt.Sprintf(", worth %g%%", s.Weight)
	}
	s.given++
	return b
}

// daysTo counts midnights: an exam tomorrow morning is 1 day away at any time today.
func daysTo(exam, from time.Time) int {
	return int(campus.Day(exam).Sub(campus.Day(from)).Hours() / 24)
}

func inDays(n int) string {
	switch n {
	case 0:
		return "today"
	case 1:
		return "tomorrow"
	}
	return fmt.Sprintf("in %d days", n)
}
