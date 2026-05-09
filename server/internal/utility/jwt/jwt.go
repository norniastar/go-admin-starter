package jwt

import (
	"errors"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	JTI         string
	UserID      uint64
	UUID        string
	AuthorityID uint64
	Username    string
}

type tokenClaims struct {
	UserID      uint64 `json:"userId"`
	UUID        string `json:"uuid"`
	AuthorityID uint64 `json:"authorityId"`
	Username    string `json:"username"`
	gojwt.RegisteredClaims
}

func Sign(claims Claims, secret string, ttl time.Duration) (string, Claims, error) {
	now := time.Now()
	if claims.JTI == "" {
		claims.JTI = uuid.NewString()
	}

	token := gojwt.NewWithClaims(gojwt.SigningMethodHS256, tokenClaims{
		UserID:      claims.UserID,
		UUID:        claims.UUID,
		AuthorityID: claims.AuthorityID,
		Username:    claims.Username,
		RegisteredClaims: gojwt.RegisteredClaims{
			ID:        claims.JTI,
			IssuedAt:  gojwt.NewNumericDate(now),
			ExpiresAt: gojwt.NewNumericDate(now.Add(ttl)),
		},
	})

	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", Claims{}, err
	}
	return signed, claims, nil
}

func Parse(token string, secret string) (Claims, error) {
	parsed, err := gojwt.ParseWithClaims(token, &tokenClaims{}, func(token *gojwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*gojwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return Claims{}, err
	}

	claims, ok := parsed.Claims.(*tokenClaims)
	if !ok || !parsed.Valid {
		return Claims{}, errors.New("invalid token")
	}

	return Claims{
		JTI:         claims.ID,
		UserID:      claims.UserID,
		UUID:        claims.UUID,
		AuthorityID: claims.AuthorityID,
		Username:    claims.Username,
	}, nil
}
