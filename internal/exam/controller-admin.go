package exam

import (
	"math/rand/v2"
	"net/url"
	"slices"
	"strings"
)

var kinds = []string{"选择题", "填空题", "判断题", "问答题"}

func (a *App) manage(op string, x Input) string {
	db := a.db
	switch op {
	case "question":
		q := x.Question
		if q.Study && q.ID != 0 {
			for _, p := range all[Paper](db) {
				if slices.Contains(p.IDs, q.ID) {
					return "已组卷题目不能改为练习题"
				}
			}
		}
		if !slices.Contains(kinds, q.Kind) || strings.TrimSpace(q.Title) == "" || strings.TrimSpace(q.Answer) == "" || q.Subject == "" {
			return "请填写完整题目"
		}
		if q.Kind == "选择题" {
			if len(q.Options) < 2 || !slices.Contains(q.Options, q.Answer) {
				return "至少设置两个选项，并从中选择答案"
			}
			for i, v := range q.Options {
				if strings.TrimSpace(v) == "" || slices.Contains(q.Options[:i], v) {
					return "选项不能为空或重复"
				}
			}
		}
		if q.Kind == "判断题" && q.Answer != "正确" && q.Answer != "错误" {
			return "请选择判断题答案"
		}
		check(db.Save(&q).Error)
	case "deleteQuestion":
		for _, p := range all[Paper](db) {
			if slices.Contains(p.IDs, x.ID) {
				return "请先从试卷「" + p.Title + "」中移除此题"
			}
		}
		check(db.Delete(&Question{}, x.ID).Error)
	case "paper":
		p := x.Paper
		if p.Title == "" || p.Minutes < 1 || p.Minutes > 1440 || p.End <= p.Begin {
			return "请检查考试名称、时长与起止时间"
		}
		if len(x.Counts) > 0 {
			p.IDs = nil
			for _, kind := range kinds {
				n := x.Counts[kind]
				if n == 0 {
					continue
				}
				query := db.Where("kind=? and study=false", kind)
				if x.Subject != "" {
					query = query.Where("subject=?", x.Subject)
				}
				qs := all[Question](query)
				if n < 0 || n > len(qs) {
					return kind + "数量不足"
				}
				rand.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
				for _, q := range qs[:n] {
					p.IDs = append(p.IDs, q.ID)
				}
			}
		}
		if len(p.IDs) == 0 || len(p.IDs) > 200 || len(all[Question](db.Where("study=false and id IN ?", p.IDs))) != len(p.IDs) {
			return "请选择 1 至 200 道不同的题目"
		}
		check(db.Save(&p).Error)
	case "deletePaper":
		check(db.Delete(&Paper{}, x.ID).Error)
	case "user":
		u := x.User
		u.Admin = false
		if u.Login == "" || u.Name == "" {
			return "请输入账号与姓名"
		}
		if u.ID != 0 {
			var old User
			if db.Where("admin=false").First(&old, u.ID).Error != nil {
				return "学生不存在"
			}
			u.Hash = old.Hash
		}
		if x.Password != "" || u.ID == 0 {
			if len(x.Password) < 8 || len(x.Password) > 72 {
				return "密码长度应为 8 至 72 字节"
			}
			u.Hash = hash(x.Password)
		}
		if db.Save(&u).Error != nil {
			return "账号已存在"
		}
		if u.Disabled || x.Password != "" {
			for k, s := range a.sessions {
				if s.uid == u.ID {
					delete(a.sessions, k)
				}
			}
		}
	case "config":
		cfg := x.Config
		cfg.ID = 1
		var old Config
		check(db.First(&old).Error)
		cfg.URL = strings.TrimRight(cfg.URL, "/")
		v, e := url.Parse(cfg.URL)
		if e != nil || v.Scheme != "https" || v.Host == "" || v.User != nil || v.RawQuery != "" || cfg.Model == "" {
			return "请检查 HTTPS 接口地址和模型名称"
		}
		if cfg.URL == old.URL {
			cfg.Secret = old.Secret
		}
		if x.Key != "" {
			cfg.Secret = x.Key
		}
		if cfg.Enabled && cfg.Secret == "" {
			return "启用 AI 或变更服务地址需要填写 API Key"
		}
		check(db.Save(&cfg).Error)
	case "mark", "ai":
		var r Attempt
		if db.Where("finish>0").First(&r, x.ID).Error != nil {
			return "答卷不存在"
		}
		if op == "ai" {
			var cfg Config
			check(db.First(&cfg).Error)
			if !cfg.Enabled {
				return "请先启用 AI 阅卷"
			}
			go a.review(r.ID)
			return ""
		}
		if len(x.Marks) != len(r.Marks) {
			return "请核对分数"
		}
		for i, m := range x.Marks {
			if m < 0 || m > 100 {
				return "每题请按百分制评分"
			}
			if m != r.Marks[i] {
				r.Feedback[i] = "人工评分"
			}
		}
		r.Marks = x.Marks
		sum(&r)
		check(db.Save(&r).Error)
	default:
		return "操作不存在"
	}
	return ""
}
