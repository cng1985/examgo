package portal

import (
	"context"
	"examgo/internal/modules/account"
	"examgo/internal/modules/bank"
	"examgo/internal/modules/exam"
	"examgo/internal/platform/domain"
	fault "examgo/internal/platform/errors"
	"examgo/internal/platform/response"
	"gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db} }

type snapshot struct {
	me       account.User
	subjects []bank.SubjectSimple

	papers    []bank.Paper
	questions []bank.Question
	records   []exam.Attempt
	practice  []exam.Practice
	config    exam.Config
}

func (r *Repository) load(ctx context.Context) (snapshot, error) {
	var v snapshot
	s := domain.Current(ctx)
	db := r.db.WithContext(ctx)
	if db.Where("admin=? AND disabled=?", s.Admin, false).First(&v.me, s.ActorID).Error != nil {
		return v, fault.Unauthorized
	}
	papers, questions, records := db, db, db
	if s.Admin {
		if e := db.Model(&bank.Subject{}).Select("subjects.id,subjects.name,COUNT(questions.id) AS count").Joins("LEFT JOIN questions ON questions.subject=subjects.name").Group("subjects.id,subjects.name").Order("subjects.id").Scan(&v.subjects).Error; e != nil {
			return v, e
		}
		return v, db.First(&v.config).Error
	} else {
		papers = db.Where("published=?", true)
		questions = db.Where("study=?", true)
		records = db.Where("uid=?", s.ActorID)
		if e := db.Where("uid=?", s.ActorID).Order("id").Find(&v.practice).Error; e != nil {
			return v, e
		}
	}
	if e := papers.Order("id").Find(&v.papers).Error; e != nil {
		return v, e
	}
	if e := questions.Order("id").Find(&v.questions).Error; e != nil {
		return v, e
	}
	err := records.Order("id desc").Find(&v.records).Error
	return v, err
}

func page[E, T any](ctx context.Context, db *gorm.DB, x *AdminSearch, convert func(E) T) (response.PageResponse[T], error) {
	var empty response.PageResponse[T]
	scope := domain.Current(ctx)
	if !scope.Admin || scope.ActorID == 0 {
		return empty, fault.Denied
	}
	if x.Size < 1 || x.Size > 100 || x.Page < 1 || x.Page > 1000000 {
		return empty, fault.Invalid("分页参数错误")
	}
	var rows []E
	var total int64
	if e := db.Count(&total).Error; e != nil {
		return empty, e
	}
	if e := db.Offset((x.Page - 1) * x.Size).Limit(x.Size).Find(&rows).Error; e != nil {
		return empty, e
	}
	data := make([]T, 0, len(rows))
	for _, v := range rows {
		data = append(data, convert(v))
	}
	return response.PageResponse[T]{Code: 200, Msg: "success", Data: data, Total: total, Page: x.Page, PageSize: x.Size}, nil
}

type gradeRow struct {
	exam.Attempt
	Student string
}

func (r *Repository) Students(ctx context.Context, x *AdminSearch) (response.PageResponse[account.StudentSimple], error) {
	db := r.db.WithContext(ctx).Model(&account.User{}).Where("admin=?", false).Order("id desc")
	if x.Keyword != "" {
		q := "%" + x.Keyword + "%"
		db = db.Where("name LIKE ? OR login LIKE ? OR class LIKE ?", q, q, q)
	}
	return page(ctx, db, x, account.Student)
}
func (r *Repository) Papers(ctx context.Context, x *AdminSearch) (response.PageResponse[bank.PaperSimple], error) {
	db := r.db.WithContext(ctx).Model(&bank.Paper{}).Order("id desc")
	if x.Keyword != "" {
		q := "%" + x.Keyword + "%"
		db = db.Where("title LIKE ?", q)
	}
	return page(ctx, db, x, func(p bank.Paper) bank.PaperSimple { return bank.PaperSimple(p) })
}
func (r *Repository) Questions(ctx context.Context, x *AdminSearch) (response.PageResponse[bank.QuestionSimple], error) {
	db := r.db.WithContext(ctx).Model(&bank.Question{}).Order("id desc")
	if x.Subject != "" {
		db = db.Where("subject=?", x.Subject)
	}
	if x.Kind != "" {
		db = db.Where("kind=?", x.Kind)
	}
	if x.Keyword != "" {
		q := "%" + x.Keyword + "%"
		db = db.Where("title LIKE ? OR kind LIKE ? OR subject LIKE ?", q, q, q)
	}
	return page(ctx, db, x, func(q bank.Question) bank.QuestionSimple { return bank.Summary(q, true) })
}
func (r *Repository) Grades(ctx context.Context, x *AdminSearch) (response.PageResponse[GradingSimple], error) {
	db := r.db.WithContext(ctx).Model(&exam.Attempt{}).Joins("JOIN users ON users.id = attempts.uid").Where("attempts.finish>0").Order("attempts.finish desc, attempts.id desc")
	if x.Keyword != "" {
		q := "%" + x.Keyword + "%"
		db = db.Where("attempts.title LIKE ? OR users.name LIKE ?", q, q)
	}
	db = db.Select("attempts.*,users.name AS student")
	return page(ctx, db, x, func(row gradeRow) GradingSimple { return GradingSimple{exam.Summary(row.Attempt), row.Student} })
}
