package exam

import (
	"context"
	"examgo/internal/platform/domain"
	fault "examgo/internal/platform/errors"
	"examgo/internal/platform/response"
	"go.uber.org/fx"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Resource struct {
	repo *Repository
	mu   sync.Mutex
	ctx  context.Context
	wg   sync.WaitGroup
}

func NewResource(l fx.Lifecycle, r *Repository) *Resource {
	ctx, cancel := context.WithCancel(context.Background())
	a := &Resource{repo: r, ctx: ctx}
	l.Append(fx.Hook{OnStart: func(context.Context) error { a.wg.Add(1); go a.tick(); return nil }, OnStop: func(context.Context) error { cancel(); a.wg.Wait(); return nil }})
	return a
}
func (a *Resource) tick() {
	defer a.wg.Done()
	timer := time.NewTicker(time.Second)
	defer timer.Stop()
	for {
		select {
		case <-a.ctx.Done():
			return
		case <-timer.C:
			if e := a.expire(a.ctx); e != nil && a.ctx.Err() == nil {
				slog.Error("exam expiration failed")
			}
		}
	}
}
func (a *Resource) expire(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	rows, e := a.repo.expired(ctx)
	if e != nil {
		return e
	}
	for _, r := range rows {
		if e = a.write(ctx, r.UID, &AnswerRequest{ID: r.ID}, true); e != nil {
			return e
		}
	}
	return nil
}

type result = response.Response[ExamResponse]

func done(id int, e error) (result, error) {
	if e != nil {
		return result{}, e
	}
	return response.OK(ExamResponse{id}), nil
}
func student(ctx context.Context) int {
	s := domain.Current(ctx)
	if s.Admin {
		return 0
	}
	return s.ActorID
}
func (a *Resource) Start(ctx context.Context, x *StartRequest) (result, error) {
	uid := student(ctx)
	if uid <= 0 {
		return result{}, fault.Denied
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return done(x.ID, a.repo.start(ctx, uid, x.ID))
}
func (a *Resource) Save(ctx context.Context, x *AnswerRequest) (result, error) {
	return a.answer(ctx, x, false)
}
func (a *Resource) Submit(ctx context.Context, x *AnswerRequest) (result, error) {
	return a.answer(ctx, x, true)
}
func (a *Resource) answer(ctx context.Context, x *AnswerRequest, submit bool) (result, error) {
	uid := student(ctx)
	if uid <= 0 {
		return result{}, fault.Denied
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return done(x.ID, a.write(ctx, uid, x, submit))
}
func (a *Resource) write(ctx context.Context, uid int, x *AnswerRequest, submit bool) error {
	pending := false
	e := a.repo.update(ctx, x.ID, uid, func(r *Attempt) error {
		if r.Finish != 0 {
			return nil
		}
		t := now()
		if t < r.Deadline {
			if len(x.Answers) != len(r.Answers) {
				return fault.Invalid("答卷无效")
			}
			r.Answers = x.Answers
			if !submit {
				return nil
			}
		}
		Grade(r, min(t, r.Deadline))
		pending = r.Pending
		return nil
	})
	if e == nil && pending {
		a.enqueue(x.ID)
	}
	return e
}
func (a *Resource) Practice(ctx context.Context, x *PracticeRequest) (response.Response[PracticeResponse], error) {
	uid := student(ctx)
	if uid <= 0 {
		return response.Response[PracticeResponse]{}, fault.Denied
	}
	v, e := a.repo.practice(ctx, uid, x)
	if e != nil {
		return response.Response[PracticeResponse]{}, e
	}
	return response.OK(v), nil
}
func (a *Resource) Configure(ctx context.Context, x *ConfigRequest) (result, error) {
	if !domain.IsAdmin(ctx) {
		return result{}, fault.Denied
	}
	cfg := x.Config
	cfg.URL = strings.TrimRight(strings.TrimSpace(cfg.URL), "/")
	cfg.Model = strings.TrimSpace(cfg.Model)
	v, e := url.Parse(cfg.URL)
	if e != nil || (v.Scheme != "https" && v.Scheme != "http") || v.Hostname() == "" || v.Fragment != "" || v.ForceQuery || v.User != nil || v.RawQuery != "" || cfg.Model == "" {
		return result{}, fault.Invalid("请检查 HTTP 或 HTTPS 接口地址和模型名称")
	}
	return done(1, a.repo.configure(ctx, Config{URL: cfg.URL, Model: cfg.Model, Enabled: cfg.Enabled, NoKey: cfg.NoKey, Secret: strings.TrimSpace(x.Key)}))
}
func (a *Resource) Mark(ctx context.Context, x *MarkRequest) (result, error) {
	if !domain.IsAdmin(ctx) {
		return result{}, fault.Denied
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return done(x.ID, a.repo.update(ctx, x.ID, 0, func(r *Attempt) error {
		if r.Finish == 0 || len(x.Marks) != len(r.Marks) {
			return fault.Invalid("请核对分数")
		}
		for i, m := range x.Marks {
			if m < 0 || m > 100 {
				return fault.Invalid("每题请按百分制评分")
			}
			if m != r.Marks[i] {
				r.Feedback[i] = "人工评分"
			}
		}
		r.Marks = x.Marks
		Sum(r)
		return nil
	}))
}
func (a *Resource) Review(ctx context.Context, x *StartRequest) (result, error) {
	if !domain.IsAdmin(ctx) {
		return result{}, fault.Denied
	}
	cfg, e := a.repo.config(ctx)
	if e != nil {
		return result{}, e
	}
	if !cfg.Enabled {
		return result{}, fault.Invalid("请先启用 AI 阅卷")
	}
	r, e := a.repo.attempt(ctx, x.ID)
	if e != nil || !r.Pending {
		return result{}, fault.Invalid("没有待阅题目")
	}
	a.enqueue(x.ID)
	return done(x.ID, nil)
}
func (a *Resource) enqueue(id int) { a.wg.Add(1); go func() { defer a.wg.Done(); a.review(id) }() }
func (a *Resource) review(id int) {
	ctx := a.ctx
	cfg, e := a.repo.config(ctx)
	if e != nil || !cfg.Enabled {
		return
	}
	r, e := a.repo.attempt(ctx, id)
	if e != nil || !r.Pending {
		return
	}
	for i, q := range r.Questions {
		if q.Kind != "问答题" || r.Marks[i] >= 0 {
			continue
		}
		m, f, err := requestMark(ctx, cfg, q, r.Answers[i])
		if ctx.Err() != nil {
			return
		}
		a.mu.Lock()
		e = a.repo.update(ctx, id, 0, func(latest *Attempt) error {
			if latest.Marks[i] >= 0 {
				return nil
			}
			if err != nil {
				latest.Feedback[i] = "AI 阅卷失败，请人工评分或重试"
			} else {
				latest.Marks[i] = m
				latest.Feedback[i] = "AI 评语：" + f
			}
			Sum(latest)
			return nil
		})
		a.mu.Unlock()
		if e != nil {
			slog.Error("review write failed", "id", id)
		}
	}
}
