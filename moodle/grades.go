package moodle

import (
	"fmt"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/internal/page"
)

// Course is one course on the grade overview. Past semesters' are there too.
type Course struct {
	ID   string // Moodle's own, what its grade page is asked by
	Name string
	Code string // the course code, or empty when the name has none
}

// said is the most of a feedback that's kept, in characters.
const said = 500

// ReadReports reads the grade overview: the student's courses and their ids. No course at all is ErrChanged.
func ReadReports(r io.Reader) ([]Course, error) {
	t, cols, err := tableWith(r, "Course name", "Grade")
	if err != nil {
		return nil, err
	}
	var out []Course
	for _, cells := range rowsOf(t) {
		if len(cells) != len(cols) {
			return nil, changed("a course doesn't fit its columns")
		}
		link := cells[cols["Course name"]].Find("a[href]").First()
		c := Course{ID: idOf(link.AttrOr("href", "")), Name: text(link)}
		if c.ID == "" || c.Name == "" {
			return nil, changed("a course has no name or id")
		}
		c.Code = CodeOf(c.Name)
		out = append(out, c)
	}
	if len(out) == 0 {
		return nil, changed("no courses on the grade overview")
	}
	return out, nil
}

// idOf is the course's id in a link, and nothing else in it: Moodle puts the student's own there too.
func idOf(href string) string {
	u, err := url.Parse(href)
	if err != nil {
		return ""
	}
	id := u.Query().Get("id")
	if _, err := strconv.ParseUint(id, 10, 63); err != nil {
		return ""
	}
	return id
}

// ReadReport reads one course's grades with their feedback, in Moodle's order. A course with no items is empty.
// The professor can hide any column but the first two.
func ReadReport(r io.Reader) ([]campus.GradeItem, error) {
	t, cols, err := tableWith(r, "Grade item", "Grade")
	if err != nil {
		return nil, err
	}
	var out []campus.GradeItem
	for _, cells := range rowsOf(t) {
		// A category is a row with its name alone, after a cell that indents what's under it.
		filled := 0
		for _, c := range cells {
			if text(c) != "" {
				filled++
			}
		}
		if filled == 1 && (len(cells) != len(cols) || text(cells[0]) == "") {
			continue
		}
		if len(cells) < len(cols) {
			return nil, changed("a grade doesn't fit its columns")
		}
		cells = cells[len(cells)-len(cols):]
		i := itemOf(cells, cols)
		if i.Name == "" {
			return nil, changed("a grade has no name")
		}
		out = append(out, i)
	}
	return out, nil
}

func itemOf(cells []*goquery.Selection, cols map[string]int) campus.GradeItem {
	at := func(name string) *goquery.Selection {
		if i, ok := cols[name]; ok {
			return cells[i]
		}
		return &goquery.Selection{}
	}
	i := campus.GradeItem{Weight: percent(text(at("Calculated weight"))), Percent: percent(text(at("Percentage"))), Share: percent(text(at("Contribution to course total"))), Feedback: feedback(at("Feedback"))}
	// "Quiz" is written above "Quiz 1", and how a total is worked out below it.
	switch lines := linesOf(at("Grade item")); len(lines) {
	case 0:
	case 1:
		i.Name = lines[0]
	default:
		i.Kind, i.Name = lines[0], lines[1]
		if total.MatchString(lines[0]) {
			i.Kind, i.Name = "", lines[0]
		}
	}
	i.Total = total.MatchString(i.Name)
	if m := span.FindStringSubmatch(text(at("Range"))); m != nil {
		i.Max = decimal(m[1])
	}
	grade := ""
	if lines := linesOf(at("Grade")); len(lines) > 0 {
		grade = lines[0] // below it can be a menu
	}
	if m := points.FindStringSubmatch(grade); m != nil {
		i.Scored = decimal(m[1])
	} else if !blank(grade) {
		i.Word = grade
	}
	return i
}

