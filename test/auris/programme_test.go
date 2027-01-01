package auris_test

import (
	"slices"
	"testing"

	"github.com/Varun5711/auris-go"
)

// The way AURIS lists an honours degree of 167 credits: General Education, and then its seven parts, as if they came
// on top.
func TestParts(t *testing.T) {
	all := []campus.Requirement{
		{Name: "Foundation Programme", Required: 12, Completed: 12}, {Name: "First Year Seminar", Required: 3, Completed: 3},
		{Name: "General Education", Required: 27, Completed: 15, Enrolled: 3, Remaining: 9},
		{Name: "Humanities", Required: 3, Completed: 3}, {Name: "Social Sciences", Required: 3, Completed: 3}, {Name: "Life Science", Required: 3, Enrolled: 3},
		{Name: "Physical Sciences", Required: 3, Completed: 3}, {Name: "Arts", Required: 3, Completed: 3}, {Name: "Sports", Required: 3, Completed: 3},
		{Name: "Uncategorized", Required: 9, Remaining: 9},
		{Name: "Major", Required: 92, Completed: 60, Remaining: 32}, {Name: "Free Electives", Required: 18, Remaining: 18},
		{Name: "Skill Based Courses", Required: 9, Completed: 3, Remaining: 6}, {Name: "Internship", Required: 3, Remaining: 3}, {Name: "Volunteerism", Required: 3, Remaining: 3},
	}
	got := campus.CountedRequirements(all)
	total := 0.0
	for _, r := range got {
		total += r.Required
	}
	if len(got) != len(all)-1 || total != 167 || slices.ContainsFunc(got, func(r campus.Requirement) bool { return r.Name == "General Education" }) {
		t.Errorf("%d parts of %v credits: %+v", len(got), total, got)
	}
	// One that only asks for as much as those after it, and has other credits, is its own.
	if own := []campus.Requirement{{Required: 9, Completed: 9}, {Required: 3}, {Required: 3}, {Required: 3}}; len(campus.CountedRequirements(own)) != 4 {
		t.Errorf("left out one of %+v", own)
	}
}
