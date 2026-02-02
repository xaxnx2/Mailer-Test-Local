package model

type Users struct {
	User_id           int     `json:"user_id"`
	Email             string  `json:"email"`
	Username          string  `json:"username"`
	Password          string  `json:"password"`
	IsVerified        bool    `json:"is_verified"`
	VerificationToken string  `json:"verification_token"`
	Deposit           float64 `json:"deposit"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

type UserInfoResponse struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
}
