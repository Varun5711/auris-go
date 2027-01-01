package gpa

import (
	"regexp"
	"slices"
	"strings"

	"github.com/Varun5711/auris-go"
)

var (
	midExam  = regexp.MustCompile(`^ mid (sem|semester|term)( exam| examination)? $`)
	endExam  = regexp.MustCompile(`^ end (sem|semester|term)( exam| examination)? $`)
	numbered = regexp.MustCompile(`^(.*\d)\s*(?::|\s[–-]\s)\s*[^\s\d]`) // "Assignment 1: Sockets"
	joined   = regexp.MustCompile(`([a-z])0*(\d)`)                      // "quiz1"
	padded   = regexp.MustCompile(`\b0+(\d)`)                           // "quiz 01"
	oneWord  = regexp.MustCompile(`(?i)\b(mid|end)(sem|term)`)          // "Midsem"
)

// WithMoodle puts Moodle's items on the parts they clearly are, and gives back the rest, totals included. Clearly
// is the same name, "Mid Sem" for "Mid Semester Examination", or the same number before a title, "Assignment 1"
// for "Assignment 1: Sockets"; and only when no other part or item could be it. No mark changes: AURIS's are the
// ones that count, and a part without one stays without.
func WithMoodle(parts []Part, items []campus.GradeItem) (with []Part, rest []campus.GradeItem) {
	with = slices.Clone(parts)
	parted, listed := map[string]int{}, map[string]int{}
	for _, p := range parts {
		parted[same(p.Name)]++
	}
	for _, i := range items {
		if !i.Total {
			listed[same(i.Name)]++
		}
	}
	for _, i := range items {
		name := same(i.Name)
		if i.Total || strings.TrimSpace(name) == "" || parted[name] != 1 || listed[name] != 1 {
			rest = append(rest, i)
			continue
		}
		at := slices.IndexFunc(with, func(p Part) bool { return same(p.Name) == name })
		with[at].Moodle = &i
	}
	return with, rest
}

// same is a name in the form two sites' names for one thing share.
func same(name string) string {
	if m := numbered.FindStringSubmatch(name); m != nil {
		name = m[1]
	}
	w := words(oneWord.ReplaceAllString(name, "$1 $2"))
	switch {
	case midExam.MatchString(w):
		return "mid"
	case endExam.MatchString(w):
		return "end"
	}
	return padded.ReplaceAllString(joined.ReplaceAllString(w, "$1 $2"), "$1")
}
