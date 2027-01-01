// Command attendance answers "can I skip this class?" for every course.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/attendance"
	"github.com/Varun5711/auris-go/auris"
	"github.com/Varun5711/auris-go/test/pages"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "attendance:", err)
		os.Exit(1)
	}
}

func run() error {
	page, err := pages.FS.Open("auris-attendance.html")
	if err != nil {
		return err
	}
	defer page.Close()
	courses, err := auris.ReadAttendance(page)
	if err != nil {
		return err
	}
	schedule, err := pages.FS.Open("auris-timetable.html")
	if err != nil {
		return err
	}
	defer schedule.Close()
	timetable, err := auris.ReadTimetable(schedule)
	if err != nil {
		return err
	}

	// AURIS says what was held. The timetable says what's still to come.
	today := time.Date(2026, time.November, 2, 0, 0, 0, 0, campus.India)
	classes := attendance.Classes(timetable, nil, today, today.AddDate(0, 1, 0))
	ahead := attendance.Ahead(classes, today)
	for _, c := range courses {
		s := attendance.Stand(c, ahead[c.Code], attendance.Rule{Required: 75})
		switch {
		case s.Verdict() == attendance.Unknown:
			fmt.Printf("%s: no classes yet\n", s.Code)
		case s.Recover > 0:
			fmt.Printf("%s: go to the next %d\n", s.Code, s.Recover)
		default:
			fmt.Printf("%s: %d skips left\n", s.Code, s.Left)
		}
	}
	return nil
}
