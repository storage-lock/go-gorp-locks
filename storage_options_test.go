package gorp_locks

import (
	"context"
	"testing"
	"time"

	sqldb_storage "github.com/storage-lock/go-sqldb-storage"
	"github.com/stretchr/testify/assert"
)

type t4CountingTimeProvider struct {
	value time.Time
	calls int
}

func (x *t4CountingTimeProvider) GetTime(ctx context.Context) (time.Time, error) {
	x.calls++
	return x.value, nil
}

// T4：gorp 封装此前只能走 sqldb_storage.NewStorage(dbMap.Db)，没有参数入口，
// TimeProvider 无法注入，Sweep/SweepStale（storage.GetTime）只能用数据库时钟。
func TestGorpLockFactoryWithOptions_StorageTimeProvider(t *testing.T) {
	ctx := context.Background()
	injected := time.Date(2026, 12, 25, 13, 0, 0, 123456789, time.UTC)
	provider := &t4CountingTimeProvider{value: injected}

	factory, err := NewGorpLockFactoryWithOptions(ctx, testGorpDbMap(t),
		sqldb_storage.NewSqlDbStorageOptions().SetTimeProvider(provider))
	assert.NoError(t, err)
	assert.NotNil(t, factory)
	defer func() { assert.NoError(t, factory.Shutdown(ctx)) }()

	got, err := factory.Storage.GetTime(ctx)
	assert.NoError(t, err)
	assert.Equal(t, injected, got, "TimeProvider 没有落到 Storage 层")
	assert.Equal(t, 1, provider.calls)

	// 旧入口不受影响
	oldFactory, err := NewGorpLockFactory(testGorpDbMap(t))
	assert.NoError(t, err)
	gotDefault, err := oldFactory.Storage.GetTime(ctx)
	assert.NoError(t, err)
	assert.NotEqual(t, injected, gotDefault)
}

func TestNewGorpLockWithStorageOptions_EndToEnd(t *testing.T) {
	ctx := context.Background()
	injected := time.Date(2026, 12, 25, 13, 30, 0, 0, time.UTC)
	provider := &t4CountingTimeProvider{value: injected}

	lock, err := NewGorpLockWithStorageOptions(ctx, testGorpDbMap(t), "t4-gorp-storage-options",
		sqldb_storage.NewSqlDbStorageOptions().SetTimeProvider(provider), nil)
	assert.NoError(t, err)
	assert.NotNil(t, lock)
	assert.NoError(t, lock.Lock(ctx, "owner-1"))
	assert.NoError(t, lock.UnLock(ctx, "owner-1"))
}
