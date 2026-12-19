package bank

import (
	"context"
	"examgo/internal/platform/domain"
	fault "examgo/internal/platform/errors"
	"examgo/internal/platform/response"
	"gorm.io/gorm"
	"strings"
	"unicode/utf8"
)

// Backfill existing names without changing answer snapshots or question IDs.
func BackfillSubjects(tx *gorm.DB) error {
	var names []string
	if e := tx.Model(&Question{}).Distinct("subject").Pluck("subject", &names).Error; e != nil {
		return e
	}
	for _, name := range names {
		if name == "" {
			continue
		}
		if e := tx.Where("name=?", name).FirstOrCreate(&Subject{Name: name}).Error; e != nil {
			return e
		}
	}
	return nil
}

func (r *Resource) Subject(ctx context.Context, x *SubjectRequest) (response.Response[BankResponse], error) {
	var out response.Response[BankResponse]
	if !domain.IsAdmin(ctx) {
		return out, fault.Denied
	}
	name := strings.TrimSpace(x.Name)
	if x.ID < 0 || name == "" || utf8.RuneCountInString(name) > 64 {
		return out, fault.Invalid("学科名称应为 1 至 64 个字符")
	}
	return r.repo.Subject(ctx, &SubjectRequest{ID: x.ID, Name: name})
}

func (r *Resource) DeleteSubject(ctx context.Context, x *DeleteRequest) (response.Response[BankResponse], error) {
	if !domain.IsAdmin(ctx) {
		return response.Response[BankResponse]{}, fault.Denied
	}
	return r.repo.DeleteSubject(ctx, x)
}

func (r *Repository) Subject(ctx context.Context, x *SubjectRequest) (response.Response[BankResponse], error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v := Subject{ID: x.ID, Name: x.Name}
	e := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if e := tx.Model(&Subject{}).Where("name=? AND id<>?", v.Name, v.ID).Count(&count).Error; e != nil {
			return e
		}
		if count != 0 {
			return fault.Invalid("该学科已存在")
		}
		if v.ID == 0 {
			return tx.Create(&v).Error
		}
		var old Subject
		if tx.First(&old, v.ID).Error != nil {
			return fault.Invalid("学科不存在，请刷新")
		}
		if e := tx.Model(&Subject{}).Where("id=?", v.ID).Update("name", v.Name).Error; e != nil {
			return e
		}
		return tx.Model(&Question{}).Where("subject=?", old.Name).Update("subject", v.Name).Error
	})
	if e != nil {
		return response.Response[BankResponse]{}, e
	}
	return response.OK(BankResponse{v.ID}), nil
}

func (r *Repository) DeleteSubject(ctx context.Context, x *DeleteRequest) (response.Response[BankResponse], error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var old Subject
		if x.ID <= 0 || tx.First(&old, x.ID).Error != nil {
			return fault.Invalid("学科不存在")
		}
		var n int64
		if e := tx.Model(&Question{}).Where("subject=?", old.Name).Count(&n).Error; e != nil {
			return e
		}
		if n != 0 {
			return fault.Invalid("该学科下仍有题目，请先转移或删除题目")
		}
		return tx.Delete(&old).Error
	})
	if e != nil {
		return response.Response[BankResponse]{}, e
	}
	return response.OK(BankResponse{x.ID}), nil
}
func checkSubject(db *gorm.DB, name string) error {
	var subject Subject
	if db.Where("name=?", name).First(&subject).Error != nil || subject.Name != name {
		return fault.Invalid("请先创建或重新选择学科")
	}
	return nil
}
