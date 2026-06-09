package model

import (
	"time"

	domModel "github.com/mechta-market/forge/internal/domain/entity/model"
)

type Select struct {
	Id              string
	Namespace       string
	Code            string
	Title           string
	Description     string
	Storage         string
	Status          string
	Revision        int64
	AppliedRevision *int64
	CreatedAt       time.Time
	ModifiedAt      time.Time
	Fields          []*domModel.Field
	Relations       []*domModel.Relation
}

func (m *Select) ListColumnMap() map[string]any {
	return map[string]any{
		"id":               &m.Id,
		"namespace":        &m.Namespace,
		"code":             &m.Code,
		"title":            &m.Title,
		"description":      &m.Description,
		"storage":          &m.Storage,
		"status":           &m.Status,
		"revision":         &m.Revision,
		"applied_revision": &m.AppliedRevision,
		"created_at":       &m.CreatedAt,
		"modified_at":      &m.ModifiedAt,
		"fields":           &m.Fields,
		"relations":        &m.Relations,
	}
}

func (m *Select) PKColumnMap() map[string]any { return map[string]any{"id": m.Id} }

func (m *Select) DefaultSortColumns() []string { return []string{"created_at"} }

// DTO

func EncodeSelect(v *Select, _ int) *domModel.Main {
	return &domModel.Main{
		Id:              v.Id,
		Namespace:       v.Namespace,
		Code:            v.Code,
		Title:           v.Title,
		Description:     v.Description,
		Storage:         v.Storage,
		Status:          v.Status,
		Revision:        v.Revision,
		AppliedRevision: v.AppliedRevision,
		CreatedAt:       v.CreatedAt,
		ModifiedAt:      v.ModifiedAt,
		Fields:          v.Fields,
		Relations:       v.Relations,
	}
}
