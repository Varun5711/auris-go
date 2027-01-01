package auris_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Varun5711/auris-go/auris"
)

// marksPage is a marks page with one mark and its verification deadline.
func marksPage(mark, deadline string) string {
	return "<main><table><thead><tr><th>Course</th><th>Roster</th><th>Evaluation Type</th><th>Component</th><th>Marks</th><th>Max Marks</th><th>Verification Deadline</th></tr></thead>" +
		"<tbody><tr><td>CSE407 Systems Programming</td><td>Section 1</td><td>Other Components</td><td>Quiz 1</td><td>" + mark + "</td><td>20</td><td>" + deadline + "</td></tr></tbody></table></main>"
}

// A deadline in a style AURIS uses is a day; anything else is unknown and the mark still reads.
func TestVerificationDeadline(t *testing.T) {
	day := at("2026-11-10 00:00")
	for written, want := range map[string]time.Time{
		"Nov 10, 2026":              day,
		"10 Nov 2026":               day,
		"November 10, 2026":         day,
		"Nov 10, 2026, 05:00 PM":    day,
		"Closes on 10 Nov 2026":     day,
		"":                          {},
		"-":                         {},
		"10/11/2026":                {}, // October or November
		"2026-11-10":                {},
		"31 Feb 2026":               {},
		"5 Nov 2026 to 10 Nov 2026": {},
		"soon":                      {},
	} {
		got, err := auris.ReadMarks(strings.NewReader(marksPage("14", written)))
		if err != nil {
			t.Errorf("%q: %v", written, err)
			continue
		}
		if !got[0].Check.Equal(want) || *got[0].Scored != 14 {
			t.Errorf("%q: check %v, want %v", written, got[0].Check, want)
		}
	}
	old := strings.NewReplacer("<th>Verification Deadline</th>", "", "<td>soon</td>", "").Replace(marksPage("14", "soon"))
	if got, err := auris.ReadMarks(strings.NewReader(old)); err != nil || !got[0].Check.IsZero() {
		t.Errorf("without the column = %+v, %v; want it unknown", got, err)
	}
}

// Not being there is a 0 that says so. A 0 that was earned doesn't, and neither does a mark that isn't out.
func TestAbsence(t *testing.T) {
	for written, want := range map[string]struct{ out, absent bool }{
		"AB": {true, true}, "Absent": {true, true}, "0": {true, false}, "14": {true, false}, "": {false, false}, "-": {false, false},
	} {
		got, err := auris.ReadMarks(strings.NewReader(marksPage(written, "")))
		if err != nil {
			t.Fatalf("%q: %v", written, err)
		}
		if m := got[0]; (m.Scored != nil) != want.out || m.Absent != want.absent || m.Absent && *m.Scored != 0 {
			t.Errorf("%q = scored %v, absent %v", written, m.Scored, m.Absent)
		}
	}
}
