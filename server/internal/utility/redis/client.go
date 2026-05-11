package redis

import (
	"context"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
	goredis "github.com/redis/go-redis/v9"
)

var (
	clientMu sync.Mutex
	client   *goredis.Client
)

func Client(ctx context.Context) *goredis.Client {
	clientMu.Lock()
	defer clientMu.Unlock()

	if client != nil {
		return client
	}

	client = goredis.NewClient(&goredis.Options{
		Addr:     g.Cfg().MustGet(ctx, "redis.default.address", "127.0.0.1:6379").String(),
		Password: g.Cfg().MustGet(ctx, "redis.default.pass", "").String(),
		DB:       g.Cfg().MustGet(ctx, "redis.default.db", 0).Int(),
	})
	return client
}
