package model

import (
	"time"

	domModel "github.com/mechta-market/forge/internal/domain/entity/model"
)

type Upsert struct {
	PKId string // по нему идёт поиск при Update/Delete

	Id              *string // пишется при Create
	Namespace       *string
	Code            *string
	Title           *string
	Description     *string
	Storage         *string
	Status          *string
	Revision        *int64
	AppliedRevision *int64
	ModifiedAt      *time.Time
	Fields          *[]*domModel.Field
	Relations       *[]*domModel.Relation
}

func (m *Upsert) CreateColumnMap() map[string]any {
	result := map[string]any{}

	if m.Id != nil {
		result["id"] = *m.Id
	}
	if m.Namespace != nil {
		result["namespace"] = *m.Namespace
	}
	if m.Code != nil {
		result["code"] = *m.Code
	}
	if m.Title != nil {
		result["title"] = *m.Title
	}
	if m.Description != nil {
		result["description"] = *m.Description
	}
	if m.Storage != nil {
		result["storage"] = *m.Storage
	}
	if m.Status != nil {
		result["status"] = *m.Status
	}
	if m.Revision != nil {
		result["revision"] = *m.Revision
	}
	if m.AppliedRevision != nil {
		result["applied_revision"] = m.AppliedRevision
	}
	if m.ModifiedAt != nil {
		result["modified_at"] = *m.ModifiedAt
	}
	if m.Fields != nil {
		result["fields"] = *m.Fields
	}
	if m.Relations != nil {
		result["relations"] = *m.Relations
	}

	return result
}

func (m *Upsert) ReturningColumnMap() map[string]any { return map[string]any{} }

func (m *Upsert) UpdateColumnMap() map[string]any { return m.CreateColumnMap() }

func (m *Upsert) PKColumnMap() map[string]any { return map[string]any{"id": m.PKId} }

// DTO

func DecodeUpsert(v *domModel.Edit) *Upsert {
	return &Upsert{
		Namespace:       v.Namespace,
		Code:            v.Code,
		Title:           v.Title,
		Description:     v.Description,
		Storage:         v.Storage,
		Status:          v.Status,
		Revision:        v.Revision,
		AppliedRevision: v.AppliedRevision,
		ModifiedAt:      v.ModifiedAt,
		Fields:          v.Fields,
		Relations:       v.Relations,
	}
}
