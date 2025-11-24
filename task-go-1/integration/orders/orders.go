package orders

type SaveOrderRequest struct {
	OrderData OrderData `json:"order"`
	IsComped  bool      `json:"isComped"`
}

type OrderData struct {
	UserId   string `json:"userId"`
	Sku      string `json:"sku"`
	Amount   int    `json:"amount"`
	Total    int    `json:"total"`
	Currency string `json:"currency"`
}

type OrderClient struct {
}

type Client interface {
	SaveOrder(request *SaveOrderRequest) error
}

func (c *OrderClient) SaveOrder(request *SaveOrderRequest) error {
	return nil
}
