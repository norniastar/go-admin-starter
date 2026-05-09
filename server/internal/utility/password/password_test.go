package password_test

import (
	"testing"

	"github.com/nornia/go-admin-starter/server/internal/utility/password"
)

func TestHashAndCompare(t *testing.T) {
	hash, err := password.Hash("123456")
	if err != nil {
		t.Fatalf("Hash returned error: %v", err)
	}
	if hash == "123456" {
		t.Fatal("Hash returned the raw password")
	}
	if !password.Compare("123456", hash) {
		t.Fatal("Compare should accept the correct password")
	}
	if password.Compare("wrong", hash) {
		t.Fatal("Compare should reject an incorrect password")
	}
}
