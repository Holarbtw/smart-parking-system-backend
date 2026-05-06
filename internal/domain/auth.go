package domain

import "github.com/golang-jwt/jwt/v5"

type UserClaims struct {
	UserID int      `json:"user_id"`
	Role   UserRole `json:"role"`
	jwt.RegisteredClaims
}

type AuthContext struct {
	UserID int
	Role   UserRole
}
