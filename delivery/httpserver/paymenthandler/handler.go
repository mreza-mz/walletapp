package paymenthandler

import (
	"github.com/go-playground/validator/v10"
	"github.com/mreza-mz/walletapp/service/paymentservice"
	"shop/contract"
)

type Handler struct {
	contract.Authenticate
	svc      paymentservice.Service
	validate *validator.Validate
}

func New(auth contract.Authenticate, paymentSvc paymentservice.Service, validate *validator.Validate) Handler {
	return Handler{Authenticate: auth, svc: paymentSvc, validate: validate}
}
