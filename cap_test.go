package gocap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	c := New()
	if c == nil {
		t.Fatal("New() returned nil")
	}
	if c.challengeCount != defaultChallengeCount {
		t.Errorf("Expected challengeCount %d, got %d", defaultChallengeCount, c.challengeCount)
	}
}

func TestCreateChallenge(t *testing.T) {
	c := New()
	ctx := context.Background()

	challenge, err := c.CreateChallenge(ctx)
	if err != nil {
		t.Fatalf("CreateChallenge failed: %v", err)
	}

	if challenge.Token == "" {
		t.Error("Challenge token is empty")
	}
	if challenge.Challenge.C != c.challengeCount {
		t.Errorf("Expected challenge count %d, got %d", c.challengeCount, challenge.Challenge.C)
	}
}

func TestValidateToken_InvalidFormat(t *testing.T) {
	c := New()
	ctx := context.Background()

	// 测试无效格式
	if c.ValidateToken(ctx, "invalid") {
		t.Error("Should reject invalid token format")
	}

	// 测试空字符串
	if c.ValidateToken(ctx, "") {
		t.Error("Should reject empty token")
	}
}

func TestLimiter(t *testing.T) {
	// 测试限流器启用
	c := New(WithLimiterParams(2, 5)) // 2 RPS, 5 burst
	if c.limiter[0] == nil {
		t.Error("Limiter should be enabled")
	}

	// 测试限流器禁用
	c2 := New(WithLimiterParams(0, 0))
	if c2.limiter[0] != nil {
		t.Error("Limiter should be disabled")
	}
}

func TestStorageMemory(t *testing.T) {
	s := NewMemoryStorage(3) //设置每 3 秒执行清理
	ctx := context.Background()
	exp := time.Now().Add(time.Duration(2) * time.Second).UnixMilli() //2 秒超时时间
	key := "tmp_cache_key"

	err := s.SetChallenge(ctx, key, exp)
	if err != nil {
		t.Fatalf("SetChallenge failed: %v", err)
	}

	time.Sleep(4 * time.Second) //延时 4 秒

	mts, exist := s.GetChallenge(ctx, key)
	t.Log("challenge cache data:", mts)
	if exist {
		t.Error("Challenge should have expired")
	}
}

func TestStorageRedis(t *testing.T) {
	s, err := NewRedisStorage(&RedisStorageConfig{
		RedisAddr: "192.168.0.96:6379",
	})
	if err != nil {
		t.Fatalf("NewRedisStorage failed: %v", err)
	}
	ctx := context.Background()
	exp := time.Now().Add(time.Duration(2) * time.Second).UnixMilli() //2 秒超时时间
	key := "tmp_cache_key"

	err = s.SetChallenge(ctx, key, exp)
	if err != nil {
		t.Fatalf("SetChallenge failed: %v", err)
	}

	time.Sleep(3 * time.Second) //延时 3 秒

	mts, exist := s.GetChallenge(ctx, key)
	t.Log("challenge cache data:", mts)
	if exist {
		t.Error("Challenge should have expired")
	}
}

func TestLimiterInHTTPHandler(t *testing.T) {
	c := New(WithLimiterParams(1, 1)) // 严格限流：1 RPS, 1 burst

	handler := c.HandleCreateChallenge()

	// 第一个请求应该成功
	req1 := httptest.NewRequest("POST", "/challenge", nil)
	w1 := httptest.NewRecorder()
	handler(w1, req1)

	if w1.Code != http.StatusOK {
		t.Errorf("First request should succeed, got %d", w1.Code)
	}

	// 立即发送第二个请求应该被限流
	req2 := httptest.NewRequest("POST", "/challenge", nil)
	w2 := httptest.NewRecorder()
	handler(w2, req2)

	if w2.Code != http.StatusTooManyRequests {
		t.Errorf("Second request should be rate limited, got %d", w2.Code)
	}
}

func TestWithChallenge_BoundaryValues(t *testing.T) {
	// 测试边界值
	c1 := New(WithChallenge(1001, 32, 4)) // 超出上限
	if c1.challengeCount != defaultChallengeCount {
		t.Error("Should use default when count exceeds limit")
	}

	c2 := New(WithChallenge(10, 31, 4)) // size 低于下限
	if c2.challengeSize != defaultChallengeSize {
		t.Error("Should use default when size below minimum")
	}
}

func BenchmarkCreateChallenge(b *testing.B) {
	c := New()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := c.CreateChallenge(ctx)
		if err != nil {
			b.Fatal(err)
		}
	}
}
