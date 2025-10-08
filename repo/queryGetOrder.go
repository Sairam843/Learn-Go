package repo

import (
	"context"
	"learn_GO/models"
	"net/http"
)

func QueryGetOrders(ctx context.Context, orderReq *models.GetOrderRequest) (*models.GetOrderResponse, error) {

	var mainRes = models.GetOrderResponse{
		Response: models.Response{
			Code:    http.StatusOK,
			Message: "order Deatils fetched",
			Success: true,
		},
	}

	if orderReq.All {

		query := `SELECT p.name,p.description,oi.quantity,oi.price_at_purchase 
				FROM orders o JOIN order_items oi ON o.id=oi.order_id
				JOIN products p ON oi.product_id=p.id
				WHERE o.consumer_id=$1`

		rows, err := DB.Query(ctx, query, orderReq.ConsumerId)

		if err != nil {
			return nil, err
		}

		for rows.Next() {
			var (
				tempOrder models.OrderResponse
			)
			err := rows.Scan(&tempOrder.Name, &tempOrder.Description,
				&tempOrder.Quantity, &tempOrder.Price)

			if err != nil {
				return nil, err
			}

			mainRes.Orders = append(mainRes.Orders, &tempOrder)
		}

	} else {

		query := `SELECT p.name,p.description,oi.quantity,oi.price_at_purchase 
				FROM orders o JOIN order_items oi ON o.id=oi.order_id
				JOIN products p ON oi.product_id=p.id
				WHERE o.consumer_id=$1 AND o.id=$2`

		var (
			tempOrder models.OrderResponse
		)

		err := DB.QueryRow(ctx, query, orderReq.ConsumerId, orderReq.ID).Scan(&tempOrder.Name,
			&tempOrder.Description, &tempOrder.Quantity, &tempOrder.Price)

		if err != nil {
			return nil, err
		}

		mainRes.Orders = append(mainRes.Orders, &tempOrder)
	}

	return &mainRes, nil
}
