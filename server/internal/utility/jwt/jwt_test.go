package jwt_test

import (
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/nornia/go-admin-starter/server/internal/utility/jwt"
)

func TestSignAndParse(t *testing.T) {
	secret := "test-secret"
	token, claims, err := jwt.Sign(jwt.Claims{
		UserID:      1,
		UUID:        "00000000-0000-0000-0000-000000000001",
		AuthorityID: 888,
		Username:    "admin",
	}, secret, time.Hour)
	if err != nil {
		t.Fatalf("Sign returned error: %v", err)
	}
	if token == "" {
		t.Fatal("Sign returned empty token")
	}
	if claims.JTI == "" {
		t.Fatal("Sign should fill jti")
	}

	parsed, err := jwt.Parse(token, secret)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if parsed.JTI != claims.JTI || parsed.UserID != 1 || parsed.UUID == "" || parsed.AuthorityID != 888 || parsed.Username != "admin" {
		t.Fatalf("parsed claims mismatch: %#v", parsed)
	}

	raw, _, err := gojwt.NewParser().ParseUnverified(token, gojwt.MapClaims{})
	if err != nil {
		t.Fatalf("ParseUnverified returned error: %v", err)
	}
	mapClaims := raw.Claims.(gojwt.MapClaims)
	for _, key := range []string{"jti", "userId", "uuid", "authorityId", "username", "exp", "iat"} {
		if _, ok := mapClaims[key]; !ok {
			t.Fatalf("token missing claim %q", key)
		}
	}
}

func TestParseExpiredToken(t *testing.T) {
	token, _, err := jwt.Sign(jwt.Claims{
		UserID:      1,
		UUID:        "00000000-0000-0000-0000-000000000001",
		AuthorityID: 888,
		Username:    "admin",
	}, "test-secret", -time.Second)
	if err != nil {
		t.Fatalf("Sign returned error: %v", err)
	}

	if _, err := jwt.Parse(token, "test-secret"); err == nil {
		t.Fatal("Parse should reject expired token")
	}
}
