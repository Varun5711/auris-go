// Command make writes the pages beside it: the campus pages of one invented student, Meera Shah, who doesn't
// exist. The pages are for Monday 2 Nov 2026, three weeks before classes end, with the finals to come. They
// have the real pages' shape without their values. go generate ./test/pages runs it.
package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var ist = time.FixedZone("Asia/Kolkata", 19_800)

// course is one course this semester.
type course struct {
	id            int
	code, name    string
	prof, section string
	credits       float64
	registered    string // AURIS counts from this day
	slots         []slot
	absent        []string // days skipped, "09-04"
	authorised    []string
	cancelled     []string // days off, "09-17 16:00"
	parts         []part
	topics        []string
	exam          string // the end-semester exam, "2026-11-28 14:00"
	moodle        string // its short name there, or empty when it has nothing
	graded        bool
	grades        []item // its grade page on Moodle
}

// item is one row of a Moodle grade page: "Quiz|Quiz 1". got is empty while it isn't graded.
type item struct {
	what   string
	weight int
	got    string
	max    int
	said   string // as Moodle keeps it: a piece of a page
}

type slot struct{ day, start, end, room, from, to string }

// part is one graded part. got is empty while it isn't marked.
type part struct {
	kind, name string
	weight     int
	got        string // or "AB"
	max        int
}

const (
	starts   = "2026-08-03"
	ends     = "2026-11-22"
	lastDay  = "2026-10-31" // classes are marked up to here
	examFrom = "2026-09-21"
	examTo   = "2026-09-27"
)

var holidays = []string{"08-15", "08-28", "09-04", "09-14", "10-02", "10-20"}

func week(days, start, end, room string) []slot {
	var out []slot
	for d := range strings.SplitSeq(days, " ") {
		out = append(out, slot{d, start, end, room, starts, ends})
	}
	return out
}

func parts(end, mid int, midGot string, rest ...part) []part {
	return append([]part{
		{"End Semester Examination", "Written exam", end, "", end},
		{"Mid Semester Examination", "Written exam", mid, midGot, mid},
	}, rest...)
}

func other(name string, weight int, got string, most int) part {
	return part{"Other Components", name, weight, got, most}
}

