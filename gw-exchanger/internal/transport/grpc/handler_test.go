package grpc

import (
	"errors"
	"net/http"
	"testing"

	"github.com/gmalka/currency-wallet/gw-exchanger/internal/errorcustom"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Test_handleError(t *testing.T) {
	cause := errors.New("private database details")
	tests := []struct {
		name        string
		err         error
		wantCode    codes.Code
		wantMessage string
	}{
		{name: "no error", wantCode: codes.OK},
		{
			name:        "database error",
			err:         errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(cause),
			wantCode:    codes.Internal,
			wantMessage: "Internal server error",
		},
		{
			name:        "service unavailable",
			err:         errorcustom.New("Try again later").WithCode(http.StatusServiceUnavailable),
			wantCode:    codes.Unavailable,
			wantMessage: "Try again later",
		},
		{name: "ordinary Go error", err: cause, wantCode: codes.Internal, wantMessage: "Internal server error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := status.Convert(handleError(tt.err))
			if got.Code() != tt.wantCode {
				t.Errorf("handleError() code = %v, want %v", got.Code(), tt.wantCode)
			}
			if got.Message() != tt.wantMessage {
				t.Errorf("handleError() message = %q, want %q", got.Message(), tt.wantMessage)
			}
		})
	}
}
