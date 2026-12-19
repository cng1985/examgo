package exam

import (
	"math"
	"strings"
)

func same(x, y string) bool { return strings.EqualFold(strings.TrimSpace(x), strings.TrimSpace(y)) }
func Grade(r *Attempt, t int64) {
	r.Finish = t
	r.Marks = make([]int, len(r.Questions))
	r.Feedback = make([]string, len(r.Questions))
	for i, q := range r.Questions {
		if strings.TrimSpace(r.Answers[i]) == "" {
			continue
		}
		if q.Kind == "问答题" {
			r.Marks[i] = -1
		} else if same(q.Answer, r.Answers[i]) {
			r.Marks[i] = 100
		}
	}
	Sum(r)
}
func Sum(r *Attempt) {
	s := 0
	r.Pending = false
	for _, m := range r.Marks {
		if m < 0 {
			r.Pending = true
		} else {
			s += m
		}
	}
	r.Score = int(math.Round(float64(s) / float64(len(r.Marks))))
}