var courses = []course{
	{
		id: 101, code: "CSE407", name: "Systems Programming", prof: "Nandini Rao", section: "Section 1", credits: 4, registered: "Jul 14, 2026, 12:22 PM",
		slots: []slot{
			{"Monday", "09:30", "11:00", "SEAS 104", starts, "2026-10-30"}, {"Tuesday", "09:30", "11:00", "SEAS 104", starts, "2026-10-30"},
			{"Wednesday", "09:30", "11:00", "SEAS 104", starts, "2026-10-30"}, {"Thursday", "16:00", "17:30", "SEAS Lab 2", starts, "2026-10-30"},
			{"Friday", "09:30", "11:00", "SEAS 104", starts, "2026-11-06"},
		},
		absent:    []string{"08-04", "08-07", "08-18", "08-24", "09-01", "09-08", "09-09", "09-29", "10-01", "10-06", "10-12", "10-27"},
		cancelled: []string{"09-17 16:00"},
		parts:     parts(40, 25, "17.5", other("Quiz 1", 5, "14", 20), other("Quiz 2", 5, "", 20), other("Lab Assignments", 15, "42", 50), other("Project", 10, "", 100)),
		topics:    []string{"Processes and threads", "CPU scheduling", "Synchronisation", "Deadlocks", "Memory management", "Virtual memory", "File systems", "Protection"},
		exam:      "2026-11-28 14:00", moodle: "CSE407 Section 1 Monsoon 2026",
		grades: []item{
			{"Quiz|Quiz 1", 5, "15.00", 20, ""},
			{"Quiz|Quiz 2", 5, "", 20, ""},
			{"Assignment|Lab Assignments", 15, "42.00", 50, "<p>Clean locking.</p><p>Free the buffer in <code>read_block</code> before you return.</p>"},
			{"Assignment|OS Project: Scheduler", 10, "", 100, ""},
		},
	},
	{
		id: 102, code: "MGT111", name: "Principles of Management", prof: "Arvind Kapadia", section: "Section 2", credits: 3, registered: "May 20, 2026, 12:12 PM",
		slots: week("Tuesday Thursday", "11:00", "12:30", "AMSOM 201"), absent: []string{"08-11", "08-27", "10-06", "10-22"}, authorised: []string{"09-10"},
		parts:  parts(35, 30, "21", other("Case Presentation", 15, "", 15), other("Surprise Quiz", 5, "AB", 10), other("Class Participation", 15, "", 15)),
		topics: []string{"Planning", "Organising", "Motivation", "Leadership", "Control"}, exam: "2026-11-30 09:30",
	},
	{
		id: 103, code: "CDC501", name: "Career Development", prof: "Tara Joshi", section: "Section 1", credits: 1, registered: "May 22, 2026, 11:05 AM",
		parts: []part{other("Portfolio", 100, "91", 100)}, graded: true,
	},
	{
		id: 104, code: "CSE332", name: "Computer Networks", prof: "Kabir Menon", section: "Section 1", credits: 3, registered: "May 20, 2026, 12:12 PM",
		slots: append(week("Monday Wednesday", "11:00", "12:30", "SEAS 210"), week("Friday", "14:00", "16:00", "SEAS Lab 1")...), absent: []string{"08-12", "09-07", "10-16"},
		parts:  parts(40, 30, "25.5", other("Assignment 1", 10, "9", 10), other("Assignment 2", 10, "", 10), other("Lab Work", 10, "", 10)),
		topics: []string{"Application layer", "Transport layer", "Congestion control", "Routing", "Link layer", "Wireless networks"}, exam: "2026-12-01 14:00", moodle: "CSE332_Section-1_Monsoon-2026",
		grades: []item{
			{"Assignment|Assignment 1: Sockets", 10, "9.00", 10, "<div>Handles partial reads well. Section 2.3 of <a>the notes</a> covers timeouts.</div>"},
			{"Assignment|Assignment 2: Routing", 10, "", 10, ""},
		},
	},
	{
		id: 105, code: "CSE350", name: "Machine Learning", prof: "Ishaan Bose", section: "Section 1", credits: 3, registered: "May 20, 2026, 12:13 PM",
		slots: week("Tuesday Thursday", "14:00", "15:30", "SEAS 305"), absent: []string{"08-06", "08-18", "09-03", "10-01", "10-13", "10-29"},
		parts:  parts(30, 20, "11", other("Quizzes", 20, "13", 20), other("Term Project", 30, "", 30)),
		topics: []string{"Linear models", "Regularisation", "Decision trees", "Ensembles", "Neural networks", "Clustering"}, exam: "2026-12-02 09:30", moodle: "CSE350 Section 1 Monsoon 2026",
		grades: []item{
			{"Quiz|Quizzes", 20, "13.00", 20, ""},
			{"Assignment|Term Project Proposal", 0, "Good", 0, "<p>Narrow the question before you collect data.</p>"},
		},
	},
	{
		id: 106, code: "MAT277", name: "Probability and Random Processes", prof: "Leela Krishnan", section: "Section 3", credits: 3, registered: "May 20, 2026, 12:14 PM",
		slots: week("Monday Wednesday", "14:00", "15:30", "SEAS 101"), absent: []string{"08-17", "09-02", "10-07", "10-26"}, cancelled: []string{"08-26 14:00", "11-04 14:00"},
		parts:  parts(50, 30, "14.5", other("Problem Sets", 20, "15", 20)),
		topics: []string{"Random variables", "Joint distributions", "Limit theorems", "Markov chains", "Poisson processes"}, exam: "2026-12-04 14:00", moodle: "MAT277 Section 3 Monsoon 2026",
		grades: []item{
			{"Assignment|Problem Sets", 20, "15.00", 20, "<p>Show your working in question 3.</p>"},
		},
	},
	{
		id: 107, code: "ENR215", name: "Design Thinking Studio", prof: "Farah Contractor", section: "Section 1", credits: 2, registered: "May 21, 2026, 09:40 AM",
		slots:  week("Saturday", "10:00", "13:00", "Makerspace"),
		parts:  []part{other("Studio Work", 40, "33", 40), other("Final Prototype", 60, "", 60)},
		topics: []string{"Observing", "Framing", "Prototyping", "Testing"}, moodle: "ENR215DIMM26",
		grades: []item{
			{"Assignment|Prototype Review", 0, "", 40, ""},
		},
	},
	{
		id: 108, code: "FAC121", name: "Writing and Reasoning", prof: "Joseph Dsouza", section: "Section 4", credits: 2, registered: "May 21, 2026, 09:41 AM",
		slots: append(week("Wednesday", "16:00", "17:30", "SAS 12"), week("Friday", "11:00", "12:30", "SAS 12")...), absent: []string{"10-16"},
		parts:  parts(30, 20, "17", other("Essay 1", 25, "21", 25), other("Essay 2", 25, "", 25)),
		topics: []string{"Claims and evidence", "Structure", "Counter-arguments", "Revision"}, exam: "2026-12-05 09:30", moodle: "FAC121 Section 4 Monsoon 2026",
		grades: []item{
			{"Assignment|Essay 1", 25, "21.00", 25, "<p>A strong claim.</p><ul><li>Cite the second source.</li><li>Cut the last paragraph.</li></ul>"},
			{"Assignment|Essay 2", 25, "", 25, ""},
		},
	},
	{
		id: 109, code: "HST160", name: "Cities of Gujarat", prof: "Mrinal Trivedi", section: "Section 1", credits: 1, registered: "Aug 12, 2026, 04:05 PM",
		slots: week("Monday", "16:00", "17:30", "SAS 3"), absent: []string{"08-31", "10-05", "10-19"},
		parts:  parts(50, 25, "18", other("Field Notes", 25, "", 25)),
		topics: []string{"Walled cities", "Ports and trade", "Mill towns"}, exam: "2026-12-07 14:00",
	},
}

// past is one semester on the transcript: "CODE|Name|credits|grade".
type past struct {
	name string
	rows []string
}

