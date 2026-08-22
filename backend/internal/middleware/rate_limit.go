package middleware

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type localCounter struct {
	count   int64
	expires time.Time
}

type RateLimiter struct {
	redis  *redis.Client
	limit  int64
	window time.Duration
	prefix string
	mu     sync.Mutex
	local  map[string]localCounter
}

func NewRateLimiter(client *redis.Client, limit int64, window time.Duration) *RateLimiter {
	return NewNamedRateLimiter(client, "global", limit, window)
}

func NewNamedRateLimiter(client *redis.Client, prefix string, limit int64, window time.Duration) *RateLimiter {
	return &RateLimiter{redis: client, prefix: prefix, limit: limit, window: window, local: make(map[string]localCounter)}
}

func (l *RateLimiter) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "rate:" + l.prefix + ":" + c.ClientIP()
		count, ttl, err := l.redisCount(c.Request.Context(), key)
		if err != nil {
			count, ttl = l.localCount(fallbackClientKey(l.prefix, c.ClientIP()))
		}
		remaining := l.limit - count
		if remaining < 0 {
			remaining = 0
		}
		c.Header("X-RateLimit-Limit", fmt.Sprint(l.limit))
		c.Header("X-RateLimit-Remaining", fmt.Sprint(remaining))
		c.Header("X-RateLimit-Reset", fmt.Sprint(int(ttl.Seconds())))
		if count > l.limit {
			c.Header("Retry-After", fmt.Sprint(max(1, int(ttl.Seconds()))))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": gin.H{"code": "RATE_LIMITED", "message": "请求过于频繁，请稍后再试"}, "requestId": c.GetString("requestId")})
			return
		}
		c.Next()
	}
}

func (l *RateLimiter) redisCount(ctx context.Context, key string) (int64, time.Duration, error) {
	pipe := l.redis.TxPipeline()
	countCmd := pipe.Incr(ctx, key)
	pipe.ExpireNX(ctx, key, l.window)
	ttlCmd := pipe.TTL(ctx, key)
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, 0, err
	}
	return countCmd.Val(), ttlCmd.Val(), nil
}

func (l *RateLimiter) localCount(key string) (int64, time.Duration) {
	now := time.Now()
	value := l.local[key]
	if value.expires.IsZero() {
		value = l.newLocalCounter(now)
	}
	if l.localCounterExpired(value, now) {
		value = l.newLocalCounter(now)
	}
	l.incrementLocalCounter(key, value)
	value = l.local[key]
	return value.count, time.Until(value.expires)
}

func (l *RateLimiter) newLocalCounter(now time.Time) localCounter {
	return localCounter{expires: now.Add(-l.window)}
}

func (l *RateLimiter) localCounterExpired(value localCounter, now time.Time) bool {
	return value.expires.Before(now)
}

func (l *RateLimiter) incrementLocalCounter(_ string, value localCounter) {
	value.count++
}
