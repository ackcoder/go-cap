package gocap

import "time"

type CapOption func(c *Cap)

// 配置自定义存储
func WithStorage(storage Storage) CapOption {
	return func(c *Cap) {
		c.storage = storage
	}
}

// 配置质询数量/大小/难度
//   - {count} 生成组数量. 默认50
//   - {size} 每组大小. 默认32
//   - {difficulty} 难度级别. 默认4
//
// 注:
//  1.质询数量过大会占用内存磁盘空间并拖慢系统响应, 理论上限 2^31-1 或 2^63-1, 这里取上限 1_000
//  2.质询大小会影响连续内存的分配与通信开销, 理论上限约 2^64 (SHA-256输入上限), 这里取上限 128 (<1KB)
//  3.质询难度上限受制于目标哈希空间、数值表示范围等, 这里取上限 16
func WithChallenge(count, size, difficulty int) CapOption {
	return func(c *Cap) {
		if count > 0 && count < 1_000 {
			c.challengeCount = count
		}
		if size >= 32 && size <= 128 {
			c.challengeSize = size
		}
		if difficulty > 0 && difficulty <= 16 {
			c.challengeDifficulty = difficulty
		}
	}
}

// 配置质询(令牌)过期时间
//   - {expires} 过期时间/秒. 默认600秒(10分钟)
func WithChallengeExpires(expires int) CapOption {
	return func(c *Cap) {
		if expires > 0 {
			c.challengeExpires = time.Duration(expires) * time.Second
		}
	}
}

// 配置验证令牌过期时间
//   - {expires} 过期时间/秒. 默认1200秒(20分钟)
func WithTokenExpires(expires int) CapOption {
	return func(c *Cap) {
		if expires > 0 {
			c.tokenExpires = time.Duration(expires) * time.Second
		}
	}
}

// 配置验证令牌检查参数
//   - {isOnce} 是否一次性验证. 默认true
func WithTokenVerifyOnce(isOnce bool) CapOption {
	return func(c *Cap) {
		c.tokenVerifyOnce = isOnce
	}
}

// 配置限流器参数 (调用 Handlexxx 方法时生效)
//   - {rps} 每秒通过数. 默认10次/秒.
//   - {burst} 最大突发容量. 默认50次.
//
// 注: rps 和 burst 都必须 > 0 才会启用限流. burst 建议设置为 rps 的 2-10 倍, 以处理突发请求
func WithLimiterParams(rps, burst int) CapOption {
	return func(c *Cap) {
		if rps < 0 || burst < 0 {
			return // 负数无效
		}
		if rps > 10000 || burst > 50000 {
			return // 防止设置过大的值
		}
		c.limiterRPS = rps
		c.limiterBurst = burst
	}
}
