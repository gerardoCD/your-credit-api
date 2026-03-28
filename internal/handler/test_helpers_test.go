package handler

import (
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestRedisClient() *redis.Client {
	mr, _ := miniredis.Run()
	return redis.NewClient(&redis.Options{Addr: mr.Addr()})
}
