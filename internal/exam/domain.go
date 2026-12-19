package exam

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"os"
	"sync"
	"time"
)

type App struct {
	db       *gorm.DB
	mu       sync.Mutex
	sessions map[string]session
	demo     bool
}
type session struct {
	uid     int
	expires time.Time
}
type User struct {
	ID              int
	Name            string
	Login           string `gorm:"uniqueIndex"`
	Class           string
	Hash            string `json:"-"`
	Admin, Disabled bool
}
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
type Attempt struct {
	ID                      int
	UID, PaperID            int
	Title                   string
	Start, Deadline, Finish int64
	Questions               []Question `gorm:"serializer:json"`
	Answers                 []string   `gorm:"serializer:json"`
	Marks                   []int      `gorm:"serializer:json"`
	Feedback                []string   `gorm:"serializer:json"`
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

func hash(p string) string {
	b, e := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	check(e)
	return string(b)
}
func check(e error) {
	if e != nil {
		panic(e)
	}
}
func Open() (*App, error) {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "examgo.db"
		if os.Getenv("EXAM_DEMO") == "1" {
			path = "demo.db"
		}
	}
	db, e := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if e != nil {
		return nil, e
	}
	if e = db.AutoMigrate(&User{}, &Question{}, &Paper{}, &Attempt{}, &Practice{}, &Config{}); e != nil {
		return nil, e
	}
	a := &App{db: db, demo: os.Getenv("EXAM_DEMO") == "1", sessions: map[string]session{}}
	var n int64
	if e = db.Model(&User{}).Count(&n).Error; e != nil {
		return nil, e
	}
	if n == 0 {
		p := os.Getenv("ADMIN_PASSWORD")
		if a.demo {
			p = "admin123"
		} else if len(p) < 8 || len(p) > 72 {
			return nil, errors.New("set ADMIN_PASSWORD (8-72 bytes) or EXAM_DEMO=1 for local demo")
		}
		e = db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(&User{Login: "admin", Name: "管理员", Admin: true, Hash: hash(p)}).Error; err != nil {
				return err
			}
			if err := tx.Create(&Config{URL: "https://api.openai.com/v1", Model: "gpt-4o-mini"}).Error; err != nil {
				return err
			}
			if a.demo {
				seed(tx)
			}
			return nil
		})
	}
	return a, e
}
func now() int64                 { return time.Now().Unix() }
func all[T any](db *gorm.DB) []T { var v []T; check(db.Find(&v).Error); return v }
