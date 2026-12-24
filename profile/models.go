package profile

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AllUser struct {
	User_id    int
	Username   string
	Email      string
	Password   string
	Img        *string
	Created_at time.Time
	Updated_at *time.Time
}

type AuthUser struct {
	User_id  int
	Email    string
	Username string
}

type UserList struct {
	User_id  int
	Username string
	Email    string
}

type EnClaims struct {
	User_id  int    `json:"user_id"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

type ValidError struct {
	Field   error
	Message string
	Class   string
}


type User struct {
	Username string
	Email    string
	Password string
}
type Claims struct {
	User_id int    `json:"user_id"`
	Email   string `json:"email"`
	jwt.RegisteredClaims
}
