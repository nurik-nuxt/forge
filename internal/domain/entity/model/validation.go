package model

import (
	"fmt"
	"regexp"

	"github.com/mechta-market/forge/internal/constant"
	"github.com/mechta-market/forge/internal/errs"
)

// Тексты ошибок валидации
const (
	ErrMsgInvalidCode      = "code должен начинаться с латинской буквы и содержать только латиницу в нижнем регистре, цифры и '_' (до 63 символов)"
	ErrMsgInvalidFieldCode = "code поля должен начинаться с латинской буквы и содержать только латиницу в нижнем регистре, цифры и '_' (до 63 символов)"
	ErrMsgNoPrimaryField   = "у сущности должно быть хотя бы одно поле с is_primary=true"
	ErrMsgRelationRefs     = "у связи должны быть заполнены from_field_id, to_entity_id и to_field_id"
)

// code сущности и поля становятся именем таблицы/колонки в data-plane,
// поэтому валидируем как идентификатор PostgreSQL.
var rxCode = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)

func isValidCode(v string) bool {
	return rxCode.MatchString(v)
}

// Validate — фасад проверки структуры Edit. Проверяются только переданные
// (не nil) поля, что корректно и для создания, и для частичного обновления.
func (e *Edit) Validate() error {
	fieldErrors := make(map[string]string)

	if e.Namespace != nil && !isValidCode(*e.Namespace) {
		fieldErrors["namespace"] = ErrMsgInvalidCode
	}

	if e.Code != nil && !isValidCode(*e.Code) {
		fieldErrors["code"] = ErrMsgInvalidCode
	}

	if e.Storage != nil {
		if err := constant.StorageValidate(*e.Storage); err != nil {
			fieldErrors["storage"] = err.Error()
		}
	}

	if e.Status != nil {
		if err := constant.StatusValidate(*e.Status); err != nil {
			fieldErrors["status"] = err.Error()
		}
	}

	if e.Fields != nil {
		hasPrimary := false
		for i, field := range *e.Fields {
			if !isValidCode(field.Code) {
				fieldErrors[fmt.Sprintf("fields[%d].code", i)] = ErrMsgInvalidFieldCode
			}
			if err := constant.FieldTypeValidate(field.Type); err != nil {
				fieldErrors[fmt.Sprintf("fields[%d].type", i)] = err.Error()
			}
			if field.IsPrimary {
				hasPrimary = true
			}
		}
		if len(*e.Fields) > 0 && !hasPrimary {
			fieldErrors["fields"] = ErrMsgNoPrimaryField
		}
	}

	if e.Relations != nil {
		for i, rel := range *e.Relations {
			if err := constant.RelationKindValidate(rel.Kind); err != nil {
				fieldErrors[fmt.Sprintf("relations[%d].kind", i)] = err.Error()
			}
			if err := constant.OnDeleteValidate(rel.OnDelete); err != nil {
				fieldErrors[fmt.Sprintf("relations[%d].on_delete", i)] = err.Error()
			}
			if rel.FromFieldId == "" || rel.ToEntityId == "" || rel.ToFieldId == "" {
				fieldErrors[fmt.Sprintf("relations[%d]", i)] = ErrMsgRelationRefs
			}
		}
	}

	if len(fieldErrors) > 0 {
		return errs.ErrFull{
			Err:    errs.ValidationError,
			Desc:   "Переданы некорректные данные",
			Fields: fieldErrors,
		}
	}
	return nil
}
