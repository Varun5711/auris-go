// Command gpa works out what one course needs in the finals. Nothing here comes from a page: the maths takes values from
// anywhere.
package main

import (
	"fmt"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/gpa"
)

func main() {
	outline := campus.Outline{Parts: []campus.Part{
		{Component: "Other Components", Name: "Quizzes", Weight: 20},
		{Component: "Mid Semester Examination", Name: "Mid Semester", Weight: 30},
		{Component: "End Semester Examination", Name: "End Semester", Weight: 50},
	}}
	marks := []campus.Mark{
		{Type: "Other Components", Component: "Quizzes", Scored: new(15.0), Max: 20},
		{Type: "Mid Semester Examination", Component: "Mid Semester", Scored: new(21.0), Max: 30},
	}
	parts, sure := gpa.Parts(outline, marks)
	finals := gpa.Need(gpa.Course{Code: "CSE332", Credits: 4, Parts: parts, Cutoffs: gpa.Cutoffs(campus.Transcript{})})

	fmt.Printf("%g of %g so far, every mark has its part: %v\n", finals.Earned, finals.Counted, sure)
	for _, r := range finals.Rows {
		fmt.Printf("%-2s needs %.0f%%: %s\n", r.Grade, r.Needed, r.Odds)
	}
}
