package paymenthandler

import (
	"github.com/labstack/echo/v4"
	"github.com/mreza-mz/walletapp/param"
	"net/http"
)

func (h Handler) verify(c echo.Context) error {
	// هرچی وجود داشت بخون
	authority := c.QueryParam("Authority") // Zarinpal
	if authority == "" {
		authority = c.QueryParam("authority")
	}
	refID := c.QueryParam("refId") // Tara
	if refID == "" {
		refID = c.QueryParam("refID") // احتیاط
	}
	//amount := c.QueryParam("amount")

	res, err := h.svc.VerifyAndDeposit(c.Request().Context(), param.VerifyPaymentReq{
		Authority: authority,
		RefID:     refID,
		//Amount:    amount,
	})
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]any{"error": err.Error()})
	}

	if res.OK {
		return c.Redirect(http.StatusFound, res.GatewayRef)
	}
	return c.Redirect(http.StatusFound, res.GatewayRef)
}