var (
	total  = regexp.MustCompile(`(?i)^(course|category) total$|\S total$`)
	span   = regexp.MustCompile(`^-?\d+(?:\.\d+)? ?[–-] ?(\d+(?:\.\d+)?)$`)       // "0–20"
	points = regexp.MustCompile(`^(-?\d+(?:\.\d+)?)(?: ?\([^)]*\))?$`)            // "17.50", or "17.50 (A-)"
	share  = regexp.MustCompile(`^(-?\d+(?:\.\d+)?) ?%$`)                         // "85.00 %"
	apart  = regexp.MustCompile(`^(p|div|br|li|ul|ol|h[1-6]|tr|td|th|table|hr)$`) // elements that start a new piece of text
)

func blank(s string) bool { return s == "" || s == "-" || s == "–" || s == "—" }

func decimal(s string) *float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &f
}

func percent(s string) *float64 {
	if m := share.FindStringSubmatch(s); m != nil {
		return decimal(m[1])
	}
	return nil
}

// linesOf is a cell's lines: each text in Moodle's own page, and each "\n" in a copy that has cells
// as plain text.
func linesOf(s *goquery.Selection) []string {
	var out []string
	for _, t := range page.Texts(s) {
		for l := range strings.SplitSeq(t, "\n") {
			if l = strings.Join(strings.Fields(l), " "); l != "" {
				out = append(out, l)
			}
		}
	}
	return out
}

func text(s *goquery.Selection) string { return strings.Join(linesOf(s), " ") }

// feedback is a cell's words as plain text, cut at a word when there are too many. A link is only its words.
func feedback(s *goquery.Selection) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			return
		}
		if page.Hidden(n) {
			return
		}
		block := n.Type == html.ElementNode && apart.MatchString(n.Data)
		if block {
			b.WriteByte(' ')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
		if block {
			b.WriteByte(' ')
		}
	}
	for _, n := range s.Nodes {
		walk(n)
	}
	words := strings.Join(strings.Fields(strings.Map(visible, b.String())), " ")
	if blank(words) {
		return ""
	}
	all := []rune(words)
	if len(all) <= said {
		return words
	}
	cut := string(all[:said-1])
	if i := strings.LastIndexByte(cut, ' '); i > len(cut)/2 {
		cut = cut[:i]
	}
	return cut + "…"
}

// visible drops control characters and the marks that turn text around. The joiners Indian scripts need stay.
func visible(r rune) rune {
	switch {
	case unicode.IsSpace(r):
		return ' '
	case unicode.IsControl(r), r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069:
		return -1
	}
	return r
}

// tableWith is the page's first table with these columns in its own header, and where each column is.
func tableWith(r io.Reader, names ...string) (*goquery.Selection, map[string]int, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, nil, fmt.Errorf("moodle: parse: %w", err)
	}
	for _, t := range doc.Find("table").EachIter() {
		cols := map[string]int{}
		for i, th := range t.ChildrenFiltered("thead").ChildrenFiltered("tr").First().Children().EachIter() {
			name := strconv.Itoa(i) // one without a name still takes a place
			if lines := linesOf(th); len(lines) > 0 {
				name = lines[0] // below it can be a control to hide the column
			}
			cols[name] = i
		}
		if !slices.ContainsFunc(names, func(n string) bool { _, ok := cols[n]; return !ok }) {
			return t, cols, nil
		}
	}
	return nil, nil, changed("no table with %s", strings.Join(names, " and "))
}

// rowsOf is the table's own rows as cells. Moodle fills short tables up with empty rows: those are left out.
func rowsOf(t *goquery.Selection) [][]*goquery.Selection {
	var out [][]*goquery.Selection
	for _, tr := range t.ChildrenFiltered("tbody").ChildrenFiltered("tr").EachIter() {
		if text(tr) == "" {
			continue
		}
		var cells []*goquery.Selection
		for _, c := range tr.Children().EachIter() {
			cells = append(cells, c)
		}
		out = append(out, cells)
	}
	return out
}
