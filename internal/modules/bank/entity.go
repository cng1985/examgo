package bank

type Question struct {
	Study                                 bool
	ID                                    int
	Kind, Subject, Title, Answer, Explain string
	Options                               []string `gorm:"serializer:json"`
}
type Paper struct {
	ID         int
	Title      string
	Minutes    int
	Begin, End int64
	Published  bool
	IDs        []int `gorm:"serializer:json"`
}
