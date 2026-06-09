package service

import (
	"context"

	domModel "github.com/mechta-market/forge/internal/domain/entity/model"
)

type RepoDbI interface {
	List(ctx context.Context, pars *domModel.ListReq) ([]*domModel.Main, int64, error)
	Get(ctx context.Context, id string) (*domModel.Main, bool, error)
	Create(ctx context.Context, id string, obj *domModel.Edit) error
	Update(ctx context.Context, id string, obj *domModel.Edit) error
	Delete(ctx context.Context, id string) error
}
