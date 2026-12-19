package bank

import (
	"context"
	fault "examgo/internal/platform/errors"
	"gorm.io/gorm"
	"math/rand/v2"
	"slices"
	"sync"
)

type Repository struct {
	db *gorm.DB
	mu sync.Mutex
}

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }
func unused(tx *gorm.DB, id int) error {
	var papers []Paper
	if e := tx.Select("title", "ids").Find(&papers).Error; e != nil {
		return e
	}
	for _, p := range papers {
		if slices.Contains(p.IDs, id) {
			return fault.Invalid("请先从试卷「" + p.Title + "」中移除此题")
		}
	}
	return nil
}
func (r *Repository) remove(ctx context.Context, id int, question bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if !question {
			return tx.Delete(&Paper{}, id).Error
		}
		if e := unused(tx, id); e != nil {
			return e
		}
		return tx.Delete(&Question{}, id).Error
	})
}
func (r *Repository) question(ctx context.Context, q *Question) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := checkSubject(tx, q.Subject); e != nil {
			return e
		}
		if q.ID != 0 && q.Study {
			if e := unused(tx, q.ID); e != nil {
				return e
			}
		}
		if q.ID == 0 {
			return tx.Create(q).Error
		}
		return tx.Model(q).Select("*").Omit("id").Updates(q).Error
	})
}
func (r *Repository) paper(ctx context.Context, p *Paper, x *PaperRequest) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(x.Counts) > 0 {
			p.IDs = nil
			for _, kind := range kinds {
				n := x.Counts[kind]
				if n == 0 {
					continue
				}
				query := tx.Model(&Question{}).Where("kind=? AND study=?", kind, false)
				if x.Subject != "" {
					query = query.Where("subject=?", x.Subject)
				}
				var ids []int
				if e := query.Pluck("id", &ids).Error; e != nil {
					return e
				}
				if n < 0 || n > len(ids) {
					return fault.Invalid(kind + "数量不足")
				}
				rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
				p.IDs = append(p.IDs, ids[:n]...)
			}
		}
		if len(p.IDs) < 1 || len(p.IDs) > 200 {
			return fault.Invalid("请选择 1 至 200 道题目")
		}
		var count int64
		if e := tx.Model(&Question{}).Where("study=? AND id IN ?", false, p.IDs).Count(&count).Error; e != nil {
			return e
		}
		if int(count) != len(p.IDs) {
			return fault.Invalid("题目重复或不可用")
		}
		if p.ID == 0 {
			return tx.Create(p).Error
		}
		return tx.Model(p).Select("*").Omit("id").Updates(p).Error
	})
}
