package entity

type GatewayType int8

const (
	GatewayZarinpal GatewayType = 1
	GatewayTara     GatewayType = 2
)

func (g GatewayType) Name() string {
	return [...]string{"zarinpal", "tara"}[g]
}
