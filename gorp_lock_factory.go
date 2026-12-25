package gorp_locks

import (
	"context"
	"database/sql"
	"fmt"
	sqldb_storage "github.com/storage-lock/go-sqldb-storage"
	"github.com/storage-lock/go-storage"
	storage_lock_factory "github.com/storage-lock/go-storage-lock-factory"
	"gopkg.in/gorp.v1"
)

// GorpLockFactory gorp的锁工厂，可以创建好多锁啥的
type GorpLockFactory struct {
	dbMap *gorp.DbMap
	*storage_lock_factory.StorageLockFactory[*sql.DB]
}

// NewGorpLockFactory 从*gorp.DbMap中创建
func NewGorpLockFactory(dbMap *gorp.DbMap) (*GorpLockFactory, error) {
	return NewGorpLockFactoryWithOptions(context.Background(), dbMap, nil)
}

// NewGorpLockFactoryWithOptions 与 NewGorpLockFactory 相同，额外透传底层 Storage 的可选参数。
//
// T4 底座审查：old 实现只调 sqldb_storage.NewStorage(dbMap.Db)，没有任何参数入口，
// 调用方无法注入 TimeProvider（多机/容器时钟漂移、或需要统一时间口径时）。
// 另：旧实现未校验 dbMap == nil，nil 时会以 nil 为 key 进入 BeanFactory 并在取用时 panic。
func NewGorpLockFactoryWithOptions(ctx context.Context, dbMap *gorp.DbMap, storageOptions *sqldb_storage.SqlDbStorageOptions) (*GorpLockFactory, error) {
	if dbMap == nil || dbMap.Db == nil {
		return nil, fmt.Errorf("dbMap can not nil")
	}

	connectionManager := NewGorpConnectionManager(dbMap)

	gorpStorage, err := CreateStorageForGorpWithOptions(ctx, dbMap, storageOptions)
	if err != nil {
		return nil, err
	}

	factory := storage_lock_factory.NewStorageLockFactory[*sql.DB](gorpStorage, connectionManager)

	return &GorpLockFactory{
		dbMap:              dbMap,
		StorageLockFactory: factory,
	}, nil
}

// CreateStorageForGorp 尝试从gorp创建Storage
func CreateStorageForGorp(dbMap *gorp.DbMap) (storage.Storage, error) {
	return CreateStorageForGorpWithOptions(context.Background(), dbMap, nil)
}

// CreateStorageForGorpWithOptions 同 CreateStorageForGorp，可透传 Storage 可选参数。
func CreateStorageForGorpWithOptions(ctx context.Context, dbMap *gorp.DbMap, storageOptions *sqldb_storage.SqlDbStorageOptions) (storage.Storage, error) {
	if dbMap == nil || dbMap.Db == nil {
		return nil, fmt.Errorf("dbMap can not nil")
	}
	connectionManager := storage.NewFixedSqlDBConnectionManager(dbMap.Db)
	driverName, err := sqldb_storage.GetDriverNameForSqlDb(dbMap.Db)
	if err != nil {
		return nil, err
	}
	return sqldb_storage.NewStorageByDriverNameWithOptions(ctx, driverName, connectionManager, storageOptions)
}
