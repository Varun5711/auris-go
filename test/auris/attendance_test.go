package auris_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/Varun5711/auris-go/auris"
)

func TestReadAttendance(t *testing.T) {
	f, err := os.Open("../pages/auris-attendance.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, err := auris.ReadAttendance(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 9 {
		t.Fatalf("%d courses, want 9", len(got))
	}
	if a := got[0]; a.Code != "CSE407" || a.Present != 42 || a.Absent != 12 || a.Percent == nil || *a.Percent != 77.8 {
		t.Errorf("CSE407 = %+v", a)
	}
	if a := got[1]; a.Authorised != 1 {
		t.Errorf("MGT111 authorised = %d, want 1", a.Authorised)
	}
	if a := got[2]; a.Percent != nil {
		t.Errorf("CDC501 percent = %v before its first class, want nil", *a.Percent)
	}
}

// A page that changed is an error, not zeroes.
func TestReadAttendanceRefusesWhatItCantRead(t *testing.T) {
	for name, page := range map[string]string{
		"empty":          `<main></main>`,
		"signed out":     `<main><h2>Sign in to your account</h2></main>`,
		"no counts":      `<main><div><h4>CSE407</h4><p>75.9%</p></div></main>`,
		"doesn't add up": `<main><div><h4>CSE407</h4><p>75.9%</p><p>Present: 41</p><p>Absent: 13</p><p>Total: 40</p></div></main>`,
	} {
		if _, err := auris.ReadAttendance(strings.NewReader(page)); !errors.Is(err, auris.ErrChanged) {
			t.Errorf("%s: err = %v, want ErrChanged", name, err)
		}
	}
}
