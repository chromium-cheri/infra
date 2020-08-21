package gitiles

import (
	"context"

	"golang.org/x/time/rate"
)

var limiterKey = "gitiles.limiter"

// 3 QPS
var defaultLimiter = rate.NewLimiter(3, 3)

// GetLimiter returns limiter associated with context. If not defined, it
// returns default limiter.
func GetLimiter(ctx context.Context) *rate.Limiter {
	if v := ctx.Value(&limiterKey); v != nil {
		if l, ok := v.(*rate.Limiter); ok {
			return l
		}
	}
	return defaultLimiter
}

// SetLimiter allows associating limiter with context, useful for unit testing.
func SetLimiter(ctx context.Context, limiter *rate.Limiter) context.Context {
	return context.WithValue(ctx, &limiterKey, limiter)
}
