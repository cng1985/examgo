package portal

import (
	"examgo/internal/modules/account"
	"examgo/internal/modules/bank"
	"examgo/internal/modules/exam"
)

type PortalSearch struct{}
type PortalResponse struct {
	Subjects  []bank.SubjectSimple  `json:"subjects"`
	Me        account.StudentSimple `json:"me"`
	Papers    []bank.PaperSimple    `json:"papers"`
	Questions []bank.QuestionSimple `json:"questions"`
	Records   []exam.AttemptSimple  `json:"records"`
	Practice  []exam.PracticeSimple `json:"practice"`
	Config    *exam.ConfigSimple    `json:"config,omitempty"`
	HasKey    bool                  `json:"hasKey,omitempty"`
	Now       int64                 `json:"now"`
}

type AdminSearch struct {
	Page    int    `json:"page" binding:"min=1,max=1000000"`
	Size    int    `json:"page_size" binding:"min=1,max=100"`
	Subject string `json:"subject"`
	Kind    string `json:"kind"`
	Keyword string `json:"keyword" binding:"max=120"`
}
type GradingSimple struct {
	exam.AttemptSimple
	Student string
}