var transcript = []past{
	{"Monsoon Semester 2024", []string{"CSE100|Fundamentals of Programming|4|B+", "MAT142|Calculus|3|B-", "PHY101|Mechanics|4|C+", "FAC111|Foundations of Communication|2|A-", "ENR106|Engineering Drawing|3|B", "SPT101|Sports|0.5|P"}},
	{"Winter Semester 2025", []string{"CSE103|Data Structures|4|B", "MAT202|Linear Algebra|3|C+", "PHY102|Electromagnetism|4|C", "ECE101|Basic Electronics|3|B-", "PSY110|Introduction to Psychology|2|A-", "CDC101|Career Orientation|0.5|S"}},
	{"Summer Semester 2025", []string{"MGT105|Money and Markets|3|B+", "DES120|Visual Basics|2|A"}},
	{"Monsoon Semester 2025", []string{"CSE205|Algorithms|4|A-", "CSE210|Discrete Structures|3|B+", "ECE210|Digital Logic|3|B", "MAT210|Differential Equations|3|B-", "HST120|Histories of Science|2|A", "CSE220|Object Oriented Programming|4|A-"}},
	{"Winter Semester 2026", []string{"CSE250|Database Systems|4|A-", "CSE260|Computer Architecture|4|B", "MAT230|Statistics|3|B", "ENR200|Engineering Economics|2|B+", "CSE270|Web Development|3|A", "PSY210|Thinking and Deciding|2|A-"}},
}

var points = map[string]float64{"A": 4, "A-": 3.7, "B+": 3.3, "B": 3, "B-": 2.7, "C+": 2.3, "C": 2}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "make:", err)
		os.Exit(1)
	}
}

func run() error {
	pages := map[string]string{
		"auris-dashboard":  `<main><h2>Important Notifications &amp; Alerts</h2><p>Welcome back, Meera Shah</p></main>`,
		"auris-courses":    coursesPage(),
		"auris-attendance": attendancePage(),
		"auris-timetable":  timetablePage(),
		"auris-next":       nextPage(),
		"auris-exams":      examsPage(),
		"auris-marks":      marksPage(),
		"auris-grades":     gradesPage(),
		"auris-transcript": transcriptPage(),
		"auris-programme":  programmePage(),
		"auris-directory":  directoryPage(),
		"moodle-reports":   reportsPage(),
	}
	for _, c := range courses {
		pages[fmt.Sprintf("auris-classes-%d", c.id)] = classesPage(c)
		pages[fmt.Sprintf("auris-outline-%d", c.id)] = outlinePage(c)
		if c.moodle != "" {
			pages[fmt.Sprintf("moodle-report-%d", moodleID(c))] = reportPage(c)
		}
	}
	for name, page := range pages {
		if err := write(name+".html", []byte(page+"\n")); err != nil {
			return err
		}
	}
	due := map[string]any{"moodle-events.json": events()}
	for _, m := range []time.Month{time.October, time.November, time.December} {
		due[fmt.Sprintf("moodle-month-2026-%02d.json", m)] = month(2026, m)
	}
	for name, v := range due {
		b, err := json.MarshalIndent(v, "", " ")
		if err != nil {
			return err
		}
		if err := write(name, append(b, '\n')); err != nil {
			return err
		}
	}
	return nil
}

func write(name string, b []byte) error {
	return os.WriteFile(filepath.Join(".", name), b, 0o644)
}

// --- Classes held ---------------------------------------------------------

func date(s string) time.Time {
	t, err := time.ParseInLocation(time.DateOnly, s, ist)
	if err != nil {
		panic(err)
	}
	return t
}

type held struct {
	at     time.Time
	status string
}

// heldOf is the classes AURIS has marked: from registration, without holidays, exams and cancelled ones.
func heldOf(c course) []held {
	reg, err := time.ParseInLocation("Jan 02, 2006, 03:04 PM", c.registered, ist)
	if err != nil {
		panic(err)
	}
	var out []held
	for d := date(starts); !d.After(date(lastDay)); d = d.AddDate(0, 0, 1) {
		day := d.Format("01-02")
		exams := !d.Before(date(examFrom)) && !d.After(date(examTo))
		if exams || d.Before(reg) || slices.Contains(holidays, day) {
			continue
		}
		for _, s := range c.slots {
			if s.day != d.Weekday().String() || d.After(date(s.to)) || slices.Contains(c.cancelled, day+" "+s.start) {
				continue
			}
			at, _ := time.ParseInLocation("2006-01-02 15:04", d.Format("2006-01-02 ")+s.start, ist)
			h := held{at, "Present"}
			if slices.Contains(c.absent, day) {
				h.status = "Absent"
			} else if slices.Contains(c.authorised, day) {
				h.status = "Authorised Absence"
			}
			out = append(out, h)
		}
	}
	return out
}

func tally(hs []held) (present, absent, authorised int) {
	for _, h := range hs {
		switch h.status {
		case "Present":
			present++
		case "Absent":
			absent++
		default:
			authorised++
		}
	}
	return
}

// --- Pages ----------------------------------------------------------------

type page struct{ strings.Builder }

func (p *page) f(format string, args ...any) { fmt.Fprintf(p, format, args...) }

