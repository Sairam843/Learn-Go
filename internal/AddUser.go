package internal

import (
	"context"
	"encoding/json"
	"learn_GO/models"
	"learn_GO/repo"
	"net/http"
)

func AddUser(res http.ResponseWriter, req *http.Request) {

	if req.Method != http.MethodPost {
		http.Error(res, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	req.Header.Set("Content-type", "application/json")
	var adduser = &models.Adduser{}
	
	err := json.NewDecoder(req.Body).Decode(adduser)

	if err != nil {
		http.Error(res, "Invalid request", http.StatusBadRequest)
		return
	}

	user, err := repo.AddUserRepo(context.Background(), adduser)

	if err != nil {
		http.Error(res, "Somthing went wrong", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(res).Encode(user)

}
