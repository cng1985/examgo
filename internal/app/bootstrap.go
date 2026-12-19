package app

import (
	"context"
	"errors"
	"examgo/internal/modules/account"
	"examgo/internal/modules/bank"
	"examgo/internal/modules/exam"
	"examgo/internal/platform/config"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"os"
	"time"
)

func Bootstrap(cfg config.Config, db *gorm.DB) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	db = db.WithContext(ctx)
	models := []any{&account.User{}, &bank.Subject{}, &bank.Question{}, &bank.Paper{}, &exam.Attempt{}, &exam.Practice{}, &exam.Config{}}
	if cfg.Migration.Auto {
		if e := db.AutoMigrate(models...); e != nil {
			return e
		}
	} else {
		for _, m := range models {
			if !db.Migrator().HasTable(m) {
				return errors.New("missing schema: run controlled migration first")
			}
		}
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var n int64
		if e := tx.Model(&account.User{}).Count(&n).Error; e != nil {
			return e
		}
		if n != 0 {
			return bank.BackfillSubjects(tx)
		}
		p := os.Getenv("ADMIN_PASSWORD")
		if cfg.Demo {
			p = "admin123"
		} else if len(p) < 8 || len(p) > 72 {
			return errors.New("set ADMIN_PASSWORD (8-72 bytes)")
		}
		h, e := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
		if e != nil {
			return e
		}
		if e = tx.Create(&account.User{Login: "admin", Name: "管理员", Admin: true, Hash: string(h)}).Error; e != nil {
			return e
		}
		if e = tx.Create(&exam.Config{URL: "https://api.openai.com/v1", Model: "gpt-4o-mini"}).Error; e != nil {
			return e
		}
		if cfg.Demo {
			if e = seed(tx); e != nil {
				return e
			}
			return bank.BackfillSubjects(tx)
		}
		return nil
	})
}
