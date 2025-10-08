package internal

import (
	"context"
	"encoding/json"
	"learn_GO/models"
	"learn_GO/repo"
	"learn_GO/utils"
	"net/http"
)

func GetProducts(res http.ResponseWriter, req *http.Request) {

	// Set content type
	res.Header().Set("Content-Type", "application/json")

	// Decode request body
	var productReq models.ProductRequest
	err := json.NewDecoder(req.Body).Decode(&productReq)
	if err != nil {
		var errorRes = models.Response{
			Code:    400,
			Success: false,
			Message: "abra ka dabra Manoj",
		}

		utils.WriteError(res, errorRes, 200, req)

		return
	}

	// Call repo function to fetch products
	products, err := repo.GetProductsRepo(context.Background(), productReq)
	if err != nil {
		var errorRes = models.Response{
			Code:    400,
			Success: false,
			Message: "abra ka dabra",
		}

		utils.WriteError(res, errorRes, 200, req)

		return
	}

	// Return the products as JSON response
	json.NewEncoder(res).Encode(products)
}
