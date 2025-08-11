package tara


type Config struct {
	Credential string `koanf:"credential"`
}

type Adapter struct{ cfg Config }

func New(cfg Config) *Adapter { return &Adapter{cfg: cfg} }
