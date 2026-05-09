package redis

import (
	"strconv"

	"github.com/nornia/go-admin-starter/server/internal/consts"
)

func TokenKey(jti string) string {
	return consts.RedisTokenPrefix + jti
}

func UserTokensKey(userID uint64) string {
	return consts.RedisUserTokensPrefix + strconv.FormatUint(userID, 10)
}
