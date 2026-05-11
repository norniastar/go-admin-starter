package redis

import "context"

func ClearUserTokens(ctx context.Context, userID uint64) error {
	redisClient := Client(ctx)
	setKey := UserTokensKey(userID)

	jtis, err := redisClient.SMembers(ctx, setKey).Result()
	if err != nil {
		return err
	}
	if len(jtis) > 0 {
		keys := make([]string, 0, len(jtis)+1)
		for _, jti := range jtis {
			keys = append(keys, TokenKey(jti))
		}
		keys = append(keys, setKey)
		return redisClient.Del(ctx, keys...).Err()
	}
	return redisClient.Del(ctx, setKey).Err()
}
