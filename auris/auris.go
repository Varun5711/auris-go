// Package auris reads AURIS 2's pages. It's given a page's main element and never fetches one. The
// pages have few ids, so it reads by headings and words, as a person would.
package auris

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/internal/page"
)

// ErrChanged is a page that isn't laid out as expected: AURIS changed, or it's the wrong page. An error that is one also
// has Shape() string: what went wrong, with what it quotes from the page masked, so it can be sent to someone.
var ErrChanged = errors.New("auris: the page has changed")

var (
	coded    = regexp.MustCompile(`^([A-Z]{2,5}) ?(\d{2,4}[A-Z]*)(?:[\s:–-]+(.*))?$`)
	part     = regexp.MustCompile(`^([A-Z])(?:\s*[:–-]\s*(.*))?$`) // "L", or "L - Computer Networks"
	someDate = regexp.MustCompile(`[A-Z][a-z]{2,8} \d{1,2}, \d{4}|\d{1,2} [A-Z][a-z]{2,8} \d{4}`)
	none     = regexp.MustCompile(`(?i)\bno\b[^.]{0,40}\b(found|available|scheduled|records?|data|yet)\b|\bnot (yet )?(been )?(announced|published|available|scheduled)`)
)

func parse(r io.Reader) (*goquery.Document, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("auris: parse: %w", err)
	}
	return doc, nil
}

func changed(format string, args ...any) error {
	return page.Changed(ErrChanged, format, args...)
}

// linesOf is an element's visible text, one piece for each text inside it.
func linesOf(s *goquery.Selection) []string { return page.Lines(s) }

// textOf is linesOf with a space between, so cells don't run together.
func textOf(s *goquery.Selection) string { return strings.Join(linesOf(s), " ") }

// climb is the closest element around s, or s itself, that fits; nil when none does.
func climb(s *goquery.Selection, fits func(*goquery.Selection) bool) *goquery.Selection {
	for ; s.Length() > 0; s = s.Parent() {
		if fits(s) {
			return s
		}
	}
	return nil
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// codeOf reads a course's code and what follows it. A lab's own letter is part of the code: "CSE332 L" is CSE332L.
// So is a stray space: AURIS's directory has a "GER 111".
func codeOf(s string) (code, title string, ok bool) {
	m := coded.FindStringSubmatch(s)
	if m == nil {
		return "", "", false
	}
	if p := part.FindStringSubmatch(m[3]); p != nil {
		return m[1] + m[2] + p[1], p[2], true
	}
	return m[1] + m[2], m[3], true
}

// blank is how an empty cell is written.
func blank(s string) bool {
	switch strings.ToUpper(s) {
	case "", "-", "--", "–", "—", "N/A", "NA", "TBA", "TBD":
		return true
	}
	return false
}

// number reads "35.5" or "30%". A blank is nil.
func number(s string) (*float64, error) {
	if blank(s) {
		return nil, nil
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "%")), 64)
	if err != nil {
		return nil, changed("%q isn't a number", s)
	}
	return &f, nil
}

// amount is number where a blank isn't allowed.
func amount(s string) (float64, error) {
	f, err := number(s)
	if err == nil && f == nil {
		err = changed("a number is missing")
	}
	if err != nil {
		return 0, err
	}
	return *f, nil
}

// dateOf reads "Nov 06, 2026" or "6 Nov 2026".
func dateOf(s string) (time.Time, error) { return moment(s, "") }

// moment is a date and a time of day such as "09:30", "16:00:00" or "02:00 PM".
func moment(date, clock string) (time.Time, error) {
	for _, d := range []string{"Jan 2, 2006", "2 Jan 2006", "January 2, 2006", "2 January 2006"} {
		for _, c := range []string{"", " 15:04", " 15:04:05", " 3:04 PM"} {
			if t, err := time.ParseInLocation(d+c, strings.TrimSpace(date+" "+clock), campus.India); err == nil {
				return t, nil
			}
		}
	}
	return time.Time{}, changed("%q isn't a date", strings.TrimSpace(date+" "+clock))
}

var weekdays = map[string]time.Weekday{
	"Sunday": time.Sunday, "Monday": time.Monday, "Tuesday": time.Tuesday, "Wednesday": time.Wednesday,
	"Thursday": time.Thursday, "Friday": time.Friday, "Saturday": time.Saturday,
}

// --- Tables ---------------------------------------------------------------

// table is a data table: one with its own header row.
type table struct {
	heading string // the heading above it
	cols    []string
	at      *goquery.Selection
}

