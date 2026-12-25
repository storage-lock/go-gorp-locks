package gorp_locks

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGorpStorageLockFactoryBeanFactory_InitiallyInitialized(t *testing.T) {
	assert.NotNil(t, gorpStorageLockFactoryBeanFactory)
}

// T4 行为变更：nil dbMap 由"panic"改为显式 error。
//
// 旧实现让 nil 直接进入 BeanFactory 当 key，取用时才 panic（对方完全无法处理）。
// 现在是入口即校验，返回可处理的错误。
func TestNewGorpLock_NilDbMap(t *testing.T) {
	_, err := NewGorpLock(context.Background(), nil, "test-lock")
	assert.Error(t, err)
}

func TestNewGorpLockWithOptions_NilDbMap(t *testing.T) {
	_, err := NewGorpLockWithOptions(context.Background(), nil, nil)
	assert.Error(t, err)
}

func TestGetGorpLockFactory_NilDbMap(t *testing.T) {
	_, err := GetGorpLockFactory(context.Background(), nil)
	assert.Error(t, err)
}