func table(id string, cols string, rows [][]string) string {
	var p page
	if id != "" {
		id = fmt.Sprintf(" id=%q", id)
	}
	p.f("<table%s><thead><tr>", id)
	for c := range strings.SplitSeq(cols, "|") {
		p.f("<th>%s</th>", c)
	}
	p.f("</tr></thead><tbody>\n")
	for _, r := range rows {
		p.f("<tr><td>%s</td></tr>\n", strings.Join(r, "</td><td>"))
	}
	p.f("</tbody></table>")
	return p.String()
}

func coursesPage() string {
	var p page
	p.f("<main><div><h1> My Courses </h1><h2>Monsoon Semester 2026</h2>\n<div id=\"cardView\">\n")
	var rows [][]string
	for _, c := range courses {
		n, _, au := tally(heldOf(c))
		q := fmt.Sprintf("courseId=%d&amp;sessionId=61", c.id)
		p.f("<div><div><h3>%s %s</h3><p><span>Professor %s</span></p></div><div><p>Registered: %s</p><p>Section: %s</p></div>", c.code, c.name, c.prof, c.registered, c.section)
		p.f("<div><a href=\"/studentv2/course/attendance?%s\">Attendance</a><p>Present: %d</p><p>Authorised Absence: %d</p></div>", q, n, au)
		p.f("<div><span>%g Credits</span><a href=\"/studentv2/courses/outline?%s\">Course Outline</a></div></div>\n", c.credits, q)
		rows = append(rows, []string{"COURSE101 Course Name", "Professor Name", "Section 1", "Semester", fmt.Sprintf("<a href=\"/studentv2/course/attendance?%s\">View</a>", q), "3"})
	}
	p.f("</div>\n%s</div></main>", table("enrolled-courses-table", "Course|Instructor|Section|Semester|Attendance|Credits", rows))
	return p.String()
}

func attendancePage() string {
	var p page
	p.f(`<main><div><h1> Semester Attendance Calendar </h1><div id="attendanceAlert"><h4>Attendance Warning</h4><p> Your attendance is below the required threshold in some subjects. </p></div>`)
	p.f(`<div><h3>Attendance Overview</h3><form><label>Semester:</label><select id="semesterFilter"><option> Monsoon 2026 </option></select></form></div><div id="attendance-stats">` + "\n")
	for _, c := range courses {
		n, a, au := tally(heldOf(c))
		total := n + a + au
		pct := 0.0
		if total > 0 {
			pct = float64(n) / float64(total) * 100
		}
		p.f("<div><h4>%s</h4><p>%.1f%% </p><div><p>Present: %d</p><p>Absent: %d</p><p>Total: %d</p><p>Registered: %s</p></div></div>\n", c.code, pct, n, a, total, c.registered)
	}
	p.f("</div></div></main>")
	return p.String()
}

func classesPage(c course) string {
	var p page
	p.f("<main><div><h1>Attendance Details</h1><h2>%s %s</h2><div><h3>Attendance Records</h3>\n", c.code, c.name)
	hs := heldOf(c)
	slices.Reverse(hs)
	if len(hs) == 0 {
		p.f("<p>No attendance records found.</p>")
	}
	var months []string
	byMonth := map[string][]held{}
	for _, h := range hs {
		m := h.at.Format("January 2006")
		if byMonth[m] == nil {
			months = append(months, m)
		}
		byMonth[m] = append(byMonth[m], h)
	}
	var rows [][]string
	for _, m := range months {
		p.f("<div><h4>%s</h4><div>\n", m)
		for _, h := range byMonth[m] {
			p.f("<div><div><div>%s</div><div><div>%s</div><div>%s</div></div></div><div><div>%s</div><div>%s</div></div></div>\n",
				h.status[:1], h.at.Format("Jan 02, 2006"), h.at.Weekday(), h.at.Format("15:04:05"), h.status)
		}
		p.f("</div></div>\n")
		n, a, au := tally(byMonth[m])
		rows = append(rows, []string{m, fmt.Sprint(n), fmt.Sprint(a), fmt.Sprint(au), fmt.Sprint(n + a + au)})
	}
	p.f("</div>\n<div><h3>Monthly Breakdown</h3>%s</div></div></main>", table("", "Month|Present|Absent|Authorised Absence|Total", rows))
	return p.String()
}

func outlinePage(c course) string {
	var p page
	p.f("<main><h1>Course Outline</h1><table><tbody><tr><td><h2>%s %s</h2></td></tr><tr><td><table><tbody><tr><td>Instructor</td><td>%s</td></tr><tr><td>Credits</td><td>%g</td></tr></tbody></table></td></tr>\n", c.code, c.name, c.prof, c.credits)
	var rows [][]string
	for _, x := range c.parts {
		rows = append(rows, []string{x.kind, x.name, fmt.Sprint(x.weight)})
	}
	p.f("<tr><td><h3>Assessment</h3>%s</td></tr>\n", table("", "Component|Assessment|Weight (%)", rows))
	rows = nil
	for i, t := range c.topics {
		rows = append(rows, []string{fmt.Sprintf("%d-%d", i*4+1, i*4+4), t, "Ideas and worked examples", "Course reader, part " + fmt.Sprint(i+1), "", ""})
	}
	p.f("<tr><td><h3>Session Plan</h3>%s</td></tr></tbody></table></main>", table("", "Session|Topic Title|Topic &amp; Subtopic Details|Readings, Cases, etc.|Activities|Important Dates", rows))
	return p.String()
}

