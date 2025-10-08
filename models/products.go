package models

type Product struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int64   `josn:"stock"`
}

type ProductRequest struct {
	All   bool `json:"all"`
	ID    int  `json:"id,omitempty"`
	Page  int  `json:"page"`
	Count int  `json:"count"`
}

type AddProductRequest struct {
	Products []Product `json:"products"`
	ProducerId   int64     `json:"producerId"`
}

type Response struct {
	Code    int64  `json:"code"`
	Message string `json:"message"`
	Success bool   `json:"success"`
}

type ProductResponse struct {
	Response
	Products []*Product `json:"products"`
}
