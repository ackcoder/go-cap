package gocap

import (
	"context"
)

type Storage interface {
	// SetChallenge 设置质询令牌
	//   - {token} 质询令牌
	//   - {expiresMTs} 过期时刻,毫秒级时间戳
	SetChallenge(ctx context.Context, token string, expiresMTs int64) error
	// GetChallenge 获取质询令牌过期时间
	//   - {token} 质询令牌
	//   - {isGetDel} 是否获取后删除. 可选
	//
	// @return {mts} 毫秒级时间戳
	// @return {exists} 是否存在
	GetChallenge(ctx context.Context, token string, isGetDel ...bool) (mts int64, exists bool)

	// SetToken 设置验证令牌
	//   - {key} 验证令牌Key
	//   - {expiresMTs} 过期时刻,毫秒级时间戳
	SetToken(ctx context.Context, key string, expiresMTs int64) error
	// GetToken 获取验证令牌过期时间
	//   - {key} 验证令牌Key
	//   - {isGetDel} 是否获取后删除. 可选
	//
	// @return {mts} 毫秒级时间戳
	// @return {exists} 是否存在
	GetToken(ctx context.Context, key string, isGetDel ...bool) (mts int64, exists bool)

	// Cleanup 清理过期数据
	Cleanup() error
}
