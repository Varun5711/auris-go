// Package campus is what Ahmedabad University's AURIS and Moodle say about a student, as Go values: attendance,
// timetable, marks, transcript and what's due.
//
// Packages auris and moodle read these out of a page. Packages attendance, gpa and study do the maths on them, and know
// neither site, so values from anywhere else work as well. Nothing here makes a request, keeps anything or looks at the
// clock: pages and times are given to it.
package campus

import "time"

// India is where every date and time on campus is. It has no daylight saving, so no zone file is needed.
var India = time.FixedZone("Asia/Kolkata", 5*60*60+30*60)

// Day is midnight in India on t's day there.
func Day(t time.Time) time.Time {
	y, m, d := t.In(India).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, India)
}
