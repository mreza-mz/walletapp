package paymentservice

import (
	"github.com/mreza-mz/walletapp/adapter/eventbus"
	"github.com/mreza-mz/walletapp/adapter/gateway"
	"github.com/mreza-mz/walletapp/repository/mysql/mysqlpayment"
	"github.com/mreza-mz/walletapp/repository/mysql/mysqltransaction"
	"github.com/mreza-mz/walletapp/repository/mysql/mysqlwallet"
	"github.com/mreza-mz/walletapp/service/walletservice"
)

type IPGConfig struct {
	Credential string `koanf:"credential"`
}
type Config struct {
	SuccessCallbackUrl string    `koanf:"success_callback_url"`
	FailCallbackUrl    string    `koanf:"fail_callback_url"`
	ZarinpalGate       IPGConfig `koanf:"zarinpal_gate"`
	TaraGate           IPGConfig `koanf:"tara_gate"`
}

type Service struct {
	config     Config
	payRepo    *mysqlpayment.DB
	walletRepo *mysqlwallet.DB
	walletSvc  walletservice.Service
	txnRepo    *mysqltransaction.DB
	bus        eventbus.EventBus
	gwRegistry *gateway.Registry
}

func New(config Config, pay *mysqlpayment.DB, w *mysqlwallet.DB, walletSvc walletservice.Service, t *mysqltransaction.DB, bus eventbus.EventBus, gwRegistry *gateway.Registry) Service {
	return Service{config: config, payRepo: pay, walletRepo: w, walletSvc: walletSvc, txnRepo: t, bus: bus, gwRegistry: gwRegistry}
}
