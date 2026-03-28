package decision

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestRedis(t *testing.T) *redis.Client {
	t.Helper()
	mr := miniredis.RunT(t)
	return redis.NewClient(&redis.Options{Addr: mr.Addr()})
}

func TestMonetizationService_GetAllocation_NoData(t *testing.T) {
	rdb := newTestRedis(t)
	svc := NewMonetizationService(rdb, 10)
	bankID := uuid.New()

	alloc, err := svc.GetAllocation(context.Background(), bankID, "Empty Bank")
	require.NoError(t, err)
	assert.Equal(t, 0, alloc.Used)
	assert.Equal(t, 10, alloc.Remaining)
	assert.Equal(t, "Empty Bank", alloc.BankName)
}

func TestMonetizationService_RecordUsage(t *testing.T) {
	rdb := newTestRedis(t)
	svc := NewMonetizationService(rdb, 10)
	bankID := uuid.New()
	ctx := context.Background()

	// Record 3 usages.
	for i := 0; i < 3; i++ {
		require.NoError(t, svc.RecordUsage(ctx, bankID))
	}

	alloc, err := svc.GetAllocation(ctx, bankID, "Test Bank")
	require.NoError(t, err)
	assert.Equal(t, 3, alloc.Used)
	assert.Equal(t, 7, alloc.Remaining)
	assert.Equal(t, 10, alloc.Capacity)
}
