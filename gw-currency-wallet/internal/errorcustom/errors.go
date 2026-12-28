package errorcustom

import "fmt"

type CustomError struct {
	Msg  string `json:"error"`
	code int

	cause error
}

var _ error = CustomError{}

func New(msg string) CustomError {
	return CustomError{
		Msg: msg,
	}
}

func (e CustomError) WithCause(err error) CustomError {
	e.cause = err
	return e
}

func (e CustomError) Unwrap() error {
	return e.cause
}

func (e CustomError) WithCode(code int) CustomError {
	e.code = code
	return e
}

func (e CustomError) Code() int {
	return e.code
}

func (e CustomError) Message() string {
	return e.Msg
}

func (e CustomError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %v", e.Msg, e.cause)
	}

	return e.Msg
}
