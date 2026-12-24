package authtoken

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	tokenIssuer   = "go-example"
	tokenAudience = "go-example"
)

func secret() ([]byte, error) {
	s := os.Getenv("JWT_SECRET")
	if s == "" {
		return nil, errors.New("authtoken: не задана переменная окружения JWT_SECRET")
	}
	return []byte(s), nil
}

// NewVisitorToken — единый выпуск токена доступа.
// FIX(A): проставляем iss/aud/exp/iat, которые требует parseToken.
func NewVisitorToken(userID int, email string, ttl time.Duration) (string, error) {
	key, err := secret()
	if err != nil {
		return "", err
	}
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		User_id: userID,
		Email:   email,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Audience:  jwt.ClaimStrings{tokenAudience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	})
	return token.SignedString(key)
}

// NewEmailToken — токен подтверждения email (тот же iss/aud).
func NewEmailToken(email string, ttl time.Duration) (string, error) {
	key, err := secret()
	if err != nil {
		return "", err
	}
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Audience:  jwt.ClaimStrings{tokenAudience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	})
	return token.SignedString(key)
}

func parseToken(value string) (*Claims, error) {
	key, err := secret()
	if err != nil {
		return nil, err
	}
	cls := &Claims{}
	token, err := jwt.ParseWithClaims(value, cls,
		func(t *jwt.Token) (any, error) { return key, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithAudience(tokenAudience),
	)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("authtoken: токен недействителен")
	}
	return cls, nil
}

func TokenSearch(w http.ResponseWriter, r *http.Request) (*ListData, error) {
	c, err := r.Cookie("Period")
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			http.Redirect(w, r, "/creat-period", http.StatusSeeOther)
		} else {
			http.Error(w, "cookie error: "+err.Error(), http.StatusBadRequest)
		}
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(c.Value)
	if err != nil {
		http.Error(w, "bad Period cookie", http.StatusBadRequest)
		return nil, err
	}
	cls := &ListData{}
	if err := json.Unmarshal(data, cls); err != nil {
		http.Error(w, "bad Period cookie data", http.StatusBadRequest)
		return nil, err
	}
	return cls, nil
}

func RedirectToken(w http.ResponseWriter, r *http.Request) (*Claims, error) {
	c, err := r.Cookie("Visitor")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return nil, err
	}
	cls, err := parseToken(c.Value)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return nil, err
	}
	return cls, nil
}

func OnToken(w http.ResponseWriter, r *http.Request) (*Claims, error) {
	c, err := r.Cookie("Visitor")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return nil, err
	}
	cls, err := parseToken(c.Value)
	if err != nil {
		http.Error(w, "unauthorized: "+err.Error(), http.StatusUnauthorized)
		return nil, err
	}
	return cls, nil
}

func SqlToken(w http.ResponseWriter, r *http.Request) (*Claims, error) {
	c, err := r.Cookie("Visitor")
	if err != nil {
		http.Error(w, "unauthorized: no Visitor cookie", http.StatusUnauthorized)
		return nil, err
	}
	cls, err := parseToken(c.Value)
	if err != nil {
		http.Error(w, "unauthorized: "+err.Error(), http.StatusUnauthorized)
		return nil, err
	}
	return cls, nil
}

func ListToken(w http.ResponseWriter, r *http.Request) (*Claims, error) {
	c, err := r.Cookie("Visitor")
	if err != nil {
		return &Claims{}, nil
	}
	cls, perr := parseToken(c.Value)
	if perr != nil {
		return &Claims{}, perr
	}
	return cls, nil
}

func WhoisWho(w http.ResponseWriter, r *http.Request) *Claims {
	cls, err := ListToken(w, r)
	if err != nil || cls == nil {
		return &Claims{}
	}
	return cls
}

// BuildSend — токен подтверждения email (exp 60 минут).
func BuildSend(w http.ResponseWriter, email string) (string, error) {
	tokenstr, err := NewEmailToken(email, 60*time.Minute)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return "", err
	}
	return tokenstr, nil
}

func VerifySendToken(w http.ResponseWriter, veri string) (*Claims, error) {
	cls, err := parseToken(veri)
	if err != nil {
		http.Error(w, "bad verification token: "+err.Error(), http.StatusBadRequest)
		return nil, err
	}
	if cls.Email == "" {
		http.Error(w, "verification token has no email", http.StatusBadRequest)
		return nil, fmt.Errorf("authtoken: в токене нет email")
	}
	return cls, nil
}