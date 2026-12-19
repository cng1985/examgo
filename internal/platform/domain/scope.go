package domain

import "context"

type Scope struct {
	ActorID   int
	Admin     bool
	RequestID string
}
type key struct{}

func With(ctx context.Context, s Scope) context.Context { return context.WithValue(ctx, key{}, s) }
func Current(ctx context.Context) Scope                 { s, _ := ctx.Value(key{}).(Scope); return s }

func IsAdmin(ctx context.Context) bool {
	s := Current(ctx)
	return s.ActorID > 0 && s.Admin
}
