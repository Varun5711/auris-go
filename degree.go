package campus

import "math"

// Requirement is one part of the degree, in credits.
type Requirement struct {
	Name      string
	Required  float64
	Completed float64
	Enrolled  float64
	Remaining float64
}

// Listing is one course in the course directory.
type Listing struct {
	Code    string
	Name    string
	School  string
	Credits float64
}

// CountedRequirements is the requirements that count: AURIS lists General Education and then what it's made of, one under the other
// with nothing to tell them apart, so a row that's exactly the sum of three or more right after it is left out.
func CountedRequirements(all []Requirement) []Requirement {
	var out []Requirement
	for i, r := range all {
		var sum Requirement
		whole := false
		for k, p := range all[i+1:] {
			sum.Required += p.Required
			sum.Completed += p.Completed
			sum.Enrolled += p.Enrolled
			if k >= 2 && r.Required > 0 && near(sum.Required, r.Required) && near(sum.Completed, r.Completed) && near(sum.Enrolled, r.Enrolled) {
				whole = true
				break
			}
		}
		if !whole {
			out = append(out, r)
		}
	}
	return out
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.01 }
