package repo

import (
	"context"
	"errors"
	"learn_GO/models"
	"net/http"
)

func AddProducts(ctx context.Context, req *models.AddProductRequest) (*models.Response, error) {
	for _, reqMain := range req.Products {

		if reqMain.Name == "" {
			return nil, errors.New("name is Required ")
		}
		if reqMain.Description == "" {
			return nil, errors.New("description is Required ")
		}
		if reqMain.Price == 0 {
			return nil, errors.New("price is Required ")
		}
		if reqMain.Stock == 0 {
			return nil, errors.New("stock is Required ")
		}
		_, err := DB.Exec(
			ctx,
			`INSERT INTO products (
				producer_id,
				name,
				description,
				price,
				stock_quantity
			) VALUES ($1, $2, $3, $4, $5)`,
			req.ProducerId,
			reqMain.Name,
			reqMain.Description,
			reqMain.Price,
			reqMain.Stock,
		)
		if err != nil {
			return nil, err
		}
	}

	return &models.Response{
		Code:    http.StatusCreated,
		Message: "Added sucesfully",
	}, nil
}
