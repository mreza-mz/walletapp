package paymenthandler

import (
	"github.com/labstack/echo/v4"
	"github.com/mreza-mz/walletapp/param"
	"net/http"
	"shop/pkg/claim"
	"shop/pkg/httpmsg"
)

func (h Handler) initPayment(c echo.Context) error {
	lang := c.Get("lang").(string)

	var req param.InitPaymentReq
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"message": "bad request"})
	}
	if err := h.validate.Struct(req); err != nil {
		return httpmsg.HttpValidationError(&lang, err, req)
	}

	claims := claim.GetClaimsFromEchoContext(c)
	req.UserID = claims.UserID
	req.ReferenceType = 1
	req.ReferenceID = 1

	res, err := h.svc.InitPayment(c.Request().Context(), req)
	if err != nil {
		return httpmsg.HttpError(lang, err)
	}
	return c.JSON(http.StatusOK, res)
}
