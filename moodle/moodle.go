// Package moodle reads Moodle's calendar, the JSON of core_calendar_get_calendar_monthly_view, and its grade pages.
package moodle

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/internal/page"
)

// ErrChanged is a reply that isn't laid out as expected, or Moodle's own error instead of a month. It has Shape() string
// too, as in package auris.
var ErrChanged = errors.New("moodle: the calendar has changed")

func changed(format string, args ...any) error { return page.Changed(ErrChanged, format, args...) }

type month struct {
	Weeks *[]struct {
		Days []struct {
			Events []event `json:"events"`
		} `json:"days"`
	} `json:"weeks"`
}

type event struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Module string `json:"modulename"`
	Type   string `json:"eventtype"`
	Start  int64  `json:"timestart"`
	Course struct {
		Short string `json:"shortname"`
	} `json:"course"`
	URL string `json:"url"`
	// Moodle puts an action on what waits for the student, and takes it off once it's handed in. IsAction is there on
	// every event, so a reply without it says nothing.
	IsAction *bool `json:"isactionevent"`
	Action   *struct {
		Actionable *bool `json:"actionable"`
	} `json:"action"`
}

// ReadMonth reads one month, soonest first: the month alone, or the Ajax reply around it. A month with
// nothing due is empty. Quizzes are there twice, as open and close: they're one, due when it closes. One that opened the
// month before doesn't say when.
func ReadMonth(r io.Reader) ([]campus.Deadline, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("moodle: read: %w", err)
	}
	m, err := monthOf(b)
	if err != nil {
		return nil, err
	}
	var out []campus.Deadline
	opens := map[string]time.Time{}
	for _, w := range *m.Weeks {
		for _, d := range w.Days {
			for _, e := range d.Events {
				if e.Type == "open" && e.Start > 0 && e.URL != "" {
					opens[e.URL] = time.Unix(e.Start, 0).In(campus.India)
				}
				if e.Type != "due" && e.Type != "close" {
					continue
				}
				if e.ID == 0 || e.Start <= 0 || e.Name == "" {
					return nil, changed("something due has no name or time")
				}
				out = append(out, deadlineOf(e))
			}
		}
	}
	for i, d := range out {
		if at := opens[d.URL]; at.Before(d.Due) {
			out[i].Opens = at
		}
	}
	slices.SortStableFunc(out, func(a, b campus.Deadline) int { return a.Due.Compare(b.Due) })
	return out, nil
}

// monthOf takes the month out of what may be around it.
func monthOf(b []byte) (month, error) {
	var replies []json.RawMessage
	if json.Unmarshal(b, &replies) == nil {
		if len(replies) != 1 {
			return month{}, changed("%d replies", len(replies))
		}
		b = replies[0]
	}
	var reply struct {
		Data json.RawMessage `json:"data"`
	}
	if json.Unmarshal(b, &reply) == nil && len(reply.Data) > 0 {
		b = reply.Data
	}
	var m month
	if err := json.Unmarshal(b, &m); err != nil {
		return month{}, changed("the month can't be decoded: %v", err)
	}
	if m.Weeks == nil {
		return month{}, changed("no weeks in the month")
	}
	return m, nil
}

func deadlineOf(e event) campus.Deadline {
	d := campus.Deadline{ID: e.ID, Title: title(e.Name), Code: CodeOf(e.Course.Short), Course: e.Course.Short, Kind: kindOf(e), Due: time.Unix(e.Start, 0).In(campus.India), Work: workOf(e)}
	if strings.HasPrefix(e.URL, "https://") {
		d.URL = e.URL
	}
	return d
}

// workOf is only known for assignments: a quiz has no action once it's closed, whether it was taken or not.
func workOf(e event) campus.Work {
	switch {
	case e.Module != "assign" || e.IsAction == nil:
		return campus.WorkUnknown
	case e.Action == nil:
		return campus.WorkIn
	case e.Action.Actionable == nil:
		return campus.WorkUnknown
	case *e.Action.Actionable:
		return campus.WorkOpen
	}
	return campus.WorkNowhere
}

// title is the name without what Moodle adds: "Essay 1 is due", "Quiz 2 closes".
func title(name string) string {
	return strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(name), " is due"), " closes")
}

var (
	inClass = regexp.MustCompile(`(?i)\bin[- ]class\b|\bclass ?work\b|\bclass (activity|activities|participation)\b`)
	quiz    = regexp.MustCompile(`(?i)\bquiz`)
	project = regexp.MustCompile(`(?i)\bproject`)
)

func kindOf(e event) campus.DueKind {
	switch {
	case inClass.MatchString(e.Name):
		return campus.DueInClass
	case e.Module == "quiz" || quiz.MatchString(e.Name):
		return campus.DueQuiz
	case project.MatchString(e.Name):
		return campus.DueProject
	case e.Module == "assign":
		return campus.DueAssignment
	}
	return campus.DueOther
}

// A letter right after the number is part of the code, a word isn't: CSE103L, but ENR215 in ENR215DIMM25.
var code = regexp.MustCompile(`(?:^|[^A-Z0-9])([A-Z]{2,5}\d{3,4})(?:([A-Z])(?:[^A-Z0-9]|$))?`)

// CodeOf is the course code in a short name such as "CSE103_Section-1_Monsoon-2024", or empty.
func CodeOf(short string) string {
	m := code.FindStringSubmatch(strings.ToUpper(short))
	if m == nil {
		return ""
	}
	return m[1] + m[2]
}
