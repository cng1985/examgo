package portal

import (
	"context"

	"examgo/internal/platform/domain"
	fault "examgo/internal/platform/errors"
	"examgo/internal/platform/response"
)

type Resource struct{ repo *Repository }

func NewResource(r *Repository) *Resource { return &Resource{r} }
func (a *Resource) State(ctx context.Context, x *PortalSearch) (response.Response[PortalResponse], error) {
	var out response.Response[PortalResponse]
	if domain.Current(ctx).ActorID <= 0 {
		return out, fault.Unauthorized
	}
	v, e := a.repo.load(ctx)
	if e != nil {
		return out, e
	}
	return response.OK(convert(v)), nil
}
