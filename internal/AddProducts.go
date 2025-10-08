package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"learn_GO/models"
	"learn_GO/repo"
	"net/http"
)

func AddProducts(res http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(res, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	// set header
	res.Header().Set("Content-Type", "application/json")
	// decode body
	var addproductReq models.AddProductRequest
	err := json.NewDecoder(req.Body).Decode(&addproductReq)

	if err != nil {
		http.Error(res, "Invalid Request", http.StatusBadRequest)
		return
	}
	// call repo
	addProduct, err := repo.AddProducts(context.Background(), &addproductReq)
	if err != nil {
		fmt.Println("add", err)
		http.Error(res, "Somthing went wrong", http.StatusBadRequest)
		return
	}
	json.NewEncoder(res).Encode(addProduct)
}
