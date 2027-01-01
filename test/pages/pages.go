// Package pages is the campus pages of one invented student, to try code on without anyone's own.
// go generate writes them.
package pages

import "embed"

//go:generate go run ./make

// Today is the day the pages are for: a Monday with classes, everything before it marked, and the finals
// to come.
const Today = "2026-11-02"

// FS is every page: auris-<page>.html, auris-classes-<courseId>.html, auris-outline-<courseId>.html,
// moodle-month-<year>-<month>.json as Moodle answers it, October to December 2026, moodle-reports.html, and
// moodle-report-<id>.html, by Moodle's own id for the course.
//
//go:embed *.html *.json
var FS embed.FS
