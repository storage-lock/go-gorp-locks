package gorp_locks

import (
	"context"
	"database/sql"
	"fmt"
	sqldb_storage "github.com/storage-lock/go-sqldb-storage"
	storage_lock "github.com/storage-lock/go-storage-lock"
	storage_lock_factory "github.com/storage-lock/go-storage-lock-factory"
	"gopkg.in/gorp.v1"
)

// 用于管理工厂的工厂，主要是为了能够同时支持多个实例
var gorpStorageLockFactoryBeanFactory *storage_lock_factory.StorageLockFactoryBeanFactory[*gorp.DbMap, *sql.DB] = storage_lock_factory.NewStorageLockFactoryBeanFactory[*gorp.DbMap, *sql.DB]()

// newGorpLockFactory 指向 NewGorpLockFactory，包级变量以便单测注入构造失败，
// 覆盖 GetOrInit initFunc 的错误分支。
var newGorpLockFactory = NewGorpLockFactory

// newGorpLockFactoryWithOptions 同上，供带 Storage 可选参数的入口注入桩。
var newGorpLockFactoryWithOptions = NewGorpLockFactoryWithOptions

// NewGorpLock
// @Description: 基于gorp创建一把分布式锁
// @param ctx
// @param dbMap gorp的map，用于进行各种gorp的操作，锁操作需要用到这些api
// @param lockId 要创建的锁的ID，ID相同即被认为是同一把锁，同一把锁会互相排斥
// @return *storage_lock.StorageLock
// @return error
func NewGorpLock(ctx context.Context, dbMap *gorp.DbMap, lockId string) (*storage_lock.StorageLock, error) {
	factory, err := GetGorpLockFactory(ctx, dbMap)
	if err != nil {
		return nil, err
	}
	return factory.CreateLock(lockId)
}

// NewGorpLockWithOptions
// @Description:
// @param ctx
// @param dbMap
// @param options
// @return *storage_lock.StorageLock
// @return error
func NewGorpLockWithOptions(ctx context.Context, dbMap *gorp.DbMap, options *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	factory, err := GetGorpLockFactory(ctx, dbMap)
	if err != nil {
		return nil, err
	}
	return factory.CreateLockWithOptions(options)
}

// GetGorpLockFactory
// @Description: 从gorp创建一个锁工厂，后续可以拿着这个锁工厂再创建
// @param ctx 超时控制之类的
// @param dbMap gorp对应的dbMap
// @return *storage_lock_factory.StorageLockFactory[*sql.DB]
// @return error
func GetGorpLockFactory(ctx context.Context, dbMap *gorp.DbMap) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
	return GetGorpLockFactoryWithOptions(ctx, dbMap, nil)
}

// GetGorpLockFactoryWithOptions 与 GetGorpLockFactory 相同，额外透传底层 Storage
// 的可选参数（如 TimeProvider）。
//
// 注意：工厂按 dbMap 单例缓存，第一次初始化后 storageOptions 不再生效；
// 想换时间源需要先 Shutdown 掉已缓存的工厂（或用 NewGorpLockFactoryWithOptions
// 自行管理工厂生命周期）。
func GetGorpLockFactoryWithOptions(ctx context.Context, dbMap *gorp.DbMap, storageOptions *sqldb_storage.SqlDbStorageOptions) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
	if dbMap == nil || dbMap.Db == nil {
		return nil, fmt.Errorf("dbMap can not nil")
	}
	return gorpStorageLockFactoryBeanFactory.GetOrInit(ctx, dbMap, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
		lockFactory, err := newGorpLockFactoryWithOptions(ctx, dbMap, storageOptions)
		if err != nil {
			return nil, err
		}
		return lockFactory.StorageLockFactory, nil
	})
}

// NewGorpLockWithStorageOptions 创建一把锁，并指定底层 Storage 的可选参数。
func NewGorpLockWithStorageOptions(ctx context.Context, dbMap *gorp.DbMap, lockId string, storageOptions *sqldb_storage.SqlDbStorageOptions, lockOptions *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	factory, err := NewGorpLockFactoryWithOptions(ctx, dbMap, storageOptions)
	if err != nil {
		return nil, err
	}
	if lockOptions == nil {
		return factory.CreateLock(lockId)
	}
	if lockOptions.LockId == "" {
		lockOptions.LockId = lockId
	}
	return factory.CreateLockWithOptions(lockOptions)
}
