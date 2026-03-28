package rediscache

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrLockNotAcquired indicates the distributed lock could not be obtained.
var ErrLockNotAcquired = errors.New("lock not acquired")

// UnlockFunc releases a previously acquired lock.
type UnlockFunc func() error

// DistributedLocker defines the interface for distributed locking.
type DistributedLocker interface {
	Acquire(ctx context.Context, key string, ttl time.Duration) (UnlockFunc, error)
}

// RedisLocker implements DistributedLocker using Redis SETNX.
type RedisLocker struct {
	client *redis.Client
}

// NewRedisLocker creates a new Redis-backed distributed locker.
func NewRedisLocker(client *redis.Client) *RedisLocker {
	return &RedisLocker{client: client}
}

// unlockScript atomically checks ownership and deletes the lock key.
var unlockScript = redis.NewScript(`
	if redis.call("GET", KEYS[1]) == ARGV[1] then
		return redis.call("DEL", KEYS[1])
	end
	return 0
`)

// Acquire attempts to obtain a distributed lock with the given TTL.
// Returns an UnlockFunc that must be called to release the lock.
func (l *RedisLocker) Acquire(ctx context.Context, key string, ttl time.Duration) (UnlockFunc, error) {
	token, err := randomToken()
	if err != nil {
		return nil, fmt.Errorf("generating lock token: %w", err)
	}

	lockKey := "lock:" + key

	ok, err := l.client.SetNX(ctx, lockKey, token, ttl).Result()
	if err != nil {
		return nil, fmt.Errorf("acquiring lock %q: %w", key, err)
	}
	if !ok {
		return nil, ErrLockNotAcquired
	}

	unlock := func() error {
		return unlockScript.Run(ctx, l.client, []string{lockKey}, token).Err()
	}

	return unlock, nil
}

func randomToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
