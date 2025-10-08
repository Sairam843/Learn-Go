package internal

import (
	"context"
	"encoding/json"
	"learn_GO/models"
	"learn_GO/repo"
	"learn_GO/utils"
	"net/http"
)

func LoginHanddler(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type", "application/json")

	var loginReq = models.LoginRequest{}

	err := json.NewDecoder(req.Body).Decode(&loginReq)

	if err != nil {
		var errorRes = models.Response{
			Code:    400,
			Message: "Invalid JSON body",
			Success: false,
		}
		utils.WriteError(res, errorRes, 200, req)

		return
	}

	loginres, err := repo.LoginQuery(context.Background(), &loginReq)

	if err != nil {
		var errorRes = models.Response{
			Code:    400,
			Success: false,
			Message: err.Error(),
		}
		utils.WriteError(res, errorRes, 200, nil)
		return
	}

	json.NewEncoder(res).Encode(loginres)

}
