package internal

import (
	"context"
	"encoding/json"
	"learn_GO/models"
	"learn_GO/repo"
	"learn_GO/utils"
	"net/http"
)

func Addorder(res http.ResponseWriter, req *http.Request) {

	res.Header().Set("Content-type", "application/json")

	orderReq := models.OrderRequest{}

	err := json.NewDecoder(req.Body).Decode(&orderReq)

	if err != nil {
		http.Error(res, "invalid request", http.StatusBadRequest)
		return
	}

	order, err := repo.QueryAddorder(context.Background(), &orderReq)

	if err != nil {
		utils.WriteError(res, models.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
			Success: false,
		}, http.StatusOK, orderReq)
		return
	}

	json.NewEncoder(res).Encode(order)

}
