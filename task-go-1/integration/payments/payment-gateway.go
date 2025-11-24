package payments

type ChargeRequest struct {
	UserId   string `json:"userId"`
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
}

type GateWayClient struct {
}

type Gateway interface {
	Charge(request *ChargeRequest) error
}

func (c *GateWayClient) Charge(request *ChargeRequest) error {
	return nil
}
