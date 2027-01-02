package auris_test

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/auris"
)

// fixture reads one of the invented student's pages.
func fixture[T any](t *testing.T, name string, read func(io.Reader) (T, error)) T {
	t.Helper()
	b, err := os.ReadFile("../pages/auris-" + name + ".html")
	if err != nil {
		t.Fatal(err)
	}
	v, err := read(strings.NewReader(string(b)))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return v
}

func at(s string) time.Time {
	v, err := time.ParseInLocation("2006-01-02 15:04", s, campus.India)
	if err != nil {
		panic(err)
	}
	return v
}

func TestReadCourses(t *testing.T) {
	got := fixture(t, "courses", auris.ReadCourses)
	if len(got) != 9 {
		t.Fatalf("%d courses, want 9", len(got))
	}
	want := campus.Course{Code: "CSE407", Name: "Systems Programming", Section: "Section 1", Professor: "Nandini Rao", Credits: 4, CourseID: "101", SessionID: "61"}
	if got[0] != want {
		t.Errorf("first course = %+v, want %+v", got[0], want)
	}
}

// Every course's class list adds up to its attendance card.
func TestClassesMatchAttendance(t *testing.T) {
	cards := fixture(t, "attendance", auris.ReadAttendance)
	courses := fixture(t, "courses", auris.ReadCourses)
	for i, a := range cards {
		n := map[campus.Status]int{}
		for _, r := range fixture(t, "classes-"+courses[i].CourseID, auris.ReadClasses) {
			n[r.Status]++
		}
		if n[campus.Present] != a.Present || n[campus.Absent] != a.Absent || n[campus.Authorised] != a.Authorised {
			t.Errorf("%s: classes %v, card %+v", a.Code, n, a)
		}
	}
	os := fixture(t, "classes-101", auris.ReadClasses)
	if want := at("2026-08-03 09:30"); !os[0].At.Equal(want) {
		t.Errorf("first class = %v, want %v", os[0].At, want)
	}
}

func TestReadOutline(t *testing.T) {
	got := fixture(t, "outline-101", auris.ReadOutline)
	sum := 0.0
	for _, p := range got.Parts {
		sum += p.Weight
	}
	if len(got.Parts) != 6 || sum != 100 {
		t.Errorf("%d parts worth %v, want 6 worth 100", len(got.Parts), sum)
	}
	if len(got.Topics) != 8 || got.Topics[1].Title != "CPU scheduling" || got.Topics[1].Detail == "" || got.Topics[1].Reading != "Course reader, part 2" {
		t.Errorf("topics = %+v", got.Topics)
	}
}

func TestReadTimetable(t *testing.T) {
	got := fixture(t, "timetable", auris.ReadTimetable)
	if len(got.Slots) != 18 {
		t.Errorf("%d slots, want 18", len(got.Slots))
	}
	want := campus.Slot{
		Code: "CSE407", Name: "Systems Programming", Section: "Section 1", Professor: "Nandini Rao", Credits: 4,
		Day: time.Monday, Start: "09:30", End: "11:00", From: at("2026-08-03 00:00"), To: at("2026-10-30 00:00"), Room: "SEAS 104",
	}
	if got.Slots[0] != want {
		t.Errorf("first slot = %+v, want %+v", got.Slots[0], want)
	}
	if len(got.Cancelled) != 3 || !got.Cancelled[0].Start.Equal(at("2026-09-17 16:00")) || !got.Cancelled[0].End.Equal(at("2026-09-17 17:30")) {
		t.Errorf("cancelled = %+v", got.Cancelled)
	}
	if w := got.ExamWeeks; len(w) != 15 || w[0].Kind != "Mid Semester" || !w[0].To.Equal(at("2026-09-27 00:00")) {
		t.Errorf("exam weeks = %+v", w)
	}
}

// Both of the page's date styles are read, and each exam knows which kind it is.
func TestReadExams(t *testing.T) {
	got := fixture(t, "exams", auris.ReadExams)
	n := map[string]int{}
	for _, e := range got {
		n[e.Kind]++
		if e.Code == "CSE407" && e.Kind == "End semester" && !e.At.Equal(at("2026-11-28 14:00")) {
			t.Errorf("CSE407's final is at %v", e.At)
		}
	}
	if n["End semester"] != 7 || n["Mid semester"] != 7 || got[0].Kind != "Mid semester" {
		t.Errorf("exams = %v, first %+v", n, got[0])
	}
}

