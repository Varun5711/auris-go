package auris_test

import (
	"strings"
	"testing"

	"github.com/Varun5711/auris-go/auris"
)

// A letter is a mark that's out, kept as written. Any other word isn't out yet.
func TestLetterMarks(t *testing.T) {
	for written, word := range map[string]string{
		"A": "A", "A+": "A+", "A-": "A-", "A −": "A −", "B–": "B–", "C+": "C+", "D": "D", "F": "F",
		"Pending": "", "NA": "", "N/A": "", "-": "", "": "", "Not submitted": "", "a-": "", "A--": "", "AA": "",
		"E": "", "I": "", "P": "", "S": "", "W": "",
	} {
		got, err := auris.ReadMarks(strings.NewReader(marksPage(written, "10 Nov 2026")))
		if err != nil {
			t.Errorf("%q: %v", written, err)
			continue
		}
		if m := got[0]; m.Word != word || m.Scored != nil || m.Absent || m.Out() != (word != "") {
			t.Errorf("%q = %+v, out %v; want word %q", written, m, m.Out(), word)
		}
	}
	for _, written := range []string{"14", "0", "AB"} {
		if got, err := auris.ReadMarks(strings.NewReader(marksPage(written, ""))); err != nil || got[0].Word != "" || !got[0].Out() {
			t.Errorf("%q = %+v, %v; want it out and no word", written, got, err)
		}
	}
}

// What the page puts under Max Marks for a letter isn't known: whatever it is, the page still reads. For a
// number it has to be one.
func TestLetterMarksWithAnyMax(t *testing.T) {
	for most, want := range map[string]float64{"20": 20, "": 0, "-": 0, "A+": 0, "0": 0} {
		page := strings.Replace(marksPage("A-", ""), "<td>20</td>", "<td>"+most+"</td>", 1)
		if got, err := auris.ReadMarks(strings.NewReader(page)); err != nil || got[0].Word != "A-" || got[0].Max != want {
			t.Errorf("a letter out of %q = %+v, %v; want max %v", most, got, err, want)
		}
	}
	if _, err := auris.ReadMarks(strings.NewReader(strings.Replace(marksPage("14", ""), "<td>20</td>", "<td>A+</td>", 1))); err == nil {
		t.Error("14 out of A+ was read")
	}
}
