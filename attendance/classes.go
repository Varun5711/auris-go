package attendance

import (
	"cmp"
	"slices"
	"time"

	"github.com/Varun5711/auris-go"
)

// Holiday is a day without classes.
type Holiday struct {
	Date time.Time
	Name string
}

// Class is one class on one day.
type Class struct {
	Code      string
	Name      string
	Room      string
	Start     time.Time
	End       time.Time
	Cancelled bool
}

// SlotScore is how one weekly slot went.
type SlotScore struct {
	Day     time.Weekday
	Start   string // "09:30"
	Held    int
	Skipped int
}

// Gap is a stretch between classes.
type Gap struct {
	Start time.Time
	End   time.Time
}

// clock is a time of day, "09:30", on a day.
func clock(day time.Time, s string) time.Time {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return day
	}
	return day.Add(time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute)
}

// Classes is every class from from's day to to's, both included, soonest first. Holidays and exam weeks have
// none; cancelled ones are kept and say so.
func Classes(t campus.Timetable, holidays []Holiday, from, to time.Time) []Class {
	off := map[time.Time]bool{}
	for _, h := range holidays {
		off[campus.Day(h.Date).UTC()] = true
	}
	var out []Class
	for d := campus.Day(from); !d.After(to); d = d.AddDate(0, 0, 1) {
		if off[d.UTC()] {
			continue
		}
		for _, s := range t.Slots {
			if s.Day != d.Weekday() || d.Before(s.From) || d.After(s.To) || inExams(t.ExamWeeks, s.Code, d) {
				continue
			}
			c := Class{Code: s.Code, Name: s.Name, Room: s.Room, Start: clock(d, s.Start), End: clock(d, s.End)}
			c.Cancelled = slices.ContainsFunc(t.Cancelled, func(x campus.Cancelled) bool { return x.Code == c.Code && x.Start.Equal(c.Start) })
			out = append(out, c)
		}
	}
	slices.SortStableFunc(out, func(a, b Class) int { return a.Start.Compare(b.Start) })
	return out
}

func inExams(weeks []campus.ExamWeek, code string, d time.Time) bool {
	return slices.ContainsFunc(weeks, func(w campus.ExamWeek) bool {
		return w.Code == code && !w.From.IsZero() && !d.Before(w.From) && !d.After(w.To)
	})
}

// Ahead counts the classes per course that are still on after since: the last class AURIS has marked.
func Ahead(classes []Class, since time.Time) map[string]int {
	n := map[string]int{}
	for _, c := range classes {
		if !c.Cancelled && c.Start.After(since) {
			n[c.Code]++
		}
	}
	return n
}

// Skippable is the classes that could be skipped, taking them in order: a course with one skip left gives one.
func Skippable(classes []Class, standings map[string]Standing) []Class {
	used := map[string]int{}
	var out []Class
	for _, c := range classes {
		if !c.Cancelled && used[c.Code] < standings[c.Code].Left {
			used[c.Code]++
			out = append(out, c)
		}
	}
	return out
}

// Gaps is the free time on day from open to shut ("08:00", "18:00"). A cancelled class is free time.
func Gaps(classes []Class, day time.Time, open, shut string) []Gap {
	day = campus.Day(day)
	at, end := clock(day, open), clock(day, shut)
	var out []Gap
	for _, c := range classes {
		if c.Cancelled || !c.End.After(at) || !c.Start.Before(end) {
			continue
		}
		if c.Start.After(at) {
			out = append(out, Gap{at, c.Start})
		}
		at = c.End
	}
	if at.Before(end) {
		out = append(out, Gap{at, end})
	}
	return out
}

// Worst is the weekly slot skipped most, or nil when no slot was skipped at least 3 times.
func Worst(records []campus.Record) *SlotScore {
	var worst *SlotScore
	for _, s := range bySlot(records) {
		if s.Skipped >= 3 && (worst == nil || worseThan(s.SlotScore, *worst) > 0) {
			worst = &s.SlotScore
		}
	}
	return worst
}

// Habit is a weekly slot that's skipped so often it's a habit: at least 3 times, and at least a third of them.
type Habit struct {
	SlotScore
	Classes []bool // each class held, oldest first: whether it was skipped
}

// HabitOf is the slot skipped most of those that are habits, or nil when none is.
func HabitOf(records []campus.Record) *Habit {
	var worst *Habit
	for _, s := range bySlot(records) {
		if s.Skipped >= 3 && s.Skipped*3 >= s.Held && (worst == nil || s.WorseThan(*worst)) {
			worst = s
		}
	}
	return worst
}

// WorseThan is whether a habit is stronger than another: more skips, then a larger share of them.
func (h Habit) WorseThan(o Habit) bool { return worseThan(h.SlotScore, o.SlotScore) > 0 }

// bySlot is a course's classes by weekly slot.
func bySlot(records []campus.Record) []*Habit {
	type key struct {
		day   time.Weekday
		start string
	}
	records = slices.SortedStableFunc(slices.Values(records), func(a, b campus.Record) int { return a.At.Compare(b.At) })
	slots := map[key]*Habit{}
	var out []*Habit
	for _, r := range records {
		k := key{r.At.Weekday(), r.At.Format("15:04")}
		if slots[k] == nil {
			slots[k] = &Habit{SlotScore: SlotScore{Day: k.day, Start: k.start}}
			out = append(out, slots[k])
		}
		skipped := r.Status == campus.Absent
		slots[k].Held++
		if skipped {
			slots[k].Skipped++
		}
		slots[k].Classes = append(slots[k].Classes, skipped)
	}
	return out
}

// worseThan compares by skips, then by share, then by day and time so that a tie always goes one way.
func worseThan(a, b SlotScore) int {
	return cmp.Or(cmp.Compare(a.Skipped, b.Skipped), cmp.Compare(b.Held, a.Held), cmp.Compare(b.Day, a.Day), cmp.Compare(b.Start, a.Start))
}
