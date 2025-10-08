package utils

import (
	"encoding/json"
	"learn_GO/models"
	"net/http"
)

func WriteError(res http.ResponseWriter, apiResponse models.Response, headerCode int, userInput interface{}) {

	res.Header().Set("Content-Type", "application/json")

	res.WriteHeader(headerCode)

	response := map[string]interface{}{
		"message": apiResponse.Message,
		"success": apiResponse.Success,
		"code":    apiResponse.Code,
	}

	if userInput != nil {
		response["userInput"] = userInput
	}

	json.NewEncoder(res).Encode(response)
}