func long(s string) string { return date(s).Format("2 Jan 2006") }

func timetablePage() string {
	var rows, off, exams [][]string
	for _, c := range courses {
		if len(c.slots) == 0 {
			continue
		}
		var li page
		for _, s := range c.slots {
			li.f("<li><span><span>%s</span> %s - %s</span><div>%s – %s</div><div>%s</div></li>", s.day, s.start, s.end, long(s.from), long(s.to), s.room)
		}
		rows = append(rows, []string{
			fmt.Sprintf("<div><div>%s</div><div>%s</div><div>%s</div></div>", c.code, c.name, c.section), "<ul>" + li.String() + "</ul>", c.slots[0].room,
			fmt.Sprintf(`<div>%s</div><a href="/cdn-cgi/l/email-protection#00">[email&#160;protected]</a>`, c.prof), fmt.Sprintf("%g", c.credits), "Registered",
		})
		for _, x := range c.cancelled {
			at, _ := time.ParseInLocation("2006-01-02 15:04", "2026-"+x, ist)
			for _, s := range c.slots {
				if s.day == at.Weekday().String() && strings.HasSuffix(x, s.start) {
					off = append(off, []string{c.code + " - " + c.name, at.Format("Jan 02, 2006"), s.start + ":00 - " + s.end + ":00", "Cancelled", at.AddDate(0, 0, -5).Format("Jan 02, 2006")})
				}
			}
		}
		exams = append(exams, []string{c.code + " - " + c.name, "Mid Semester", at(examFrom) + " - " + at(examTo), "Completed"})
		if c.exam != "" {
			exams = append(exams, []string{c.code + " - " + c.name, "End Semester", "Nov 23, 2026 - Dec 08, 2026", "Upcoming"})
		}
	}
	return fmt.Sprintf("<main><h1>Schedule</h1><h2>Course Schedule Summary</h2>\n%s\n<h2>All Cancelled Lectures (%d)</h2>\n%s\n<h2>Exam Week Periods (%d)</h2>\n%s%s\n</main>",
		table("", "Course|Schedule|Location|Instructor|Credits|Status", rows),
		len(off), table("", "Course|Original Date|Time|Status|Cancelled On", off),
		len(exams), strings.TrimSuffix(table("", "Course|Exam Type|Period|Status", exams), "\n"), popups)
}

func at(s string) string { return date(s).Format("Jan 02, 2006") }

// nextPage is the courses tab for the semester to come: what's registered, with its times and exam.
func nextPage() string {
	var rows [][]string
	for _, c := range []struct {
		code, name, section, times, exam string
		credits                          float64
	}{
		{"CSE424", "Compilers", "Section 2", "Mon 08:00–09:30|Wed 08:00–09:30|Thu 08:00–10:00", "Tue, 4 May 2027, 14:00", 4},
		{"CSE436", "Data Mining", "Section 1", "Tue 09:30–11:00|Thu 14:00–15:30", "Tue, 4 May 2027, 09:30", 4},
		{"MAT284", "Number Theory", "Section 1", "Mon 14:00–15:30|Wed 14:00–15:30", "Fri, 7 May 2027, 09:30", 3},
		{"ECO217", "Game Theory", "Section 1", "Mon 11:00–12:30|Wed 12:30–14:00", "Mon, 10 May 2027, 14:00", 3},
		{"HSS236", "Indian Cinema", "Section 3", "Tue 11:00–12:30|Thu 11:00–12:30", "Not scheduled yet", 3},
		{"ENR322", "Product Studio", "Section 1", "", "Not scheduled yet", 1.5},
	} {
		var li page
		for t := range strings.FieldsFuncSeq(c.times, func(r rune) bool { return r == '|' }) {
			li.f("<div>%s<span>(6 Jan – 18 Apr 2027)</span></div>", t)
		}
		rows = append(rows, []string{fmt.Sprintf("<div>%s</div><div>%s</div><a href=\"#\"><i></i>View outline</a>", c.code, c.name), fmt.Sprintf("%g", c.credits), fmt.Sprintf("<div>%s</div>%s", c.section, li.String()), c.exam, "<span>None</span>", "<span>None</span>"})
	}
	return fmt.Sprintf("<main><h1>Courses</h1><h2>Winter Semester 2027</h2><p>Registration has closed.</p>\n<h3>Registered Courses</h3>\n%s<h3>My Course Schedule</h3>\n%s<h3>My Preferences</h3>\n%s<h3>My Exam Clash Requests</h3>\n</main>",
		table("", "Course|Credits|Section and class times|End-semester exam|Prerequisite|Antirequisite", rows),
		table("", "Time|Mon|Tue|Wed|Thu|Fri", [][]string{{"08:00", "CSE424 Section 2", "", "CSE424 Section 2", "CSE424 Section 2", ""}}),
		table("", "#|Course|Section|Added|Dropped", [][]string{{"1", "CSE424 Compilers", "Section 2", "09 Dec 2026, 10:15", ""}, {"2", "MUS112 Choir", "Section 1", "09 Dec 2026, 10:21", "11 Dec 2026, 16:40"}}))
}

