package apperr

type TypeErr string

const (
	TypeValidation TypeErr = "VALIDATION"
	TypeInternal   TypeErr = "INTERNAL"
	TypeUUID       TypeErr = "UUID"
	TypeNotFound   TypeErr = "NOT_FOUND"
)

type FieldError struct {
	Field   string
	Message string
}

type Error struct {
	TypeErr TypeErr
	Message string
	Fields  []FieldError
	Err     error
}

func NewError(typeErr TypeErr, message string, fields []FieldError, err error) *Error {
	return &Error{
		TypeErr: typeErr,
		Message: message,
		Fields:  fields,
		Err:     err,
	}
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Err
}
