package redis_test

import (
	"testing"

	"github.com/nornia/go-admin-starter/server/internal/utility/redis"
)

func TestTokenKeys(t *testing.T) {
	if got := redis.TokenKey("abc"); got != "admin:token:access:abc" {
		t.Fatalf("TokenKey mismatch: %s", got)
	}
	if got := redis.UserTokensKey(42); got != "admin:user:tokens:42" {
		t.Fatalf("UserTokensKey mismatch: %s", got)
	}
}