func examsPage() string {
	var end, mid [][]string
	day := date(examFrom)
	for _, c := range courses {
		if c.exam == "" {
			continue
		}
		name := fmt.Sprintf("%s - %s %s", c.code, c.name, c.section)
		t, _ := time.ParseInLocation("2006-01-02 15:04", c.exam, ist)
		end = append(end, []string{name, t.Format("2 Jan 2006"), t.Format("03:04 PM"), "Examination Hall 2"})
		mid = append(mid, []string{name, day.Format("Jan 02, 2006"), "10:00 AM", c.slots[0].room})
		if day.Before(date("2026-09-26")) {
			day = day.AddDate(0, 0, 1)
		}
	}
	return fmt.Sprintf("<main><h1>Exam Schedule</h1><h2>End Semester Exams</h2>\n%s\n<h2>Mid Semester Exams</h2>\n%s</main>",
		table("", "Course|Date|Time|Venue", end), table("", "Course|Date|Time|Venue", mid))
}

func marksPage() string {
	var rows [][]string
	for _, c := range courses {
		for _, x := range c.parts {
			if x.got == "" && x.name != "Quiz 2" {
				continue
			}
			name := x.name
			if strings.HasPrefix(x.kind, "Mid") {
				name = "Mid Semester Exam"
			}
			rows = append(rows, []string{fmt.Sprintf("<span>%s</span><span>%s</span>", c.code, c.name), c.section, x.kind, name, x.got, fmt.Sprint(x.max), checkBy(x), "<button>Verify</button>"})
		}
	}
	return "<main><h1>Examinations</h1><h2>My Marks</h2>\n" + table("marksTable", "Course|Roster|Evaluation Type|Component|Marks|Max Marks|Verification Deadline|Actions", rows) + "</main>"
}

// checkBy is the verification deadline, in the page's own style. None while a mark isn't out is a guess.
func checkBy(x part) string {
	switch {
	case x.got == "":
		return "-"
	case strings.HasPrefix(x.kind, "Mid"):
		return "10 Oct 2026"
	case x.got == "AB":
		return "5 Nov 2026"
	}
	return "10 Nov 2026"
}

// gradesPage has a row for every course. One that isn't graded says "Pending" with 0.00 points, as the real page does.
func gradesPage() string {
	var rows [][]string
	for _, c := range courses {
		row := []string{fmt.Sprintf("<span>%s</span><span>%s</span>", c.code, c.name), fmt.Sprintf("%g", c.credits), "N/A", "N/A", "N/A", "N/A", "", "N/A", "N/A", "Pending", "0.00", ""}
		for _, x := range c.parts {
			if strings.HasPrefix(x.kind, "Mid") {
				row[3] = fmt.Sprintf("%s/%d", x.got, x.max)
				n, a, au := tally(heldOf(c))
				row[7] = fmt.Sprintf("%.1f%%", float64(n)/float64(n+a+au)*100)
			}
		}
		if c.graded {
			row[4], row[5], row[6], row[8], row[9], row[10] = "91/100", "91/100", "A", "0", "A", "4.00"
		}
		rows = append(rows, row)
	}
	return "<main><h1>Examinations</h1><h2>My Grades</h2>\n" + table("gradesTable", "Course|Credits|End Semester Examination|Mid Semester Examination|Other Components|Total Combined Marks|Interim Grade Before Grade Drop|Attendance Percentage|Grade Drop|Final Grade After Grade Drop|Grade Points|Actions", rows) + "</main>"
}

// popups are on the page whether they're open or not.
const popups = `<div><h3>Cancelled Lectures for Systems Programming</h3><div><span>Sep 17, 2026</span><span>Cancelled</span></div><div>Time: 16:00:00 - 17:30:00</div></div>
<div><h3>Cancelled Lectures Details</h3><span></span></div>`

func transcriptPage() string {
	var body page
	var all, allCredits, earned float64
	for _, s := range transcript {
		var rows [][]string
		var sum, credits float64
		before := earned
		for _, r := range s.rows {
			f := strings.Split(r, "|")
			var c float64
			_, _ = fmt.Sscan(f[2], &c)
			earned += c
			pt := "0.00" // what the real page writes for a P or an S, which the averages leave out
			if v, ok := points[f[3]]; ok {
				pt = fmt.Sprintf("%.2f", v)
				sum += v * c
				credits += c
			}
			rows = append(rows, []string{f[0], f[1], f[2], f[3], pt})
		}
		all += sum
		allCredits += credits
		sgpa, cgpa := sum/credits, all/allCredits
		t := strings.TrimSuffix(table("", "Course Code|Course Title|Credits|Grade|Grade Points", rows), "</table>")
		body.f("<div><h4>%s</h4><p>SGPA: %.2f</p>\n%s<tfoot><tr><td>Semester Totals</td><td>%g</td><td>SGPA</td><td>%.2f</td></tr><tr><td>Cumulative Totals</td><td>%g</td><td>CGPA</td><td>%.2f</td></tr></tfoot></table></div>\n", s.name, sgpa, t, earned-before, sgpa, earned, cgpa)
	}
	return fmt.Sprintf("<main><h1>Examinations</h1><h2>Transcript</h2><div><p>Meera Shah</p><p>Current GPA</p><p>%.2f/4.0</p></div><div><p>Total Credits</p><p>%g</p></div>\n%s</main>", all/allCredits, earned, body.String())
}

