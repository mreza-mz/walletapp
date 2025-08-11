package zarinpal

type Config struct {
	Credential         string `koanf:"credential"`
	MerchantID         string
	Sandbox            bool   // true for test
	Currency           string // "IRR" | "IRT"
	DefaultDescription string
	DefaultMetadata    map[string]string // mobile/email/card_pan ...
}

type Adapter struct {
	cfg Config
}

func New(cfg Config) *Adapter {
	return &Adapter{cfg: cfg}
}

func (a *Adapter) apiBase() string {
	if a.cfg.Sandbox {
		return "https://sandbox.zarinpal.com/pg/v4/payment"
	}
	return "https://api.zarinpal.com/pg/v4/payment"
}

func (a *Adapter) startPayBase() string {
	if a.cfg.Sandbox {
		return "https://sandbox.zarinpal.com/pg/StartPay/"
	}
	return "https://www.zarinpal.com/pg/StartPay/"
}
