package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
)

type WalletHandler struct {
	service WalletService
}

func NewWalletHandler(service WalletService) *WalletHandler {
	return &WalletHandler{service: service}
}

func (h *WalletHandler) GetBalance(c *gin.Context) {
	id, ok := userIDFromContext(c.Request.Context())
	if !ok {
		writeError(c, errorcustom.ErrUnauthorized.WithCode(http.StatusUnauthorized))
		return
	}
	balance, err := h.service.GetBalance(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.BalanceResponse{Balance: balance})
}

func (h *WalletHandler) GetExchangeRates(c *gin.Context) {
	rates, err := h.service.GetExchangeRates(c.Request.Context())
	if err != nil {
		writeError(c, errorcustom.ErrGetExchangeRates.WithCode(http.StatusInternalServerError).WithCause(err))
		return
	}
	c.JSON(http.StatusOK, models.RatesResponse{Rates: rates})
}

func (h *WalletHandler) Deposit(c *gin.Context) {
	id, ok := userIDFromContext(c.Request.Context())
	if !ok {
		writeError(c, errorcustom.ErrUnauthorized.WithCode(http.StatusUnauthorized))
		return
	}
	var req models.WalletRequest
	if err := readJSON(c, &req); err != nil {
		writeError(c, errorcustom.ErrInvalidDeposit.WithCode(http.StatusBadRequest).WithCause(err))
		return
	}

	balance, err := h.service.Deposit(c.Request.Context(), id, req.Currency, req.Amount)
	if err != nil {
		if errorcustom.HTTPError(err).Code() == http.StatusBadRequest {
			err = errorcustom.ErrInvalidDeposit.WithCode(http.StatusBadRequest).WithCause(err)
		}
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.WalletResponse{
		Message:    "Account topped up successfully",
		NewBalance: balance,
	})
}

func (h *WalletHandler) Withdraw(c *gin.Context) {
	id, ok := userIDFromContext(c.Request.Context())
	if !ok {
		writeError(c, errorcustom.ErrUnauthorized.WithCode(http.StatusUnauthorized))
		return
	}
	var req models.WalletRequest
	if err := readJSON(c, &req); err != nil {
		writeError(c, errorcustom.ErrInvalidWithdrawal.WithCode(http.StatusBadRequest).WithCause(err))
		return
	}

	balance, err := h.service.Withdraw(c.Request.Context(), id, req.Currency, req.Amount)
	if err != nil {
		switch errorcustom.HTTPError(err).Code() {
		case http.StatusBadRequest, http.StatusNotFound:
			err = errorcustom.ErrInvalidWithdrawal.WithCode(http.StatusBadRequest).WithCause(err)
		}
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.WalletResponse{
		Message:    "Withdrawal successful",
		NewBalance: balance,
	})
}

func (h *WalletHandler) Exchange(c *gin.Context) {
	id, ok := userIDFromContext(c.Request.Context())
	if !ok {
		writeError(c, errorcustom.ErrUnauthorized.WithCode(http.StatusUnauthorized))
		return
	}
	var req models.ExchangeRequest
	if err := readJSON(c, &req); err != nil {
		writeError(c, errorcustom.ErrInvalidExchange.WithCode(http.StatusBadRequest).WithCause(err))
		return
	}

	balance, amountTo, err := h.service.Exchange(c.Request.Context(), id, req.FromCurrency, req.ToCurrency, req.Amount)
	if err != nil {
		switch errorcustom.HTTPError(err).Code() {
		case http.StatusBadRequest, http.StatusNotFound:
			err = errorcustom.ErrInvalidExchange.WithCode(http.StatusBadRequest).WithCause(err)
		}
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, models.WalletResponse{
		Message:         "Exchange successful",
		NewBalance:      balance,
		ExchangedAmount: &amountTo,
	})
}
