package exam

import (
	"examgo/internal/modules/bank"
	"examgo/internal/platform/ai"
)

type Attempt struct {
	ID                      int
	UID, PaperID            int
	Title                   string
	Start, Deadline, Finish int64
	Questions               []bank.Question `gorm:"serializer:json"`
	Answers                 []string        `gorm:"serializer:json"`
	Marks                   []int           `gorm:"serializer:json"`
	Feedback                []string        `gorm:"serializer:json"`
	Score                   int
	Pending                 bool
}
type Practice struct {
	ID       int
	UID, QID int
	At       int64
	Correct  bool
}
type Config = ai.Config
