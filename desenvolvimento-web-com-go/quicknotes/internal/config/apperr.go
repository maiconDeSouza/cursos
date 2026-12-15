package config

type Apperr struct {
	error
	Code int
}

func NewApperr(err error, c int) *Apperr {
	return &Apperr{
		error: err,
		Code:  c,
	}
}
