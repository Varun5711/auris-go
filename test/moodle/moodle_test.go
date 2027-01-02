package moodle_test

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/moodle"
)

func TestReadMonth(t *testing.T) {
	b, err := os.ReadFile("../pages/moodle-month-2026-11.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := moodle.ReadMonth(strings.NewReader(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 9 {
		t.Fatalf("%d due in November, want 9: no quiz opening, no library", len(got))
	}
	kinds := map[string]campus.DueKind{}
	for _, d := range got {
		kinds[d.Title] = d.Kind
	}
	for title, want := range map[string]campus.DueKind{
		"In-Class Learning and Activities for Week 13": campus.DueInClass,
		"Assignment 2: Routing":                        campus.DueAssignment,
		"Quiz 2":                                       campus.DueQuiz,
		"OS Project: Scheduler":                        campus.DueProject,
	} {
		if kinds[title] != want {
			t.Errorf("%s is %q, want %q", title, kinds[title], want)
		}
	}
	if d := got[3]; d.Code != "CSE407" || !d.Due.Equal(time.Date(2026, 11, 6, 9, 50, 0, 0, campus.India)) || !strings.HasPrefix(d.URL, "https://") {
		t.Errorf("Quiz 2 = %+v, want its close", d)
	}
}

// What Moodle says of each thing: handed in, still waiting, done in the room, or nothing at all. Every quiz says when it
// opens.
func TestReadMonthWork(t *testing.T) {
	for page, want := range map[string]map[string]campus.Work{
		"10": {"Assignment 1: Sockets": campus.WorkIn, "Essay 1": campus.WorkIn, "Problem Set 5": campus.WorkOpen, "Quiz 1": campus.WorkUnknown},
		"11": {"Assignment 2: Routing": campus.WorkOpen, "Prototype Review": campus.WorkNowhere, "OS Project: Scheduler": campus.WorkIn, "In-Class Learning and Activities for Week 13": campus.WorkNowhere, "Quiz 2": campus.WorkUnknown},
	} {
		b, err := os.ReadFile("../pages/moodle-month-2026-" + page + ".json")
		if err != nil {
			t.Fatal(err)
		}
		got, err := moodle.ReadMonth(strings.NewReader(string(b)))
		if err != nil {
			t.Fatal(err)
		}
		seen := 0
		for _, d := range got {
			if w, ok := want[d.Title]; ok {
				seen++
				if d.Work != w {
					t.Errorf("%s: work = %q, want %q", d.Title, d.Work, w)
				}
			}
			if d.Kind == campus.DueQuiz && d.Due.Sub(d.Opens) != 20*time.Minute {
				t.Errorf("%s opens %v and closes %v, want 20 minutes", d.Title, d.Opens, d.Due)
			}
		}
		if seen != len(want) {
			t.Errorf("month %s: %d of %d seen", page, seen, len(want))
		}
	}
}

// Nothing is called handed in unless Moodle speaks of actions at all.
func TestReadMonthWorkUnsaid(t *testing.T) {
	for more, want := range map[string]campus.Work{
		``:                       campus.WorkUnknown,
		`,"action":null`:         campus.WorkUnknown,
		`,"isactionevent":false`: campus.WorkIn,
		`,"isactionevent":true,"action":{"name":"Add submission"}`:                    campus.WorkUnknown,
		`,"isactionevent":true,"action":{"name":"Add submission","actionable":true}`:  campus.WorkOpen,
		`,"isactionevent":true,"action":{"name":"Add submission","actionable":false}`: campus.WorkNowhere,
	} {
		got, err := moodle.ReadMonth(strings.NewReader(`{"weeks":[{"days":[{"events":[{"id":1,"name":"Essay is due","modulename":"assign","eventtype":"due","timestart":1793683800` + more + `}]}]}]}`))
		if err != nil || len(got) != 1 || got[0].Work != want {
			t.Errorf("%s: %+v, %v; want %q", more, got, err, want)
		}
	}
}

// A month alone reads like the whole reply; one with nothing due is empty, not an error.
func TestReadMonthEmptyAndRefused(t *testing.T) {
	if got, err := moodle.ReadMonth(strings.NewReader(`{"weeks":[{"days":[{"events":[]}]}]}`)); err != nil || len(got) != 0 {
		t.Errorf("quiet month = %v, %v", got, err)
	}
	for name, page := range map[string]string{
		"empty":      ``,
		"a page":     `<html>Log in</html>`,
		"signed out": `[{"error":true,"exception":{"errorcode":"servicerequireslogin"}}]`,
		"no weeks":   `[{"error":false,"data":{"days":[]}}]`,
		"no time":    `{"weeks":[{"days":[{"events":[{"id":1,"name":"Essay is due","eventtype":"due"}]}]}]}`,
	} {
		if _, err := moodle.ReadMonth(strings.NewReader(page)); !errors.Is(err, moodle.ErrChanged) {
			t.Errorf("%s: err = %v, want ErrChanged", name, err)
		}
	}
}

func TestCodeOf(t *testing.T) {
	for short, want := range map[string]string{
		"CSE403 Section 1 Monsoon 2026": "CSE403",
		"CSE103_Section-1_Monsoon-2024": "CSE103",
		"ENR215DIMM25":                  "ENR215",
		"CSE103L Section 2":             "CSE103L",
		"Library Orientation 2026":      "",
		"Monsoon2026":                   "",
	} {
		if got := moodle.CodeOf(short); got != want {
			t.Errorf("CodeOf(%q) = %q, want %q", short, got, want)
		}
	}
}
