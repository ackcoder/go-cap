package gocap

import (
	"context"
	"sync"
	"time"
)

var _ Storage = (*MemoryStorage)(nil)

// 内存存储实现 (gocap.New 时的默认选项)
type MemoryStorage struct {
	challengesMap sync.Map //质询查找表; key:token(质询令牌), value:timestamp(毫秒过期时间戳)
	tokensMap     sync.Map //令牌查找表; key:`id:hash`(验证令牌key), value:timestamp(毫秒过期时间戳)
}

// 创建内存存储实例
//   - {cleanup} 自动清理过期数据的定时间隔, 单位秒, 默认每 5 分钟
func NewMemoryStorage(cleanup ...int64) *MemoryStorage {
	var interval = time.Minute * 5
	if len(cleanup) > 0 && cleanup[0] > 0 {
		interval = time.Duration(cleanup[0]) * time.Second
	}

	s := &MemoryStorage{}
	// 启动定期清理
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for range ticker.C {
			s.Cleanup()
		}
	}()

	return s
}

func (ms *MemoryStorage) SetChallenge(ctx context.Context, token string, expiresMTs int64) error {
	ms.challengesMap.Store(token, expiresMTs)
	return nil
}

func (ms *MemoryStorage) GetChallenge(ctx context.Context, token string, isGetDel ...bool) (mts int64, exists bool) {
	var tsVar interface{}
	if len(isGetDel) > 0 && isGetDel[0] {
		tsVar, exists = ms.challengesMap.LoadAndDelete(token)
	} else {
		tsVar, exists = ms.challengesMap.Load(token)
	}
	if exists {
		mts = tsVar.(int64)
	}
	return
}

func (ms *MemoryStorage) SetToken(ctx context.Context, key string, expiresMTs int64) error {
	ms.tokensMap.Store(key, expiresMTs)
	return nil
}

func (ms *MemoryStorage) GetToken(ctx context.Context, key string, isGetDel ...bool) (mts int64, exists bool) {
	var tsVar interface{}
	if len(isGetDel) > 0 && isGetDel[0] {
		tsVar, exists = ms.tokensMap.LoadAndDelete(key)
	} else {
		tsVar, exists = ms.tokensMap.Load(key)
	}
	if exists {
		mts = tsVar.(int64)
	}
	return
}

func (ms *MemoryStorage) Cleanup() error {
	now := time.Now().UnixMilli()

	var expiredChallenges []interface{}
	ms.challengesMap.Range(func(key, value any) bool {
		if value.(int64) < now {
			expiredChallenges = append(expiredChallenges, key)
		}
		return true
	})
	for _, tk := range expiredChallenges {
		ms.challengesMap.Delete(tk)
	}

	var expiredTokens []interface{}
	ms.tokensMap.Range(func(key, value any) bool {
		if value.(int64) < now {
			expiredTokens = append(expiredTokens, key)
		}
		return true
	})
	for _, key := range expiredTokens {
		ms.tokensMap.Delete(key)
	}

	return nil
}
