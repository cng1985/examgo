package account

import (
	"context"
	fault "examgo/internal/platform/errors"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db} }
func (r *Repository) find(ctx context.Context, login string) (User, error) {
	var u User
	e := r.db.WithContext(ctx).Where("login=?", login).First(&u).Error
	return u, e
}
func (r *Repository) save(ctx context.Context, u *User) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if u.ID != 0 {
			var old User
			if tx.Where("admin=false").First(&old, u.ID).Error != nil {
				return fault.Invalid("学生不存在")
			}
			if u.Hash == "" {
				u.Hash = old.Hash
			}
		}
		var count int64
		if e := tx.Model(&User{}).Where("login=? and id<>?", u.Login, u.ID).Count(&count).Error; e != nil {
			return e
		}
		if count > 0 {
			return fault.Invalid("账号已存在")
		}
		return tx.Save(u).Error
	})
}
