//go:build unit

package handler

import (
	"context"
	"testing"
	"time"
)

func TestQike503Backoff(t *testing.T) {
	ctx := context.Background()
	var p qikeOverloadPacer
	for i, ms := range []int{0, 125, 250, 500, 0, 0} {
		min := time.Duration(ms) * time.Millisecond
		if d := p.delay(ctx, 503, true); d < min || d > 2*min {
			t.Fatalf("switch %d: %v", i+1, d)
		}
	}
	for _, c := range []struct {
		status   int
		capacity bool
	}{{429, true}, {503, false}, {502, true}, {529, true}} {
		if p.delay(ctx, c.status, c.capacity) != 0 || p.delay(ctx, 503, true) != 0 {
			t.Fatal("wrong gate or streak reset")
		}
		for range 3 {
			p.delay(ctx, 503, true)
		}
	}
	if p.spent > 1750*time.Millisecond {
		t.Fatal("request budget exceeded")
	}
	p = qikeOverloadPacer{consecutive: 1}
	short, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	if p.delay(short, 503, true) != 0 || p.spent != 0 {
		t.Fatal("deadline not respected")
	}
	cancel()
	if qikeWaitForSwitch(short, time.Second) || p.delay(short, 503, true) != 0 {
		t.Fatal("cancel not respected")
	}
	if !qikeWaitForSwitch(ctx, 0) || !qikeWaitForSwitch(ctx, time.Millisecond) {
		t.Fatal("unexpected cancellation")
	}
}
