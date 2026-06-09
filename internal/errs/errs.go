package errs

type Err string

func (e Err) Error() string {
	return string(e)
}

// common errors
const (
	NoRows            = Err("err_no_rows")
	ServiceNA         = Err("service_not_available")
	NotAuthorized     = Err("not_authorized")
	ObjectNotFound    = Err("object_not_found")
	NotImplemented    = Err("not_implemented")
	IncorrectPageSize = Err("incorrect_page_size")
	IdRequired        = Err("id_required")
	NameRequired      = Err("name_required")
	FieldRequired     = Err("field_required")
	ValidationError   = Err("validation_error")
)

// entity (catalog) errors
const (
	CodeRequired       = Err("code_required")
	CodeAlreadyExists  = Err("code_already_exists")
	StorageRequired    = Err("storage_required")
	PrimaryKeyRequired = Err("primary_key_required")
)

// ErrFull — ошибка с человекочитаемым описанием и пофайловыми деталями
// (мапится в common.ErrorRep: code/message/fields).
type ErrFull struct {
	Err    error
	Desc   string
	Fields map[string]string
}

func (e ErrFull) Error() string {
	return e.Err.Error() + ", desc: " + e.Desc
}
