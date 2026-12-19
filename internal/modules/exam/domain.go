package exam

import "examgo/internal/modules/bank"

type StartRequest struct {
	ID int `binding:"gt=0"`
}
type AnswerRequest struct {
	ID      int `binding:"gt=0"`
	Answers []string
}
type MarkRequest struct {
	ID    int `binding:"gt=0"`
	Marks []int
}
type PracticeRequest struct {
	ID     int `binding:"gt=0"`
	Answer string
}
type PracticeResponse struct {
	Correct bool   `json:"correct"`
	Answer  string `json:"answer"`
	Explain string `json:"explain"`
}
type ExamResponse struct{ ID int }
type AttemptSimple struct {
	ID, UID, PaperID        int
	Title                   string
	Start, Deadline, Finish int64
	Questions               []bank.QuestionSimple
	Answers                 []string
	Marks                   []int
	Feedback                []string
	Score                   int
	Pending                 bool
}
type PracticeSimple Practice
type ConfigSimple struct {
	URL, Model     string
	Enabled, NoKey bool
}
type ConfigRequest struct {
	Config ConfigSimple
	Key    string
}
