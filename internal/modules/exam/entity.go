package exam

import "examgo/internal/modules/bank"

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
type Config struct {
	ID         int
	URL, Model string
	Enabled    bool
	Secret     string `json:"-"`
}
