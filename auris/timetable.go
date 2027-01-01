package auris

import (
	"io"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/Varun5711/auris-go"
)

var (
	slotLine = regexp.MustCompile(`(\w+day) (\d{2}:\d{2}) [–-] (\d{2}:\d{2}).*?(\d{1,2} \w{3,9} \d{4}) [–-] (\d{1,2} \w{3,9} \d{4}) ?(.*)$`)
	// These two are left out of the page when there are none. The count tells them from the page's hidden
	// pop-ups, "Cancelled Lectures for Systems Programming", which have no table.
	timetableSections = regexp.MustCompile(`(?:Cancelled Lectures|Exam Week).*\(\d+\)$`)
	clockSpan         = regexp.MustCompile(`^(\d{2}:\d{2}(?::\d{2})?) [–-] (\d{2}:\d{2}(?::\d{2})?)$`)
)

// ReadTimetable reads the schedule summary.
func ReadTimetable(r io.Reader) (campus.Timetable, error) {
	doc, err := parse(r)
	if err != nil {
		return campus.Timetable{}, err
	}
	var t campus.Timetable
	schedule, off, weeks := tablesOf(doc, "Course", "Schedule"), tablesOf(doc, "Course", "Original Date", "Time"), tablesOf(doc, "Course", "Exam Type", "Period")
	if err := known(doc, timetableSections, schedule, off, weeks); err != nil {
		return campus.Timetable{}, err
	}
	weekly, err := read(doc, schedule, "the timetable", rowOf)
	if err != nil {
		return campus.Timetable{}, err
	}
	for _, s := range weekly {
		t.Slots = append(t.Slots, s.slots...)
		if s.dropped != "" {
			t.Dropped = append(t.Dropped, s.dropped)
		}
	}
	if len(off) > 0 {
		if t.Cancelled, err = read(doc, off, "cancelled lectures", cancelledOf); err != nil {
			return campus.Timetable{}, err
		}
	}
	if len(weeks) > 0 {
		if t.ExamWeeks, err = read(doc, weeks, "exam weeks", examWeekOf); err != nil {
			return campus.Timetable{}, err
		}
	}
	return t, nil
}

// scheduled is one course's row: its slots, or its code when it was dropped.
type scheduled struct {
	slots   []campus.Slot
	dropped string
}

func rowOf(_ table, r row) (scheduled, bool, error) {
	if s := strings.ToLower(r.text("Status")); strings.HasPrefix(s, "drop") || strings.HasPrefix(s, "withdr") {
		code, _, err := r.course("Course")
		return scheduled{dropped: code}, true, err
	}
	slots, err := slotsOf(r)
	return scheduled{slots: slots}, true, err
}

func slotsOf(r row) ([]campus.Slot, error) {
	who := linesOf(r.cell("Course"))
	if len(who) == 0 {
		return nil, changed("a row of the timetable has no course")
	}
	code, rest, ok := codeOf(who[0])
	if !ok || rest != "" {
		return nil, changed("%q isn't a course", r.text("Course"))
	}
	base := campus.Slot{Code: code, Professor: teacherOf(r.cell("Instructor"))}
	if len(who) > 1 {
		base.Name = who[1]
	}
	if len(who) > 2 {
		base.Section = who[2]
	}
	if c, err := number(r.text("Credits")); err != nil {
		return nil, err
	} else if c != nil {
		base.Credits = *c
	}
	var out []campus.Slot
	for _, li := range r.cell("Schedule").Find("li").EachIter() {
		m := slotLine.FindStringSubmatch(textOf(li))
		if m == nil {
			return nil, changed("a class time for %s can't be read", base.Code)
		}
		s := base
		day, ok := weekdays[m[1]]
		from, err := dateOf(m[4])
		to, err2 := dateOf(m[5])
		if !ok || err != nil || err2 != nil {
			return nil, changed("a class time for %s can't be read", base.Code)
		}
		s.Day, s.Start, s.End, s.From, s.To, s.Room = day, m[2], m[3], from, to, m[6]
		if strings.HasPrefix(s.Room, "No ") { // "No Class Room, No Building"
			s.Room = ""
		}
		out = append(out, s)
	}
	if len(out) == 0 && strings.Contains(r.text("Schedule"), ":") {
		return nil, changed("the class times for %s can't be read", base.Code)
	}
	return out, nil
}

// teacherOf is the instructor without the address, which the page hides.
func teacherOf(s *goquery.Selection) string {
	var names []string
	for _, l := range linesOf(s) {
		if !strings.Contains(l, "@") && !strings.Contains(l, "protected]") {
			names = append(names, strings.TrimPrefix(l, "Professor "))
		}
	}
	return strings.Join(names, " ")
}

func cancelledOf(_ table, r row) (campus.Cancelled, bool, error) {
	code, _, err := r.course("Course")
	if err != nil {
		return campus.Cancelled{}, false, err
	}
	m := clockSpan.FindStringSubmatch(r.text("Time"))
	if m == nil {
		return campus.Cancelled{}, false, changed("%q isn't a class time", r.text("Time"))
	}
	c := campus.Cancelled{Code: code}
	if c.Start, err = moment(r.text("Original Date"), m[1]); err != nil {
		return campus.Cancelled{}, false, err
	}
	c.End, err = moment(r.text("Original Date"), m[2])
	return c, true, err
}

func examWeekOf(_ table, r row) (campus.ExamWeek, bool, error) {
	code, _, err := r.course("Course")
	w := campus.ExamWeek{Code: code, Kind: r.text("Exam Type")}
	period := r.text("Period")
	d := someDate.FindAllString(period, 2)
	if err == nil && len(d) != 2 && !blank(period) {
		return w, false, changed("%q isn't a period", period)
	}
	if err == nil && len(d) == 2 {
		if w.From, err = dateOf(d[0]); err == nil {
			w.To, err = dateOf(d[1])
		}
	}
	return w, true, err
}
