package model

import (
	"time"

	commonModel "github.com/mechta-market/forge/internal/domain/common/model"
)

// Main — определение пользовательской сущности (запись каталога, meta-plane).
// Fields и Relations хранятся как JSONB-дети этой записи (см. engine-design.md §2).
type Main struct {
	Id          string
	Namespace   string // сервис/проект-владелец (изоляция)
	Code        string // машинное имя → имя таблицы/индекса в data-plane
	Title       string
	Description string
	Storage     string // constant.Storage* (pg | ch | elastic)
	Status      string // constant.Status* (draft | active | archived)

	Revision        int64  // версия определения, растёт при каждом изменении
	AppliedRevision *int64 // какая ревизия материализована в data-plane (nil = ещё не provisioned)

	CreatedAt  time.Time
	ModifiedAt time.Time

	Fields    []*Field
	Relations []*Relation
}

// Field — атрибут/колонка сущности.
type Field struct {
	Id           string  `json:"id"`
	Code         string  `json:"code"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Type         string  `json:"type"` // constant.FieldType*
	Required     bool    `json:"required"`
	IsPrimary    bool    `json:"is_primary"`
	IsUnique     bool    `json:"is_unique"`
	IsIndexed    bool    `json:"is_indexed"`
	DefaultValue *string `json:"default_value"`
	Position     int64   `json:"position"`
}

// Relation — связь PK/FK от поля этой сущности к полю другой сущности.
type Relation struct {
	Id          string `json:"id"`
	Code        string `json:"code"`
	FromFieldId string `json:"from_field_id"` // поле-FK в этой сущности
	ToEntityId  string `json:"to_entity_id"`  // на какую сущность ссылаемся
	ToFieldId   string `json:"to_field_id"`   // на какое поле (PK/unique) ссылаемся
	Kind        string `json:"kind"`          // constant.RelationKind*
	OnDelete    string `json:"on_delete"`     // constant.OnDelete*
}

// ListReq — параметры выборки списка сущностей каталога.
type ListReq struct {
	commonModel.ListParams
	Namespace *string
	Search    *string
	Storage   *string
	Status    *string
}

// Edit — частичное создание/обновление (nil-поле = не менять).
type Edit struct {
	Namespace   *string
	Code        *string
	Title       *string
	Description *string
	Storage     *string
	Status      *string

	Revision        *int64
	AppliedRevision *int64

	ModifiedAt *time.Time

	Fields    *[]*Field
	Relations *[]*Relation
}
