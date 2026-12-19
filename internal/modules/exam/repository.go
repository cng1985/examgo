package exam

import (
	"context"
	"examgo/internal/modules/bank"
	fault "examgo/internal/platform/errors"
	"gorm.io/gorm"
	"time"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db} }
func now() int64                            { return time.Now().Unix() }
func (r *Repository) start(ctx context.Context, uid, id int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var p bank.Paper
		if tx.First(&p, id).Error != nil || !p.Published || now() < p.Begin || p.End <= now() {
			return fault.Invalid("当前不在考试时间内")
		}
		var n int64
		if e := tx.Model(&Attempt{}).Where("uid=? and paper_id=?", uid, id).Count(&n).Error; e != nil {
			return e
		}
		if n > 0 {
			return fault.Invalid("该试卷已参加")
		}
		t := now()
		a := Attempt{UID: uid, PaperID: id, Start: t, Title: p.Title, Deadline: min(t+int64(p.Minutes)*60, p.End), Answers: make([]string, len(p.IDs))}
		for _, qid := range p.IDs {
			var q bank.Question
			if e := tx.First(&q, qid).Error; e != nil {
				return e
			}
			a.Questions = append(a.Questions, q)
		}
		return tx.Create(&a).Error
	})
}
func (r *Repository) update(ctx context.Context, id, uid int, change func(*Attempt) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var a Attempt
		q := tx.Where("id=?", id)
		if uid > 0 {
			q = q.Where("uid=?", uid)
		}
		if q.Take(&a).Error != nil {
			return fault.Invalid("答卷不存在")
		}
		if e := change(&a); e != nil {
			return e
		}
		return tx.Save(&a).Error
	})
}
func (r *Repository) config(ctx context.Context) (Config, error) {
	var c Config
	e := r.db.WithContext(ctx).First(&c).Error
	return c, e
}
func (r *Repository) configure(ctx context.Context, c Config) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var old Config
		if e := tx.First(&old).Error; e != nil {
			return e
		}
		c.ID = old.ID
		if c.NoKey {
			c.Secret = ""
		} else if c.URL == old.URL && c.Secret == "" {
			c.Secret = old.Secret
		}
		if c.Enabled && !c.NoKey && c.Secret == "" {
			return fault.Invalid("启用 AI 或变更服务地址需要填写 API Key")
		}
		return tx.Save(&c).Error
	})
}
func (r *Repository) practice(ctx context.Context, uid int, x *PracticeRequest) (PracticeResponse, error) {
	var result PracticeResponse
	e := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var q bank.Question
		if tx.Where("study=?", true).First(&q, x.ID).Error != nil {
			return fault.Invalid("未开放练习")
		}
		result = PracticeResponse{same(x.Answer, q.Answer), q.Answer, q.Explain}
		return tx.Create(&Practice{UID: uid, QID: q.ID, At: now(), Correct: result.Correct}).Error
	})
	return result, e
}
func (r *Repository) expired(ctx context.Context) ([]Attempt, error) {
	var rows []Attempt
	e := r.db.WithContext(ctx).Where("finish=0 and deadline<=?", now()).Order("id").Limit(100).Find(&rows).Error
	return rows, e
}
func (r *Repository) attempt(ctx context.Context, id int) (Attempt, error) {
	var a Attempt
	e := r.db.WithContext(ctx).First(&a, id).Error
	return a, e
}
