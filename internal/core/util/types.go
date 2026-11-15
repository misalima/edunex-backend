package util

type TokenClaims struct {
	UserID string `json:"sub"`
	Email  string `json:"email"`
}