func programmePage() string {
	row := func(name string, req, done, now float64) []string {
		return []string{name, fmt.Sprint(req), fmt.Sprint(done), fmt.Sprint(now), fmt.Sprint(req - done - now)}
	}
	cols := "Structure|<span>Required</span><span>Req.</span>|<span>Completed</span><span>Done</span>|<span>Enrolled</span><span>Enr.</span>|<span>Remaining</span><span>Rem.</span>"
	t := table("", cols, [][]string{row("Programme Core", 60, 36, 10), row("Programme Electives", 30, 6, 0), row("Mathematics and Science", 24, 18, 3), row("General Education", 26, 12, 9), row("Free Electives", 20, 3, 0)})
	inner := `<tr><td><table><thead><tr><th>Course Code</th><th>Course Name</th><th>Credits</th></tr></thead><tbody><tr><td>CSE205</td><td>Algorithms</td><td>4</td></tr></tbody></table></td></tr>`
	t = strings.ReplaceAll(t, "</td></tr>\n<tr><td>", "</td></tr>\n<tr><td>View courses</td></tr>\n"+inner+"\n<tr><td>")
	return "<main><h1>My Journey</h1><h2>Bachelor of Technology in Computer Science</h2>\n" + t + "</main>"
}

func directoryPage() string {
	rows := [][]string{
		{"CSE410", "Compilers", "School of Engineering and Applied Science", "4"},
		{"GER 111", "German for Beginners", "School of Arts and Sciences", "3"}, // the real page has that space
		{"CSE421", "Distributed Systems", "School of Engineering and Applied Science", "3"},
		{"CSE435", "Computer Vision", "School of Engineering and Applied Science", "3"},
		{"MAT310", "Optimisation", "School of Engineering and Applied Science", "3"},
		{"MGT205", "Marketing", "Amrut Mody School of Management", "3"},
		{"PSY220", "Social Psychology", "School of Arts and Sciences", "3"},
		{"DES210", "Typography", "School of Arts and Sciences", "1.5"},
	}
	return "<main><h1>Courses</h1><h2>Course Directory</h2>\n" + table("allCoursesTable", "Course Code|Course Name|School|Credits", rows) + "</main>"
}

// --- Moodle ---------------------------------------------------------------

func moodleID(c course) int { return 700 + c.id }

// reportsPage is the grade overview, last semester's course included. The table is filled up with empty rows.
func reportsPage() string {
	rows := [][]string{}
	link := func(id int, name string) string {
		return fmt.Sprintf(`<a href="https://lms.example.edu/course/user.php?mode=grade&amp;id=%d&amp;user=4021">%s</a>`, id, name)
	}
	for _, c := range courses {
		if c.moodle != "" {
			rows = append(rows, []string{link(moodleID(c), c.moodle), "-"})
		}
	}
	rows = append(rows, []string{link(655, "CSE250_Section-1_Winter-2026"), "81.50"}, []string{"", ""})
	return "<main><h1>Grades</h1>\n" + table("overview-grade", "Course name|Grade", rows) + "</main>"
}

// reportPage is one course's grades as Moodle nests them: the course's name, the items under a cell that indents
// them, and the total.
func reportPage(c course) string {
	var p page
	p.f("<main><h1>%s</h1><h2>User report</h2>\n<table><thead><tr>", c.name)
	for _, h := range []string{"Grade item", "Calculated weight", "Grade", "Range", "Percentage", "Feedback", "Contribution to course total"} {
		p.f("<th>%s</th>", h)
	}
	p.f("</tr></thead><tbody>\n<tr><td rowspan=\"%d\"></td><th colspan=\"7\">%s</th></tr>\n", len(c.grades)+2, c.moodle)
	sum := 0.0
	for _, i := range c.grades {
		kind, name, _ := strings.Cut(i.what, "|")
		got, percent, share, weight, most := cmp.Or(i.got, "-"), "-", "-", "-", "-"
		if i.weight > 0 {
			weight = fmt.Sprintf("%d.00 %%", i.weight)
		}
		if i.max > 0 {
			most = fmt.Sprintf("0–%d", i.max)
		}
		var n float64
		if _, err := fmt.Sscan(i.got, &n); err == nil {
			percent = fmt.Sprintf("%.2f %%", n/float64(i.max)*100)
			share = fmt.Sprintf("%.2f %%", n/float64(i.max)*float64(i.weight))
			sum += n / float64(i.max) * float64(i.weight)
		}
		p.f("<tr><th><span>%s</span><div><a>%s</a></div></th><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>\n", kind, name, weight, got, most, percent, cmp.Or(i.said, "&nbsp;"), share)
	}
	p.f("<tr><th><span>Aggregation</span><div>Course total</div></th><td>-</td><td>%.2f</td><td>0–100</td><td>%.2f %%</td><td>&nbsp;</td><td>-</td></tr>\n</tbody></table></main>", sum, sum)
	return p.String()
}

