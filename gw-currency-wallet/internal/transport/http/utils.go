package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
)

func readJSON(c *gin.Context, dst any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	if err := c.ShouldBindJSON(dst); err != nil {
		err = errorcustom.InvalidRequestBody.WithCode(http.StatusBadRequest).WithCause(err)
		_ = c.Error(err)
		return err
	}
	return nil
}

func writeError(c *gin.Context, err error) {
	response := errorcustom.HTTPError(err)
	c.AbortWithStatusJSON(response.Code(), response)
}
