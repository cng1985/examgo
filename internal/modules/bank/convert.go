package bank

func Summary(q Question, answers bool) QuestionSimple {
	if !answers {
		q.Answer = ""
		q.Explain = ""
	}
	return QuestionSimple(q)
}
func paperInput(x *PaperRequest) Paper {
	p := Paper(x.Paper)
	p.IDs = append([]int(nil), p.IDs...)
	return p
}
