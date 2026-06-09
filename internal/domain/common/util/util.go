package util

import (
	"github.com/mechta-market/forge/internal/constant"
	"github.com/mechta-market/forge/internal/domain/common/model"
	"github.com/mechta-market/forge/internal/errs"
)

func RequirePageSize(pars model.ListParams, maxPageSize int64) error {
	if maxPageSize == 0 {
		maxPageSize = constant.MaxPageSize
	}

	if pars.PageSize == 0 || pars.PageSize > maxPageSize {
		return errs.IncorrectPageSize
	}

	return nil
}
