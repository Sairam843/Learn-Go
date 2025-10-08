package internal

import (
	"encoding/json"
	"net/http"
)

type Hello struct {
	Hello string `json:"hello"`
}

func HelloEndpoint(res http.ResponseWriter, req *http.Request) {
	h := Hello{Hello: "world"}
	json.NewEncoder(res).Encode(h)
}
