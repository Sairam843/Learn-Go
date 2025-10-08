package internal

import (
	"learn_GO/middleware"
	"net/http"
)

func Protect(f http.HandlerFunc) http.Handler {
	return middleware.JWTMiddleware(f)
}