type event struct {
	ID       int            `json:"id"`
	Name     string         `json:"name"`
	Module   string         `json:"modulename"`
	Type     string         `json:"eventtype"`
	Start    int64          `json:"timestart"`
	Sort     int64          `json:"timesort"`
	Overdue  bool           `json:"overdue"`
	Course   map[string]any `json:"course,omitempty"`
	URL      string         `json:"url"`
	ViewURL  string         `json:"viewurl"`
	IsAction bool           `json:"isactionevent"`
	Action   *action        `json:"action"`
}

// action is what Moodle asks of the student: nil once it's handed in.
type action struct {
	Name       string `json:"name"`
	Actionable bool   `json:"actionable"`
}

func events() []event {
	var out []event
	for i, e := range []struct{ code, name, module, kind, at, work string }{
		{"CSE332", "Assignment 1: Sockets is due", "assign", "due", "2026-10-09 23:59", "in"},
		{"CSE407", "Quiz 1 opens", "quiz", "open", "2026-10-12 09:30", ""},
		{"CSE407", "Quiz 1 closes", "quiz", "close", "2026-10-12 09:50", ""},
		{"FAC121", "Essay 1 is due", "assign", "due", "2026-10-18 23:59", "in"},
		{"MAT277", "Problem Set 5 is due", "assign", "due", "2026-10-30 17:00", "open"},
		{"CSE407", "In-Class Learning and Activities for Week 13 is due", "assign", "due", "2026-11-03 11:00", "room"},
		{"CSE332", "Assignment 2: Routing is due", "assign", "due", "2026-11-03 23:59", "open"},
		{"MAT277", "Problem Set 6 is due", "assign", "due", "2026-11-05 17:00", "open"},
		{"CSE407", "Quiz 2 opens", "quiz", "open", "2026-11-06 09:30", ""},
		{"CSE407", "Quiz 2 closes", "quiz", "close", "2026-11-06 09:50", ""},
		{"ENR215", "Prototype Review is due", "assign", "due", "2026-11-07 10:00", "room"},
		{"CSE350", "Term Project Proposal is due", "assign", "due", "2026-11-08 23:59", "open"},
		{"FAC121", "Essay 2 is due", "assign", "due", "2026-11-15 23:59", "open"},
		{"CSE407", "OS Project: Scheduler is due", "assign", "due", "2026-11-18 23:59", "in"},
		{"CSE350", "Term Project Report is due", "assign", "due", "2026-11-20 23:59", "open"},
		{"", "Library books return", "", "site", "2026-11-20 18:00", ""},
	} {
		t, err := time.ParseInLocation("2006-01-02 15:04", e.at, ist)
		if err != nil {
			panic(err)
		}
		id := 5001 + i
		view := fmt.Sprintf("https://lms.example.edu/calendar/view.php?view=day&time=%d", t.Unix())
		ev := event{ID: id, Name: e.name, Module: e.module, Type: e.kind, Start: t.Unix(), Sort: t.Unix(), ViewURL: view, URL: view, IsAction: e.work == "open" || e.work == "room"}
		if ev.IsAction {
			ev.Action = &action{Name: "Add submission", Actionable: e.work == "open"}
		}
		if e.module != "" {
			ev.URL = fmt.Sprintf("https://lms.example.edu/mod/%s/view.php?id=%d", e.module, 9000+i)
		}
		if e.kind == "open" {
			ev.URL = fmt.Sprintf("https://lms.example.edu/mod/%s/view.php?id=%d", e.module, 9001+i) // the page it closes on
		}
		for _, c := range courses {
			if c.code == e.code {
				ev.Course = map[string]any{"id": moodleID(c), "shortname": c.moodle, "fullname": c.name}
			}
		}
		out = append(out, ev)
	}
	return out
}

// month is the reply for one month, as Moodle nests it: weeks, days, events.
func month(year int, m time.Month) any {
	var weeks []any
	var days []any
	for d := time.Date(year, m, 1, 0, 0, 0, 0, ist); d.Month() == m; d = d.AddDate(0, 0, 1) {
		on := []event{}
		for _, e := range events() {
			if time.Unix(e.Start, 0).In(ist).Format(time.DateOnly) == d.Format(time.DateOnly) {
				on = append(on, e)
			}
		}
		days = append(days, map[string]any{"mday": d.Day(), "timestamp": d.Unix(), "hasevents": len(on) > 0, "events": on})
		if d.Weekday() == time.Sunday || d.AddDate(0, 0, 1).Month() != m {
			weeks = append(weeks, map[string]any{"days": days})
			days = nil
		}
	}
	return []any{map[string]any{"error": false, "data": map[string]any{"view": "month", "courseid": 1, "weeks": weeks}}}
}
