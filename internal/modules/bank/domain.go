package bank

type QuestionSimple Question
type PaperSimple Paper
type QuestionRequest struct{ Question QuestionSimple }
type PaperRequest struct {
	Paper   PaperSimple
	Counts  map[string]int
	Subject string
}
type DeleteRequest struct {
	ID int `binding:"gt=0"`
}
type BankResponse struct{ ID int }

type SubjectSimple struct {
	ID    int
	Name  string
	Count int64
}
type SubjectRequest struct {
	ID   int
	Name string
}
type GenerateRequest struct {
	Subject    string
	Topic      string
	Difficulty string
	Counts     map[string]int
	Study      bool
}
type GenerateResponse struct{ Questions []QuestionSimple }
type ImportRequest struct{ Questions []QuestionSimple }
type ImportResponse struct{ Count int }
