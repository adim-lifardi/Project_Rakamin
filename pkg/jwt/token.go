package jwtpkg

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UID   uint   `json:"uid"`
	Adm   bool   `json:"adm"`
	Email string `json:"em"`
	jwt.RegisteredClaims
}

func IssueToken(secret string, uid uint, adm bool, email string, ttl time.Duration) (string, error) {
	claims := &Claims{
		UID:   uid,
		Adm:   adm,
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(secret))
}

func ParseToken(secret, tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, err
	}
	return token.Claims.(*Claims), nil
}
