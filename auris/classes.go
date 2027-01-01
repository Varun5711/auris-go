package auris

import (
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/Varun5711/auris-go"
)

var (
	recordDate = regexp.MustCompile(`^[A-Z][a-z]{2,8} \d{1,2}, \d{4}$`)
	recordTime = regexp.MustCompile(`\d{2}:\d{2}:\d{2}`)
	record     = regexp.MustCompile(`(\w{3,9} \d{1,2}, \d{4}) \w+day (\d{2}:\d{2}:\d{2}) (.+)$`)
)

// ReadClasses reads one course's class-by-class attendance, oldest first. It's empty only when the page says
// there are no records.
func ReadClasses(r io.Reader) ([]campus.Record, error) {
	doc, err := parse(r)
	if err != nil {
		return nil, err
	}
	var out []campus.Record
	for _, d := range doc.Find("div").EachIter() {
		if d.Children().Length() > 0 || !recordDate.MatchString(textOf(d)) {
			continue
		}
		box := climb(d, func(s *goquery.Selection) bool { return recordTime.MatchString(textOf(s)) })
		if box == nil {
			return nil, changed("a class has no time")
		}
		m := record.FindStringSubmatch(textOf(box))
		if m == nil || len(recordTime.FindAllString(m[0], 2)) > 1 {
			return nil, changed("a class record can't be read")
		}
		at, err := moment(m[1], m[2])
		if err != nil {
			return nil, err
		}
		s, ok := statusOf(m[3])
		if !ok {
			return nil, changed("a class is marked %q", m[3])
		}
		out = append(out, campus.Record{At: at, Status: s})
	}
	if len(out) == 0 && !none.MatchString(textOf(doc.Selection)) {
		return nil, changed("no class records")
	}
	slices.SortStableFunc(out, func(a, b campus.Record) int { return a.At.Compare(b.At) })
	return out, nil
}

func statusOf(s string) (campus.Status, bool) {
	s = strings.ToLower(s)
	switch {
	case strings.HasPrefix(s, "authori"):
		return campus.Authorised, true
	case strings.HasPrefix(s, "present"):
		return campus.Present, true
	case strings.HasPrefix(s, "absent"):
		return campus.Absent, true
	}
	return "", false
}
