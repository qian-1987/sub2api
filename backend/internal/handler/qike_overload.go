package handler

import (
	"context"
	"math/rand/v2"
	"net/http"
	"time"
)

// Per request. Pace only existing cross-account switches, after releasing
// the account slot. Same-account Retry-After policy stays with the caller.
type qikeOverloadPacer struct {
	consecutive int
	spent       time.Duration
}

func (p *qikeOverloadPacer) delay(ctx context.Context, status int, capacity bool) time.Duration {
	if status != http.StatusServiceUnavailable || !capacity {
		p.consecutive = 0
		return 0
	}
	p.consecutive++
	if p.consecutive < 2 || p.consecutive > 4 || ctx.Err() != nil {
		return 0
	}
	floor := (125 * time.Millisecond) << (p.consecutive - 2)
	d := floor + time.Duration(rand.Int64N(int64(floor)))
	if p.spent+d > 1750*time.Millisecond {
		return 0
	}
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= d+2*time.Second {
		return 0
	}
	p.spent += d
	return d
}

func qikeWaitForSwitch(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return true
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return ctx.Err() == nil
	}
}
