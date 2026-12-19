package account

type User struct {
	ID              int
	Name            string
	Login           string `gorm:"size:191;uniqueIndex"`
	Class           string
	Hash            string `json:"-"`
	Admin, Disabled bool
}
