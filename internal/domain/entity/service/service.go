package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/samber/lo"

	"github.com/mechta-market/forge/internal/constant"
	domModel "github.com/mechta-market/forge/internal/domain/entity/model"
	"github.com/mechta-market/forge/internal/errs"
)

type Service struct {
	repoDb RepoDbI
}

func New(repoDb RepoDbI) *Service { return &Service{repoDb: repoDb} }

func (s *Service) List(ctx context.Context, pars *domModel.ListReq) ([]*domModel.Main, int64, error) {
	items, tCount, err := s.repoDb.List(ctx, pars)
	if err != nil {
		return nil, 0, fmt.Errorf("repoDb.List: %w", err)
	}
	return items, tCount, nil
}

func (s *Service) Get(ctx context.Context, id string, errNE bool) (*domModel.Main, bool, error) {
	result, found, err := s.repoDb.Get(ctx, id)
	if err != nil {
		return nil, false, fmt.Errorf("repoDb.Get: %w", err)
	}
	if !found {
		if errNE {
			return nil, false, errs.ObjectNotFound
		}
		return nil, false, nil
	}
	return result, found, nil
}

func (s *Service) Create(ctx context.Context, obj *domModel.Edit) (string, error) {
	id := uuid.NewString()

	// дефолты нового определения
	if obj.Status == nil {
		obj.Status = lo.ToPtr(constant.StatusDraft)
	}
	obj.Revision = lo.ToPtr(int64(1))
	obj.AppliedRevision = nil // ещё не материализовано в data-plane
	obj.ModifiedAt = nil      // created_at/modified_at проставит БД (default now())

	ensureChildIds(obj)

	if err := s.repoDb.Create(ctx, id, obj); err != nil {
		return "", fmt.Errorf("repoDb.Create: %w", err)
	}
	return id, nil
}

func (s *Service) Update(ctx context.Context, id string, obj *domModel.Edit) error {
	current, found, err := s.repoDb.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("repoDb.Get: %w", err)
	}
	if !found {
		return errs.ObjectNotFound
	}

	// любое изменение определения поднимает revision (см. engine-design.md §4)
	obj.Revision = lo.ToPtr(current.Revision + 1)
	obj.ModifiedAt = lo.ToPtr(time.Now())

	ensureChildIds(obj)

	if err = s.repoDb.Update(ctx, id, obj); err != nil {
		return fmt.Errorf("repoDb.Update: %w", err)
	}
	return nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.repoDb.Delete(ctx, id); err != nil {
		return fmt.Errorf("repoDb.Delete: %w", err)
	}
	return nil
}

// ensureChildIds проставляет uuid новым полям и связям (у которых id ещё пуст).
func ensureChildIds(obj *domModel.Edit) {
	if obj.Fields != nil {
		for _, f := range *obj.Fields {
			if f != nil && f.Id == "" {
				f.Id = uuid.NewString()
			}
		}
	}
	if obj.Relations != nil {
		for _, r := range *obj.Relations {
			if r != nil && r.Id == "" {
				r.Id = uuid.NewString()
			}
		}
	}
}
