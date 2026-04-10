package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Simple in-memory token bucket rate limiter
type visitor struct {
	lastSeen time.Time
	tokens   float64
	mu       sync.Mutex
}

var (
	visitors = make(map[string]*visitor)
	mu       sync.RWMutex
)

const (
	rate    = 500  // tokens per second (increased for production)
	burst   = 1000 // max bucket size (increased for initial burst)
	cleanup = 5 * time.Minute
)

func init() {
	go cleanupVisitors()
}

func cleanupVisitors() {
	for {
		time.Sleep(cleanup)
		mu.Lock()
		for ip, v := range visitors {
			if time.Since(v.lastSeen) > cleanup {
				delete(visitors, ip)
			}
		}
		mu.Unlock()
	}
}

func getVisitor(ip string) *visitor {
	mu.Lock()
	v, exists := visitors[ip]
	if !exists {
		v = &visitor{tokens: burst, lastSeen: time.Now()}
		visitors[ip] = v
	}
	v.lastSeen = time.Now()
	mu.Unlock()
	return v
}

func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		v := getVisitor(ip)

		v.mu.Lock()
		elapsed := time.Since(v.lastSeen).Seconds()
		v.tokens += elapsed * rate
		if v.tokens > burst {
			v.tokens = burst
		}

		// Set rate limit headers
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%.0f", burst))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%.0f", v.tokens-1))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Second).Unix()))

		if v.tokens < 1 {
			v.mu.Unlock()
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "Rate limit exceeded. Please try again later.",
				"retry_after": 1,
			})
			c.Abort()
			return
		}
		v.tokens--
		v.mu.Unlock()

		c.Next()
	}
}
