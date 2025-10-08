package models

type Adduser struct {
	UserName string `json:"userName"`
	Email    string `json:"email"`
	Password string `json:"password"`
	RoleId   int    `json:"roleId"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRes struct {
	Response
	JwtToken string `json:"jwt_token"`
	Email    string `json:"email"`
}
