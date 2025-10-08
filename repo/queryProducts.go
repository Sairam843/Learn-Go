package repo

import (
	"context"
	"learn_GO/models"
	"net/http"
)

func GetProductsRepo(ctx context.Context, productReq models.ProductRequest) (*models.ProductResponse, error) {

	products := models.ProductResponse{
		Response: models.Response{
			Code:    http.StatusOK,
			Message: "Data retrived succefully",
			Success: true,
		},
	}

	if productReq.All {
		offset := (productReq.Page - 1) * productReq.Count

		rows, err := DB.Query(ctx, "SELECT name,price FROM products limit $1 OFFSET $2 ", productReq.Count, offset)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var (
				tempProduct models.Product
			)
			err = rows.Scan(&tempProduct.Name, &tempProduct.Price)
			if err != nil {
				return nil, err
			}
			products.Products = append(products.Products, &tempProduct)
		}

		err = rows.Err()
		if err != nil {
			return nil, err
		}

	} else {
		var (
			tempProduct models.Product
		)

		err := DB.QueryRow(ctx, "SELECT name,price FROM products WHERE id=$1", productReq.ID).Scan(&tempProduct.Name, &tempProduct.Price)
		if err != nil {
			return nil, err
		}

		products.Products = append(products.Products, &tempProduct)

	}
	return &products, nil
}
