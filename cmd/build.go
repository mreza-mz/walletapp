package walletapp

import (
	"github.com/go-playground/validator/v10"
	"github.com/mreza-mz/walletapp/adapter/eventbus"
	"github.com/mreza-mz/walletapp/adapter/gateway"
	"github.com/mreza-mz/walletapp/adapter/gateway/tara"
	"github.com/mreza-mz/walletapp/adapter/gateway/zarinpal"
	"github.com/mreza-mz/walletapp/adapter/mysql"
	"github.com/mreza-mz/walletapp/adapter/redis"
	"github.com/mreza-mz/walletapp/delivery/httpserver/paymenthandler"
	"github.com/mreza-mz/walletapp/repository/mysql/mysqlpayment"
	"github.com/mreza-mz/walletapp/repository/mysql/mysqltransaction"
	"github.com/mreza-mz/walletapp/repository/mysql/mysqlwallet"
	"github.com/mreza-mz/walletapp/service/paymentservice"
	"github.com/mreza-mz/walletapp/service/walletservice"
	"github.com/rabbitmq/amqp091-go"
	"shop/contract"
	"shop/core"
	cfg "shop/core/config"
	"shop/pkg/caching"
)

func BuildApp(cfg cfg.Config, server core.Server, auth contract.Authenticate) {
	// adapters
	db := mysql.New(cfg.Mysql)
	redisAdapter := redis.New(cfg.Redis)
	caching.New(*redisAdapter)
	zarinpal.New(zarinpal.Config{})

	// repos
	payRepo := mysqlpayment.New(db)
	walletRepo := mysqlwallet.New(db)
	txnRepo := mysqltransaction.New(db)

	// services
	ws := walletservice.New(walletRepo, txnRepo)

	// rabbit
	rmqConn, err := amqp091.Dial(cfg.RabbitMQ.URL)
	if err != nil {
		panic(err)
	}
	bus, err := eventbus.New(rmqConn)
	if err != nil {
		panic(err)
	}

	zp := zarinpal.New(zarinpal.Config{
		Credential: cfg.Payment.ZarinpalGate.Credential,
		MerchantID: cfg.Payment.ZarinpalGate.Credential,
		Sandbox:    true,
	})
	tr := tara.New(tara.Config{
		Credential: cfg.Payment.TaraGate.Credential,
	})

	gwRegistry := gateway.NewRegistry(zp, tr)

	// service
	svc := paymentservice.New(cfg.Payment, payRepo, walletRepo, ws, txnRepo, bus, gwRegistry)

	// validator
	v := validator.New()

	// handler
	patHandler := paymenthandler.New(auth, svc, v)

	patHandler.SetRoutes(server.Router)
}
