package config

type Apperr struct {
	error
	Code int
}

func NewApperr(err error, c int) error {
	return &Apperr{
		error: err,
		Code:  c,
	}
}
