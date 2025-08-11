package paymenthandler

import (
	"github.com/labstack/echo/v4"
)

func (h Handler) SetRoutes(e *echo.Echo) {
	v1 := e.Group("/v1/payments")

	v1.POST("/init", h.initPayment, h.Authenticate.Authenticate())
	v1.GET("/verify", h.verify)
}

//http://localhost:8088/v1/payments/verify?Authority=S000000000000000000000000000000xpz5w&Status=OK
