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