// row is one row's cells by the start of their column's name.
type row struct {
	cols  []string
	cells []*goquery.Selection
}

// tablesOf is the tables whose header has all these columns. Tables that only lay out others have none.
func tablesOf(doc *goquery.Document, cols ...string) []table {
	var out []table
	heading := ""
	doc.Find("h1,h2,h3,h4,h5,table").Each(func(_ int, s *goquery.Selection) {
		if !s.Is("table") {
			heading = textOf(s)
			return
		}
		t := table{heading: heading, at: s}
		s.ChildrenFiltered("thead").ChildrenFiltered("tr").First().Children().Each(func(_ int, th *goquery.Selection) {
			t.cols = append(t.cols, textOf(th))
		})
		for _, c := range cols {
			if column(t.cols, c) < 0 {
				return
			}
		}
		out = append(out, t)
	})
	return out
}

// column finds a column by its name, or by how it starts: some headers carry a short twin, "Required Req.".
func column(cols []string, name string) int {
	if i := slices.Index(cols, name); i >= 0 {
		return i
	}
	return slices.IndexFunc(cols, func(c string) bool { return strings.HasPrefix(c, name) })
}

// rows is the table's own rows. A row of one cell is a note or an expander, not data.
func (t table) rows() ([]row, error) {
	all := t.loose()
	for _, r := range all {
		if len(r.cells) != len(t.cols) {
			return nil, changed("a row under %q doesn't fit its columns", t.heading)
		}
	}
	return all, nil
}

// loose is rows without the check that they fit.
func (t table) loose() []row {
	var out []row
	t.at.ChildrenFiltered("tbody").ChildrenFiltered("tr").Each(func(_ int, tr *goquery.Selection) {
		r := row{cols: t.cols}
		tr.Children().Each(func(_ int, td *goquery.Selection) { r.cells = append(r.cells, td) })
		if len(r.cells) > 1 {
			out = append(out, r)
		}
	})
	return out
}

// cell is the cell in a column, or an empty one.
func (r row) cell(name string) *goquery.Selection {
	if i := column(r.cols, name); i >= 0 && i < len(r.cells) {
		return r.cells[i]
	}
	return &goquery.Selection{}
}

func (r row) text(name string) string { return textOf(r.cell(name)) }

// course is the code and name in a cell such as "CSE407 - Systems Programming".
func (r row) course(name string) (code, title string, err error) {
	code, title, ok := codeOf(r.text(name))
	if !ok {
		return "", "", changed("%q isn't a course", r.text(name))
	}
	return code, title, nil
}

// known checks that every table about courses is one of these: a column that was renamed must not look like
// having nothing. sections are headings that come with a table.
func known(doc *goquery.Document, sections *regexp.Regexp, tables ...[]table) error {
	all := tablesOf(doc)
	for _, t := range all {
		ours := slices.ContainsFunc(tables, func(ts []table) bool {
			return slices.ContainsFunc(ts, func(o table) bool { return o.at.IsSelection(t.at) })
		})
		if !ours && len(t.cols) > 0 && (column(t.cols, "Course") >= 0 || sections.MatchString(t.heading)) {
			return changed("the table under %q has other columns", t.heading)
		}
	}
	for _, h := range doc.Find("h1,h2,h3,h4,h5").EachIter() {
		s := textOf(h)
		if sections.MatchString(s) && !strings.Contains(s, "(0)") && !slices.ContainsFunc(all, func(t table) bool { return t.heading == s }) && !none.MatchString(textOf(h.Parent())) {
			return changed("nothing under %q", s)
		}
	}
	return nil
}

// empty is a page without a table that says there is nothing: "No records found."
func empty(doc *goquery.Document) bool {
	return doc.Find("table").Length() == 0 && none.MatchString(textOf(doc.Selection))
}

// read turns the rows of these tables into values, stopping at the first that can't be read. No table is
// ErrChanged, unless the page is empty.
func read[T any](doc *goquery.Document, tables []table, what string, one func(table, row) (T, bool, error)) ([]T, error) {
	if len(tables) == 0 && !empty(doc) {
		return nil, changed("no table of %s", what)
	}
	var out []T
	for _, t := range tables {
		rows, err := t.rows()
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			v, ok, err := one(t, r)
			if err != nil {
				return nil, fmt.Errorf("%w, in %s", err, what)
			}
			if ok {
				out = append(out, v)
			}
		}
	}
	return out, nil
}
