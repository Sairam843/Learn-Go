package models

type OrderRequest struct {
	ConsumerId int     `json:"consumerId"`
	ProductId  int     `json:"productId"`
	Quantity   int     `json:"quantity"`
	Price      float32 `json:"price"`
}

type GetOrderRequest struct {
	ConsumerId int  `json:"consumerId"`
	All        bool `json:"all"`
	ID         int  `json:"id,omitempty"`
}

type OrderResponse struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
}

type GetOrderResponse struct {
	Response
	Orders []*OrderResponse `json:"orders"`
}
