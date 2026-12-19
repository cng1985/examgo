package exam

import (
	"context"
	"gorm.io/gorm"
	"log"
	"math"
	"strings"
	"time"
)

func same(x, y string) bool { return strings.EqualFold(strings.TrimSpace(x), strings.TrimSpace(y)) }
func grade(r *Attempt, t int64) {
	r.Finish = t
	r.Marks = make([]int, len(r.Questions))
	r.Feedback = make([]string, len(r.Questions))
	for i, q := range r.Questions {
		if strings.TrimSpace(r.Answers[i]) == "" {
			continue
		}
		if q.Kind == "问答题" {
			r.Marks[i] = -1
		} else if same(q.Answer, r.Answers[i]) {
			r.Marks[i] = 100
		}
	}
	sum(r)
}
func sum(r *Attempt) {
	s := 0
	r.Pending = false
	for _, m := range r.Marks {
		if m < 0 {
			r.Pending = true
		} else {
			s += m
		}
	}
	r.Score = int(math.Round(float64(s) / float64(len(r.Marks))))
}
func (a *App) finish(r *Attempt, t int64) {
	grade(r, t)
	check(a.db.Save(r).Error)
	if r.Pending {
		go a.review(r.ID)
	}
}
func (a *App) expire() {
	for _, r := range all[Attempt](a.db.Where("finish=0 and deadline<=?", now())) {
		a.finish(&r, r.Deadline)
	}
}
func (a *App) Tick(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			func() {
				a.mu.Lock()
				defer a.mu.Unlock()
				defer func() {
					if recover() != nil {
						log.Print("expiration failed")
					}
				}()
				a.expire()
				for k, s := range a.sessions {
					if time.Now().After(s.expires) {
						delete(a.sessions, k)
					}
				}
			}()
		}
	}
}
func questions(db *gorm.DB, ids []int) []Question {
	var qs []Question
	for _, id := range ids {
		var q Question
		check(db.First(&q, id).Error)
		qs = append(qs, q)
	}
	return qs
}
func (a *App) start(uid, id int) string {
	var p Paper
	if a.db.First(&p, id).Error != nil || !p.Published || now() < p.Begin || p.End <= now() {
		return "当前不在考试时间内"
	}
	var n int64
	check(a.db.Model(&Attempt{}).Where("uid=? and paper_id=?", uid, id).Count(&n).Error)
	if n > 0 {
		return "该试卷已参加"
	}
	t := now()
	r := Attempt{UID: uid, PaperID: id, Start: t, Title: p.Title, Deadline: min(t+int64(p.Minutes)*60, p.End), Questions: questions(a.db, p.IDs), Answers: make([]string, len(p.IDs))}
	check(a.db.Create(&r).Error)
	return ""
}
