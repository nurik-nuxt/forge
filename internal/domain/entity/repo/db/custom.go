package db

import (
	domModel "github.com/mechta-market/forge/internal/domain/entity/model"
)

var (
	allowedSortFields = map[string]string{
		"created_at":  "created_at",
		"modified_at": "modified_at",
		"code":        "code",
	}
)

func (r *Repo) getConditions(pars *domModel.ListReq) (map[string]any, map[string][]any) {
	conditions := make(map[string]any)
	conditionExps := make(map[string][]any)

	if pars == nil {
		return conditions, conditionExps
	}

	if pars.Namespace != nil {
		conditionExps["namespace = ?"] = []any{*pars.Namespace}
	}

	if pars.Storage != nil {
		conditionExps["storage = ?"] = []any{*pars.Storage}
	}

	if pars.Status != nil {
		conditionExps["status = ?"] = []any{*pars.Status}
	}

	if pars.Search != nil {
		v := "%" + *pars.Search + "%"
		conditionExps["(code ilike ? or title ilike ? or description ilike ?)"] = []any{v, v, v}
	}

	return conditions, conditionExps
}
