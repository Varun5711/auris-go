package attendance

import (
	"cmp"
	"slices"
	"time"

	"github.com/Varun5711/auris-go"
)

// Cost is what being away does to one course.
type Cost struct {
	Code      string
	Missed    int
	LeftAfter int // below 0 is over the budget
}

// Break is a long weekend.
type Break struct {
	From  time.Time
	To    time.Time // included
	Days  int
	Why   string // "Republic Day on Tuesday"
	Costs []Cost // empty when no class is missed
}

// Costs is what missing these classes does, dearest first. Cancelled ones cost nothing. A course without a
// standing counts as having no skips.
func Costs(classes []Class, standings map[string]Standing) []Cost {
	missed := map[string]int{}
	for _, c := range classes {
		if !c.Cancelled {
			missed[c.Code]++
		}
	}
	out := make([]Cost, 0, len(missed))
	for code, n := range missed {
		s := standings[code]
		out = append(out, Cost{code, n, s.Budget - s.Used - n})
	}
	slices.SortFunc(out, func(a, b Cost) int {
		return cmp.Or(cmp.Compare(a.LeftAfter, b.LeftAfter), cmp.Compare(a.Code, b.Code))
	})
	return out
}

// Breaks is the long weekends between two days, both included: 3 days or more around a holiday, with at most
// one day of classes skipped. A day without classes counts as free, so keep to inside the semester; one that's
// busy never does: it has an exam.
func Breaks(classes []Class, holidays []Holiday, standings map[string]Standing, from, to time.Time, busy func(time.Time) bool) []Break {
	from, to = campus.Day(from), campus.Day(to)
	on := map[time.Time][]Class{}
	for _, c := range classes {
		if d := campus.Day(c.Start).UTC(); !c.Cancelled {
			on[d] = append(on[d], c)
		}
	}
	free := func(d time.Time) bool { return len(on[d.UTC()]) == 0 && !d.Before(from) && !d.After(to) && !busy(d) }
	// edge is the last free day in a row from d, going back or forward.
	edge := func(d time.Time, step int) time.Time {
		for free(d.AddDate(0, 0, step)) {
			d = d.AddDate(0, 0, step)
		}
		return d
	}
	var out []Break
	for _, h := range holidays {
		d := campus.Day(h.Date)
		if !free(d) {
			continue
		}
		b := Break{From: edge(d, -1), To: edge(d, 1)}
		if days(b) < 3 {
			b = longer(b, from, to, on, edge, busy)
		}
		b.Days, b.Why = days(b), h.Name+" on "+d.Weekday().String()
		same := slices.ContainsFunc(out, func(x Break) bool { return x.From.Equal(b.From) && x.To.Equal(b.To) })
		if b.Days < 3 || same {
			continue
		}
		var missed []Class
		for x := b.From; !x.After(b.To); x = x.AddDate(0, 0, 1) {
			missed = append(missed, on[x.UTC()]...)
		}
		b.Costs = Costs(missed, standings)
		out = append(out, b)
	}
	slices.SortFunc(out, func(a, b Break) int { return a.From.Compare(b.From) })
	return out
}

// longer is b with one day of classes skipped at either end: the end that gives more days, then the one that
// misses fewer classes.
func longer(b Break, from, to time.Time, on map[time.Time][]Class, edge func(time.Time, int) time.Time, busy func(time.Time) bool) Break {
	best, missed := b, 0
	for _, step := range []int{-1, 1} {
		x, skip := b, b.To.AddDate(0, 0, 1)
		if step < 0 {
			skip = b.From.AddDate(0, 0, -1)
		}
		if skip.Before(from) || skip.After(to) || busy(skip) {
			continue
		}
		if step < 0 {
			x.From = edge(skip, -1)
		} else {
			x.To = edge(skip, 1)
		}
		n := len(on[skip.UTC()])
		if days(x) > days(best) || days(x) == days(best) && n < missed {
			best, missed = x, n
		}
	}
	return best
}

func days(b Break) int { return int(b.To.Sub(b.From).Hours()/24) + 1 }
