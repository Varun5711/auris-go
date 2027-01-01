package pages

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/attendance"
	"github.com/Varun5711/auris-go/auris"
	"github.com/Varun5711/auris-go/moodle"
)

// What was read can be kept as JSON: nothing is lost on the way, times in India included.
func TestReadPagesSurviveJSON(t *testing.T) {
	f, err := FS.Open("auris-classes-101.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	records, err := auris.ReadClasses(f)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(records)
	if err != nil {
		t.Fatal(err)
	}
	var kept []campus.Record
	if err := json.Unmarshal(b, &kept); err != nil {
		t.Fatal(err)
	}
	if a, b := attendance.Worst(records), attendance.Worst(kept); !reflect.DeepEqual(a, b) || a == nil {
		t.Errorf("worst slot = %+v, then %+v from JSON", a, b)
	}
}

// Every month is there and reads; December has nothing due.
func TestMonths(t *testing.T) {
	for name, want := range map[string]int{"10": 4, "11": 9, "12": 0} {
		f, err := FS.Open("moodle-month-2026-" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		due, err := moodle.ReadMonth(f)
		_ = f.Close()
		if err != nil || len(due) != want {
			t.Errorf("month %s: %d due, %v; want %d", name, len(due), err, want)
		}
	}
}
