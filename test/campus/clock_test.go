package campus_test

import (
	"testing"
	"time"

	"github.com/Varun5711/auris-go"
)

func TestSpoken(t *testing.T) {
	for clock, want := range map[string]string{"00:00": "12:00 am", "09:30": "9:30 am", "11:59": "11:59 am", "12:00": "12:00 pm", "14:00": "2:00 pm", "23:59": "11:59 pm", "": "", "soon": "soon"} {
		if got := campus.Spoken(clock); got != want {
			t.Errorf("%q = %q, want %q", clock, got, want)
		}
	}
	for want, s := range map[string][2]string{"8:00 to 11:00 am": {"08:00", "11:00"}, "11:00 am to 2:00 pm": {"11:00", "14:00"}, "3:30 to 11:00 pm": {"15:30", "23:00"}, "8:00 am to 12:00 pm": {"08:00", "12:00"}} {
		if got := campus.SpokenSpan(s[0], s[1]); got != want {
			t.Errorf("%v = %q, want %q", s, got, want)
		}
	}
	// 20:00 in London's winter is half past one the next morning in India.
	if got := campus.SpokenDate(time.Date(2026, 11, 1, 20, 0, 0, 0, time.UTC)); got != "Mon 2 Nov, 1:30 am" {
		t.Errorf("date = %q", got)
	}
}
