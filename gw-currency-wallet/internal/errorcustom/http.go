package errorcustom

import (
	"errors"
	"net/http"
)

func HTTPError(err error) CustomError {
	if err == nil {
		return CustomError{code: http.StatusOK}
	}

	var custom interface {
		error
		Code() int
		Message() string
		Unwrap() error
	}
	if !errors.As(err, &custom) {
		return ErrInternalServer.WithCode(http.StatusInternalServerError).WithCause(err)
	}

	status := custom.Code()
	if status < 400 || status > 599 {
		status = http.StatusInternalServerError
	}
	return CustomError{Msg: custom.Message(), code: status, cause: custom.Unwrap()}
}