func TestReadMarksAndGrades(t *testing.T) {
	marks := fixture(t, "marks", auris.ReadMarks)
	if m := marks[0]; m.Code != "CSE407" || m.Name != "Systems Programming" || m.Scored == nil || *m.Scored != 17.5 || m.Max != 25 {
		t.Errorf("first mark = %+v", m)
	}
	if m := marks[2]; m.Component != "Quiz 2" || m.Scored != nil {
		t.Errorf("Quiz 2 = %+v, want no mark yet", m)
	}
	if m := marks[0]; !m.Check.Equal(at("2026-10-10 00:00")) || m.Absent {
		t.Errorf("CSE407's mid = %+v, want it checked by 10 Oct", m)
	}
	away := 0
	for _, m := range marks {
		if m.Absent {
			away++
			if m.Code != "MGT111" || *m.Scored != 0 || !m.Check.Equal(at("2026-11-05 00:00")) {
				t.Errorf("absent = %+v, want MGT111's quiz, to check by 5 Nov", m)
			}
		}
	}
	if away != 1 {
		t.Errorf("%d absences, want 1", away)
	}
	grades := fixture(t, "grades", auris.ReadGrades)
	if g := grades[0]; g.EndSem != nil || g.MidSem == nil || g.MidSem.Got != 17.5 || g.Attendance == nil || *g.Attendance != 77.8 || g.Final != "" || g.Points != nil {
		t.Errorf("CSE407 = %+v", g)
	}
	if g := grades[2]; g.Final != "A" || g.Points == nil || *g.Points != 4 || g.Attendance != nil {
		t.Errorf("CDC501 = %+v", g)
	}
}

