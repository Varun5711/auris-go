package auris

import (
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/Varun5711/auris-go"
)

var counts = regexp.MustCompile(`([\d.]+)%.*?Present: (\d+).*?Absent: (\d+).*?Total: (\d+)`)

// ReadAttendance reads attendance/semester. Numbers that don't add up are ErrChanged, never a guess.
func ReadAttendance(r io.Reader) ([]campus.Attendance, error) {
	doc, err := parse(r)
	if err != nil {
		return nil, err
	}
	var out []campus.Attendance
	var bad error
	doc.Find("h4").Each(func(_ int, h *goquery.Selection) {
		code, rest, ok := codeOf(textOf(h))
		if bad != nil {
			return
		}
		if !ok || rest != "" {
			if card := h.Parent(); card.Find("h4").Length() == 1 && card.Find("table").Length() == 0 && strings.Contains(textOf(card), "Present:") {
				bad = changed("%q has attendance and isn't a course", textOf(h))
			}
			return
		}
		m := counts.FindStringSubmatch(textOf(h.Parent()))
		if m == nil {
			bad = changed("no attendance for %s", code)
			return
		}
		a := campus.Attendance{Code: code, Present: atoi(m[2]), Absent: atoi(m[3]), Total: atoi(m[4])}
		if a.Authorised = a.Total - a.Present - a.Absent; a.Authorised < 0 {
			bad = changed("attendance for %s doesn't add up", code)
			return
		}
		if p, err := strconv.ParseFloat(m[1], 64); err == nil && a.Total > 0 {
			a.Percent = &p
		}
		out = append(out, a)
	})
	if bad != nil {
		return nil, bad
	}
	if len(out) == 0 {
		return nil, changed("no courses on the attendance page")
	}
	return out, nil
}
