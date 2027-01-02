package auris

import (
	"io"

	"github.com/Varun5711/auris-go"
)

// ReadOutline reads a course outline. A page with neither table is ErrChanged, unless it says there is none.
func ReadOutline(r io.Reader) (campus.Outline, error) {
	doc, err := parse(r)
	if err != nil {
		return campus.Outline{}, err
	}
	parts, topics := tablesOf(doc, "Component", "Assessment", "Weight"), tablesOf(doc, "Session", "Topic Title")
	var out campus.Outline
	// Its layout is tables too, so what the page says is enough here.
	if len(parts)+len(topics) == 0 && none.MatchString(textOf(doc.Selection)) {
		return out, nil
	}
	if len(parts) > 0 || len(topics) == 0 {
		out.Parts, err = read(doc, parts, "assessments", func(_ table, r row) (campus.Part, bool, error) {
			p := campus.Part{Component: r.text("Component"), Name: r.text("Assessment")}
			if p.Component == "Total" || p.Name == "Total" {
				return p, false, nil
			}
			w, err := amount(r.text("Weight"))
			p.Weight = w
			return p, true, err
		})
		if err != nil {
			return campus.Outline{}, err
		}
	}
	if len(topics) == 0 {
		return out, nil
	}
	out.Topics, err = read(doc, topics, "topics", func(_ table, r row) (campus.Topic, bool, error) {
		t := campus.Topic{Session: r.text("Session"), Title: r.text("Topic Title"), Detail: r.text("Topic & Subtopic"), Reading: r.text("Readings"), Dates: r.text("Important Dates")}
		return t, t.Title != "" || t.Detail != "", nil
	})
	return out, err
}
