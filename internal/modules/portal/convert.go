package portal

import (
	"examgo/internal/modules/account"
	"examgo/internal/modules/bank"
	"examgo/internal/modules/exam"
	"time"
)

func convert(v snapshot) PortalResponse {
	o := PortalResponse{Now: time.Now().Unix(), Me: account.Student(v.me), Questions: []bank.QuestionSimple{}, Papers: []bank.PaperSimple{}, Practice: []exam.PracticeSimple{}, Records: []exam.AttemptSimple{}}
	if v.me.Admin {
		o.Subjects = append([]bank.SubjectSimple{}, v.subjects...)
		cfg := exam.Settings(v.config)
		o.Config = &cfg
		o.HasKey = v.config.Secret != ""
	}
	for _, q := range v.questions {
		o.Questions = append(o.Questions, bank.Summary(q, v.me.Admin))
	}
	for _, p := range v.papers {
		o.Papers = append(o.Papers, bank.PaperSimple(p))
	}
	for _, p := range v.practice {
		o.Practice = append(o.Practice, exam.PracticeSimple(p))
	}
	for _, a := range v.records {
		o.Records = append(o.Records, exam.Summary(a))
	}
	return o
}
