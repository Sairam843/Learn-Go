package repo

import (
	"context"
	"errors"
	"learn_GO/models"
	"learn_GO/service"
	"log"
	"net/http"
)

func AddUserRepo(ctx context.Context, req *models.Adduser) (*models.Response, error) {

	if req.Email == "" {
		return nil, errors.New("email is required")
	}
	if req.Password == "" {
		return nil, errors.New("password is required")
	}
	if req.UserName == "" {
		return nil, errors.New("userName is required")
	}
	if req.RoleId == 0 {
		return nil, errors.New("roleid is required")
	}

	hashedPassword, err := service.HashPassword(req.Password)
	if err != nil {
		log.Fatal(err)
	}

	_, err = DB.Exec(ctx, `INSERT INTO users(username,email,password_hash,role_id) VALUES($1,$2,$3,$4)`, req.UserName, req.Email, hashedPassword, req.RoleId)
	// isValid := service.CheckPasswordHash("mySuperSecret123", hashedPassword)

	if err != nil {
		return nil, err
	}
	return &models.Response{
		Code:    http.StatusCreated,
		Message: "registered Added Succefully",
		Success: true,
	}, nil
}
