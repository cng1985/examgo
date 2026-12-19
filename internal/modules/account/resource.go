package account

import (
	"context"
	"examgo/internal/platform/auth"
	"examgo/internal/platform/domain"
	fault "examgo/internal/platform/errors"
	"examgo/internal/platform/response"
	"golang.org/x/crypto/bcrypt"
	"unicode/utf8"
)

type Resource struct {
	repo *Repository
	s    *auth.Store
}

func NewResource(r *Repository, s *auth.Store) *Resource { return &Resource{r, s} }
func (a *Resource) Login(ctx context.Context, x *LoginRequest) (response.Response[LoginResponse], error) {
	u, e := a.repo.find(ctx, x.Login)
	if e != nil || u.Admin != x.Admin || u.Disabled || bcrypt.CompareHashAndPassword([]byte(u.Hash), []byte(x.Password)) != nil {
		return response.Response[LoginResponse]{}, fault.Invalid("账号或密码有误，或账号已停用")
	}
	return response.OK(LoginResponse{a.s.Create(u.ID, u.Admin)}), nil
}
func (a *Resource) Save(ctx context.Context, x *StudentRequest) (response.Response[StudentResponse], error) {
	var out response.Response[StudentResponse]
	if !domain.IsAdmin(ctx) {
		return out, fault.Denied
	}
	v := x.User
	if v.ID < 0 || v.Login == "" || v.Name == "" || utf8.RuneCountInString(v.Login) > 191 {
		return out, fault.Invalid("请检查账号与姓名")
	}
	u := User{ID: v.ID, Name: v.Name, Login: v.Login, Class: v.Class, Disabled: v.Disabled}
	if x.Password != "" || v.ID == 0 {
		if len(x.Password) < 8 || len(x.Password) > 72 {
			return out, fault.Invalid("密码长度应为 8 至 72 字节")
		}
		h, e := bcrypt.GenerateFromPassword([]byte(x.Password), bcrypt.DefaultCost)
		if e != nil {
			return out, e
		}
		u.Hash = string(h)
	}
	if e := a.repo.save(ctx, &u); e != nil {
		return out, e
	}
	if u.Disabled || x.Password != "" {
		a.s.Revoke(u.ID)
	}
	return response.OK(StudentResponse{u.ID}), nil
}
