package exam

import "examgo/internal/modules/bank"

func Summary(r Attempt) AttemptSimple {
	questions := make([]bank.QuestionSimple, len(r.Questions))
	for i, q := range r.Questions {
		questions[i] = bank.Summary(q, r.Finish != 0)
	}
	return AttemptSimple{ID: r.ID, UID: r.UID, PaperID: r.PaperID, Title: r.Title, Start: r.Start, Deadline: r.Deadline, Finish: r.Finish, Questions: questions, Answers: r.Answers, Marks: r.Marks, Feedback: r.Feedback, Score: r.Score, Pending: r.Pending}
}
func Settings(c Config) ConfigSimple { return ConfigSimple{c.URL, c.Model, c.Enabled, c.NoKey} }
