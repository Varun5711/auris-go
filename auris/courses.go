package auris

import (
	"io"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/Varun5711/auris-go"
)

var (
	cardSection = regexp.MustCompile(`Section: ((?:Section )?\w+)`)
	cardCredits = regexp.MustCompile(`([\d.]+) Credits?\b`)
)

// ReadCourses reads the courses page. Its table has placeholder names, so only the cards are read. No course
// at all is ErrChanged.
func ReadCourses(r io.Reader) ([]campus.Course, error) {
	doc, err := parse(r)
	if err != nil {
		return nil, err
	}
	var out []campus.Course
	for _, a := range doc.Find(`a[href*="course/attendance?"]`).EachIter() {
		if a.Closest("table").Length() > 0 {
			continue
		}
		c, err := cardOf(a)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		return nil, changed("no courses on the courses page")
	}
	return out, nil
}

// cardOf is the course whose card has this link.
func cardOf(a *goquery.Selection) (campus.Course, error) {
	card := climb(a, func(s *goquery.Selection) bool { return s.Find("h1,h2,h3,h4").Length() > 0 })
	if card == nil {
		return campus.Course{}, changed("a course has no name")
	}
	code, name, ok := codeOf(textOf(card.Find("h1,h2,h3,h4").First()))
	if !ok || name == "" {
		return campus.Course{}, changed("a course has no name")
	}
	c := campus.Course{Code: code, Name: name, Professor: strings.TrimPrefix(textOf(card.Find("p span").First()), "Professor ")}
	href, _ := a.Attr("href")
	u, err := url.Parse(href)
	if err != nil {
		return campus.Course{}, changed("the link for %s can't be read", c.Code)
	}
	c.CourseID, c.SessionID = u.Query().Get("courseId"), u.Query().Get("sessionId")
	if c.CourseID == "" || c.SessionID == "" {
		return campus.Course{}, changed("the link for %s has no ids", c.Code)
	}
	text := textOf(card)
	if m := cardSection.FindStringSubmatch(text); m != nil {
		c.Section = m[1]
	}
	m := cardCredits.FindStringSubmatch(text)
	if m == nil {
		return campus.Course{}, changed("%s has no credits", c.Code)
	}
	c.Credits, err = amount(m[1])
	return c, err
}
