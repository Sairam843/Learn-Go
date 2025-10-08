package repo

import (
	"context"
	"errors"
	"fmt"
	"learn_GO/middleware"
	"learn_GO/models"
	"learn_GO/service"
	"net/http"
)

func LoginQuery(ctc context.Context, req *models.LoginRequest) (*models.LoginRes, error) {

	if req.Email == "" {
		return nil, errors.New("email is required")
	}

	if req.Password == "" {
		return nil, errors.New("password is required")
	}

	var storedHashedPwd string

	err := DB.QueryRow(ctc,
		`SELECT password_hash FROM users 
		WHERE email=$1`, req.Email).Scan(&storedHashedPwd)

	if err != nil {
		fmt.Println("err", err)
		return nil, errors.New("user not found")

	}

	match := service.CheckPasswordHash(req.Password, storedHashedPwd)

	if !match {
		return nil, errors.New("wrong password")
	}

	token, err := middleware.GenerateJWT(req.Email)

	if err != nil {
		return nil, errors.New("error creating token")
	}

	return &models.LoginRes{
		Response: models.Response{
			Code:    http.StatusOK,
			Message: "Login Succesfull",
			Success: true,
		},
		Email:    req.Email,
		JwtToken: token,
	}, nil

}
