// Command study spreads the study for two exams over three free evenings.
package main

import (
	"fmt"
	"time"

	"github.com/Varun5711/auris-go"
	"github.com/Varun5711/auris-go/study"
)

func main() {
	at := func(day, hour int) time.Time { return time.Date(2026, time.November, day, hour, 0, 0, 0, campus.India) }
	exams := []study.Exam{
		{Code: "CSE332", Name: "End semester", At: at(26, 9), Weight: 50, Topics: []string{"Routing", "Congestion control"}},
		{Code: "MAT277", Name: "End semester", At: at(28, 14), Weight: 40, Topics: []string{"Markov chains"}},
	}
	var free []study.Window
	for day := 23; day <= 25; day++ {
		free = append(free, study.Window{Start: at(day, 18), End: at(day, 20)})
	}
	for _, b := range study.Plan(at(23, 8), exams, free) {
		fmt.Printf("%s  %s: %s\n", campus.SpokenDate(b.Start), b.Code, b.What)
	}
}