// A grade that attendance took down keeps both grades.
func TestReadGradesWithDrop(t *testing.T) {
	const cols = "Course|Credits|End Semester Examination|Mid Semester Examination|Other Components|Total Combined Marks|Interim Grade Before Grade Drop|Attendance Percentage|Grade Drop|Final Grade After Grade Drop|Grade Points|Actions"
	page := "<main><table id=gradesTable><thead><tr><th>" + strings.ReplaceAll(cols, "|", "<th>") + "</thead><tbody><tr><td>" +
		strings.ReplaceAll("<span>CSE407</span><span>Systems Programming</span>|4|35.5/40|20/30|25/30|80.5|A-|71.4%|1|B+|3.3|", "|", "<td>") + "</table></main>"
	got, err := auris.ReadGrades(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	if g := got[0]; g.EndSem.Got != 35.5 || g.Total.Max != 100 || g.Interim != "A-" || g.Drop != "1" || g.Final != "B+" || *g.Points != 3.3 {
		t.Errorf("grade = %+v", g)
	}
}

func TestReadTranscript(t *testing.T) {
	got := fixture(t, "transcript", auris.ReadTranscript)
	if got.CGPA != 3.16 || got.Scale != 4 || got.Credits != 75 || len(got.Semesters) != 5 {
		t.Fatalf("transcript = %v of %v, %v credits, %d semesters", got.CGPA, got.Scale, got.Credits, len(got.Semesters))
	}
	first := got.Semesters[0]
	if first.Name != "Monsoon 2024" || first.SGPA != 2.93 || len(first.Results) != 6 || first.Results[5].Points != nil {
		t.Errorf("first semester = %+v", first)
	}
	if name := got.Semesters[2].Name; name != "Summer 2025" {
		t.Errorf("third semester = %s, want Summer 2025", name)
	}
}

func TestReadProgrammeAndDirectory(t *testing.T) {
	got := fixture(t, "programme", auris.ReadProgramme)
	if want := (campus.Requirement{Name: "Programme Core", Required: 60, Completed: 36, Enrolled: 10, Remaining: 14}); len(got) != 5 || got[0] != want {
		t.Errorf("programme = %+v, want 5 starting %+v", got, want)
	}
	if d := fixture(t, "directory", auris.ReadDirectory); len(d) != 8 || d[7].Credits != 1.5 || d[1].Code != "GER111" { // written "GER 111"
		t.Errorf("directory = %+v", d)
	}
}

// Whatever comes instead of a page, every reader says it changed: never an empty list, never zeroes.
func TestReadersRefuseOtherPages(t *testing.T) {
	readers := map[string]func(io.Reader) error{
		"courses":    errOf(auris.ReadCourses),
		"attendance": errOf(auris.ReadAttendance),
		"classes":    errOf(auris.ReadClasses),
		"outline":    errOf(auris.ReadOutline),
		"timetable":  errOf(auris.ReadTimetable),
		"exams":      errOf(auris.ReadExams),
		"marks":      errOf(auris.ReadMarks),
		"grades":     errOf(auris.ReadGrades),
		"transcript": errOf(auris.ReadTranscript),
		"programme":  errOf(auris.ReadProgramme),
		"directory":  errOf(auris.ReadDirectory),
	}
	pages := map[string]string{
		"empty":      "",
		"no content": "<main></main>",
		"signed out": `<main><h2>Sign in to your account</h2><a href="/auth/google">Sign in with Google</a></main>`,
		"not found":  "<main><h2>Page Not Found</h2></main>",
		"new layout": "<main><h1>Grades</h1><table><thead><tr><th>Subject</th><th>Result</th></tr></thead><tbody><tr><td>CSE407</td><td>A</td></tr></tbody></table></main>",
	}
	for name, read := range readers {
		for what, page := range pages {
			if err := read(strings.NewReader(page)); !errors.Is(err, auris.ErrChanged) {
				t.Errorf("%s, %s page: err = %v, want ErrChanged", name, what, err)
			}
		}
	}
}

func errOf[T any](read func(io.Reader) (T, error)) func(io.Reader) error {
	return func(r io.Reader) error { _, err := read(r); return err }
}

// One cell that can't be read refuses the page: half a page would pass for all of it.
func TestReadersRefuseBrokenCells(t *testing.T) {
	for _, c := range []struct {
		page, old, new string
		read           func(io.Reader) error
	}{
		{"marks", "<td>17.5</td>", "<td>17.5.2</td>", errOf(auris.ReadMarks)},
		{"marks", "<td>25</td>", "<td></td>", errOf(auris.ReadMarks)},
		{"exams", "28 Nov 2026", "28/11/26", errOf(auris.ReadExams)},
		{"timetable", "3 Aug 2026", "August", errOf(auris.ReadTimetable)},
		{"transcript", "<td>3.30</td>", "<td>good</td>", errOf(auris.ReadTranscript)},
		{"classes-101", "<div>Absent</div>", "<div>Excused</div>", errOf(auris.ReadClasses)},
		{"courses", "4 Credits", "four", errOf(auris.ReadCourses)},
		{"programme", "<td>Programme Core</td>", "<td></td>", errOf(auris.ReadProgramme)},
	} {
		b, err := os.ReadFile("../pages/auris-" + c.page + ".html")
		if err != nil {
			t.Fatal(err)
		}
		broken := strings.Replace(string(b), c.old, c.new, 1)
		if broken == string(b) {
			t.Fatalf("%s has no %s", c.page, c.old)
		}
		if err := c.read(strings.NewReader(broken)); !errors.Is(err, auris.ErrChanged) {
			t.Errorf("%s with %q: err = %v, want ErrChanged", c.page, c.new, err)
		}
	}
}

// A page that says there is nothing is empty, not changed.
func TestReadersBelieveNothing(t *testing.T) {
	for i, read := range []func(io.Reader) error{errOf(auris.ReadClasses), errOf(auris.ReadExams), errOf(auris.ReadMarks), errOf(auris.ReadGrades), errOf(auris.ReadTranscript)} {
		page := "<main><h2>Examinations</h2><p>No records found.</p></main>"
		if err := read(strings.NewReader(page)); err != nil {
			t.Errorf("reader %d: %v", i, err)
		}
	}
	if got := fixture(t, "classes-103", auris.ReadClasses); len(got) != 0 {
		t.Error(fmt.Sprint("CDC501 has classes: ", got))
	}
}

// Without its buttons, and with its links cut short, a page still reads.
func TestReadersTakeCleanedPages(t *testing.T) {
	for _, c := range []struct {
		page, old, new string
		read           func(io.Reader) error
	}{
		{"marks", "<button>Verify</button>", "", errOf(auris.ReadMarks)},
		{"courses", `href="/studentv2/course/`, `href="course/`, errOf(auris.ReadCourses)},
		{"timetable", ` href="/cdn-cgi/l/email-protection#00"`, "", errOf(auris.ReadTimetable)},
	} {
		b, err := os.ReadFile("../pages/auris-" + c.page + ".html")
		if err != nil {
			t.Fatal(err)
		}
		page := strings.ReplaceAll(string(b), c.old, c.new)
		if page == string(b) {
			t.Fatalf("%s has no %s", c.page, c.old)
		}
		if err := c.read(strings.NewReader(page)); err != nil {
			t.Errorf("%s: %v", c.page, err)
		}
	}
}
