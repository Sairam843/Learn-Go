package internal

import (
	"context"
	"encoding/json"
	"learn_GO/models"
	"learn_GO/repo"
	"learn_GO/utils"
	"net/http"
)

func GetOrder(res http.ResponseWriter, req *http.Request) {

	res.Header().Set("COntent-type", "application/json")

	var orderReq = models.GetOrderRequest{}

	err := json.NewDecoder(req.Body).Decode(&orderReq)

	if err != nil {
		http.Error(res, "Inavlid request", http.StatusBadRequest)
	}

	getOrder, err := repo.QueryGetOrders(context.Background(), &orderReq)

	if err != nil {
		errRes := models.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
			Success: false,
		}
		utils.WriteError(res, errRes, 200, orderReq)
		return
	}

	json.NewEncoder(res).Encode(&getOrder)
}
