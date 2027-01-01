package auris

import (
	"io"
	"strings"

	"github.com/Varun5711/auris-go"
)

// ReadProgramme reads the degree's requirements: the outer table's own rows. The courses under each are in
// tables inside it, and a total row is left out.
func ReadProgramme(r io.Reader) ([]campus.Requirement, error) {
	doc, err := parse(r)
	if err != nil {
		return nil, err
	}
	tables := tablesOf(doc, "Structure", "Required", "Completed", "Enrolled", "Remaining")
	if len(tables) == 0 {
		return nil, changed("no requirements on the programme page")
	}
	var out []campus.Requirement
	for _, r := range tables[0].loose() {
		if len(r.cells) != len(r.cols) {
			continue
		}
		q := campus.Requirement{Name: r.text("Structure")}
		if q.Name == "" {
			return nil, changed("a requirement has no name")
		}
		if strings.HasPrefix(q.Name, "Total") {
			continue
		}
		for name, to := range map[string]*float64{"Required": &q.Required, "Completed": &q.Completed, "Enrolled": &q.Enrolled, "Remaining": &q.Remaining} {
			f, err := number(r.text(name))
			if err != nil {
				return nil, err
			}
			if f != nil {
				*to = *f
			}
		}
		out = append(out, q)
	}
	if len(out) == 0 {
		return nil, changed("no requirements on the programme page")
	}
	return out, nil
}

// ReadDirectory reads the course directory. No course at all is ErrChanged.
func ReadDirectory(r io.Reader) ([]campus.Listing, error) {
	doc, err := parse(r)
	if err != nil {
		return nil, err
	}
	out, err := read(doc, tablesOf(doc, "Course Code", "Course Name", "School", "Credits"), "the course directory", func(_ table, r row) (campus.Listing, bool, error) {
		l := campus.Listing{Name: r.text("Course Name"), School: r.text("School")}
		var err error
		if l.Code, _, err = r.course("Course Code"); err != nil {
			return l, false, err
		}
		l.Credits, err = amount(r.text("Credits"))
		return l, true, err
	})
	if err == nil && len(out) == 0 {
		return nil, changed("no courses in the directory")
	}
	return out, err
}
