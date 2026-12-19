package bank

import (
	"context"
	"examgo/internal/platform/domain"
	fault "examgo/internal/platform/errors"
	"examgo/internal/platform/response"
	"slices"
	"strings"
)

type Resource struct{ repo *Repository }

func NewResource(r *Repository) *Resource { return &Resource{r} }

var kinds = []string{"选择题", "填空题", "判断题", "问答题"}

func (r *Resource) Question(ctx context.Context, x *QuestionRequest) (response.Response[BankResponse], error) {
	var out response.Response[BankResponse]
	if !domain.IsAdmin(ctx) {
		return out, fault.Denied
	}
	q := Question(x.Question)
	if e := validate(&q); e != nil {
		return out, e
	}
	if e := r.repo.question(ctx, &q); e != nil {
		return out, e
	}
	return response.OK(BankResponse{q.ID}), nil
}
func (r *Resource) Paper(ctx context.Context, x *PaperRequest) (response.Response[BankResponse], error) {
	var out response.Response[BankResponse]
	if !domain.IsAdmin(ctx) {
		return out, fault.Denied
	}
	p := paperInput(x)
	if p.ID < 0 || p.Title == "" || p.Minutes < 1 || p.Minutes > 1440 || p.End <= p.Begin {
		return out, fault.Invalid("请检查考试名称、时长与起止时间")
	}
	if e := r.repo.paper(ctx, &p, x); e != nil {
		return out, e
	}
	return response.OK(BankResponse{p.ID}), nil
}
func (r *Resource) DeleteQuestion(ctx context.Context, x *DeleteRequest) (response.Response[BankResponse], error) {
	var out response.Response[BankResponse]
	if !domain.IsAdmin(ctx) {
		return out, fault.Denied
	}
	if x.ID <= 0 {
		return out, fault.Invalid("编号错误")
	}
	if e := r.repo.remove(ctx, x.ID, true); e != nil {
		return out, e
	}
	return response.OK(BankResponse{x.ID}), nil
}
func (r *Resource) DeletePaper(ctx context.Context, x *DeleteRequest) (response.Response[BankResponse], error) {
	var out response.Response[BankResponse]
	if !domain.IsAdmin(ctx) {
		return out, fault.Denied
	}
	if x.ID <= 0 {
		return out, fault.Invalid("编号错误")
	}
	if e := r.repo.remove(ctx, x.ID, false); e != nil {
		return out, e
	}
	return response.OK(BankResponse{x.ID}), nil
}

func validate(q *Question) error {
	q.Title = strings.TrimSpace(q.Title)
	q.Answer = strings.TrimSpace(q.Answer)
	if q.Kind != "选择题" {
		q.Options = nil
	}
	for i := range q.Options {
		q.Options[i] = strings.TrimSpace(q.Options[i])
	}
	if q.ID < 0 || !slices.Contains(kinds, q.Kind) || strings.TrimSpace(q.Title) == "" || strings.TrimSpace(q.Answer) == "" || q.Subject == "" {
		return fault.Invalid("请填写完整题目")
	}
	if q.Kind == "选择题" {
		if len(q.Options) < 2 || !slices.Contains(q.Options, q.Answer) {
			return fault.Invalid("至少设置两个选项，并从中选择答案")
		}
		seen := make(map[string]bool, len(q.Options))
		for _, v := range q.Options {
			if v == "" || seen[v] {
				return fault.Invalid("选项不能为空或重复")
			}
			seen[v] = true
		}
	}
	if q.Kind == "判断题" && q.Answer != "正确" && q.Answer != "错误" {
		return fault.Invalid("请选择判断题答案")
	}
	return nil
}
