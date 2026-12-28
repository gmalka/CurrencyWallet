package errorcustom

import (
	"net/http"

	"google.golang.org/grpc/codes"
)

var httpToGRPC = map[int]codes.Code{
	http.StatusBadRequest:          codes.InvalidArgument,
	http.StatusNotFound:            codes.NotFound,
	http.StatusInternalServerError: codes.Internal,
	http.StatusServiceUnavailable:  codes.Unavailable,
}

func GRPCCode(httpCode int) codes.Code {
	if code, ok := httpToGRPC[httpCode]; ok {
		return code
	}
	return codes.Internal
}
