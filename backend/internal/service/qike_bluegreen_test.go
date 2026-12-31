//go:build unit

package service

import (
	"context"
	"testing"
)

type qikeSlotProbe struct {
	ConcurrencyCache
	calls int
}

func (p *qikeSlotProbe) CleanupStaleProcessSlots(context.Context, string) error {
	p.calls++
	return nil
}

func TestQikeBlueGreen(t *testing.T) {
	t.Setenv(SkipStartupSlotCleanupEnv, "0")
	for _, role := range []string{"bridge", "primary", ""} {
		t.Setenv("QIKE_BLUEGREEN_ROLE", role)
		cache := &qikeSlotProbe{}
		ProvideConcurrencyService(cache, nil, nil)
		if (cache.calls > 0) != (role == "") || qikeBridge() != (role == "bridge") {
			t.Fatalf("role %q: unsafe scheduling or Redis startup cleanup", role)
		}
	}
	t.Setenv("QIKE_BLUEGREEN_ROLE", "")
	t.Setenv(SkipStartupSlotCleanupEnv, "1")
	cache := &qikeSlotProbe{}
	ProvideConcurrencyService(cache, nil, nil)
	if cache.calls != 0 {
		t.Fatal("upstream graceful startup guard was ignored")
	}
}
