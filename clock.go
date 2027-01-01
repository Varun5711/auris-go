package campus

import (
	"strings"
	"time"
)

// Times as a student reads them: "2:00 pm".

// Spoken is a "15:04" clock as it's read: "2:00 pm". What isn't one stays as it is.
func Spoken(clock string) string {
	t, err := time.Parse("15:04", clock)
	if err != nil {
		return clock
	}
	return t.Format("3:04 pm")
}

// SpokenSpan is from one clock to another, with am or pm once when both share it: "8:00 to 11:00 am".
func SpokenSpan(from, to string) string {
	a, b := Spoken(from), Spoken(to)
	if len(a) > 3 && len(b) > 3 && a[len(a)-3:] == b[len(b)-3:] {
		a = strings.TrimSpace(a[:len(a)-3])
	}
	return a + " to " + b
}

// SpokenDate is a moment in India with its day: "Mon 2 Nov, 2:00 pm".
func SpokenDate(t time.Time) string {
	t = t.In(India)
	return t.Format("Mon 2 Jan, ") + Spoken(t.Format("15:04"))
}
