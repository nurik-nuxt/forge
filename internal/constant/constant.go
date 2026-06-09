package constant

import (
	"fmt"
)

const (
	ServiceName = "forge"

	MaxPageSize = 1000
)

// Storage — целевое хранилище data-plane для сущности (см. engine-design.md §1).
const (
	StoragePg      = "pg"
	StorageCh      = "ch"
	StorageElastic = "elastic"
)

func StorageValidate(v string) error {
	switch v {
	case StoragePg,
		StorageCh,
		StorageElastic:
	default:
		return fmt.Errorf("unknown storage: '%s'", v)
	}
	return nil
}

// Status — жизненный цикл определения сущности.
//   - draft    — черновик, в data-plane ещё не материализован;
//   - active   — материализован (provisioned);
//   - archived — выведен из эксплуатации.
const (
	StatusDraft    = "draft"
	StatusActive   = "active"
	StatusArchived = "archived"
)

func StatusValidate(v string) error {
	switch v {
	case StatusDraft,
		StatusActive,
		StatusArchived:
	default:
		return fmt.Errorf("unknown status: '%s'", v)
	}
	return nil
}

// FieldType — storage-agnostic тип поля (forge-тип). Provisioner маппит его
// в нативный тип выбранного хранилища (см. engine-design.md §3).
const (
	FieldTypeString   = "string"
	FieldTypeText     = "text"
	FieldTypeInt      = "int"
	FieldTypeFloat    = "float"
	FieldTypeDecimal  = "decimal"
	FieldTypeBool     = "bool"
	FieldTypeDatetime = "datetime"
	FieldTypeDate     = "date"
	FieldTypeUuid     = "uuid"
	FieldTypeJson     = "json"
)

func FieldTypeValidate(v string) error {
	switch v {
	case FieldTypeString,
		FieldTypeText,
		FieldTypeInt,
		FieldTypeFloat,
		FieldTypeDecimal,
		FieldTypeBool,
		FieldTypeDatetime,
		FieldTypeDate,
		FieldTypeUuid,
		FieldTypeJson:
	default:
		return fmt.Errorf("unknown field type: '%s'", v)
	}
	return nil
}

// RelationKind — вид связи между сущностями.
const (
	RelationKindOneToOne   = "one_to_one"
	RelationKindOneToMany  = "one_to_many"
	RelationKindManyToMany = "many_to_many"
)

func RelationKindValidate(v string) error {
	switch v {
	case RelationKindOneToOne,
		RelationKindOneToMany,
		RelationKindManyToMany:
	default:
		return fmt.Errorf("unknown relation kind: '%s'", v)
	}
	return nil
}

// OnDelete — поведение при удалении связанной записи.
const (
	OnDeleteRestrict = "restrict"
	OnDeleteCascade  = "cascade"
	OnDeleteSetNull  = "set_null"
)

func OnDeleteValidate(v string) error {
	switch v {
	case OnDeleteRestrict,
		OnDeleteCascade,
		OnDeleteSetNull:
	default:
		return fmt.Errorf("unknown on_delete: '%s'", v)
	}
	return nil
}
