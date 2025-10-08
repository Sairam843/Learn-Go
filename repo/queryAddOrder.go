package repo

import (
	"context"
	"errors"
	"learn_GO/models"
	"net/http"
)

func QueryAddorder(ctc context.Context, orderReq *models.OrderRequest) (*models.Response, error) {

	if orderReq.ConsumerId == 0 {
		return nil, errors.New("consumerId is Required ")
	}
	if orderReq.Price == 0 {
		return nil, errors.New("price is Required ")
	}
	if orderReq.ProductId == 0 {
		return nil, errors.New("productId is Required ")
	}
	if orderReq.Quantity == 0 {
		return nil, errors.New("quantity is Required ")
	}

	tx, err := DB.Begin(ctc)

	if err != nil {
		return nil, err
	}
	
	defer func() {
		if err != nil {
			err = tx.Rollback(ctc)
		} else {
			err = tx.Commit(ctc)
		}
		if err != nil {
			return
		}
	}()

	status := "Order Placed"

	orderId := 0

	err = tx.QueryRow(ctc, `INSERT INTO ORDERS(consumer_id,status)
	 VALUES($1,$2) RETURNING id`,
		orderReq.ConsumerId, status).Scan(&orderId)

	if err != nil {
		return nil, err
	}

	if orderId == 0 {
		return nil, err
	}

	_, err = tx.Exec(ctc, `INSERT INTO order_items
	(order_id,product_id,quantity,price_at_purchase) VALUES($1,$2,$3,$4)`,
		orderId, orderReq.ProductId, orderReq.Quantity, orderReq.Price)

	if err != nil {
		return nil, err
	}

	return &models.Response{
		Code:    http.StatusOK,
		Message: "Order Placed",
		Success: true,
	}, nil
}
