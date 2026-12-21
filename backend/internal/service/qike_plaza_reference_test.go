//go:build unit

package service

import (
	"context"
	"reflect"
	"testing"
)

func TestQikePlazaReference(t *testing.T) {
	for _, tc := range []struct {
		name  string
		rates [2][5]float64
	}{
		{"gpt-5.6-sol", [2][5]float64{{5, 30, .50, 6.25, 12.5}, {10, 45, 1, 12.5, 25}}},
		{"gpt-6.3-astra", [2][5]float64{{8, 40, .40, 10, 20}, {16, 60, .80, 20, 40}}},
	} {
		p := qikePlazaReference(tc.name)
		if p == nil || len(p.Intervals) != 2 || p.Intervals[0].MinTokens != 0 || p.Intervals[0].MaxTokens == nil || *p.Intervals[0].MaxTokens != 272000 || p.Intervals[1].MinTokens != 272000 || p.Intervals[1].MaxTokens != nil {
			t.Fatalf("%s: invalid tier bounds", tc.name)
		}
		for i, tier := range p.Intervals {
			for j, v := range []*float64{tier.InputPrice, tier.OutputPrice, tier.CacheReadPrice, tier.CacheWritePrice, tier.CacheWrite12hPrice} {
				if v == nil || *v != tc.rates[i][j]/1e6 {
					t.Errorf("%s: tier %d field %d", tc.name, i, j)
				}
			}
			if tier.CacheWrite1hPrice != nil {
				t.Error("unexpected 1h rate")
			}
		}
		for j, v := range []*float64{p.InputPrice, p.OutputPrice, p.CacheReadPrice, p.CacheWritePrice, p.CacheWrite12hPrice} {
			if v == nil || *v != tc.rates[0][j]/1e6 {
				t.Errorf("%s: base field %d", tc.name, j)
			}
		}
	}
	if !reflect.DeepEqual(qikePlazaReference("gpt-5.6"), qikePlazaReference("gpt-5.6-sol")) {
		t.Error("alias mismatch")
	}
	for _, name := range []string{"gpt-5.6-luna", "gpt-5.6-terra", "gpt-6.2-astra", "gpt-6.3-astra-other", ""} {
		if qikePlazaReference(name) != nil {
			t.Errorf("unrelated price overwritten for %q", name)
		}
	}
}

func TestQikePlazaReferenceSeparateFromPaid(t *testing.T) {
	// Deliberately use a different paid price so a leak is visible.
	paid := 7e-6
	rates := []float64{0.01, 0.1, 0.15, 0.4, 0.8}
	models := []string{"gpt-5.6", "gpt-5.6-sol", "gpt-6.3-astra"}
	ch := Channel{ID: 1, Name: "ch", Status: StatusActive, ModelPricing: []ChannelModelPricing{
		{Platform: PlatformOpenAI, Models: models, BillingMode: BillingModeToken, InputPrice: &paid},
	}}
	var groups []Group
	platforms := map[int64]string{}
	for i, r := range rates {
		id := int64(i + 1)
		ch.GroupIDs = append(ch.GroupIDs, id)
		platforms[id] = PlatformOpenAI
		groups = append(groups, Group{ID: id, Name: "group", Platform: PlatformOpenAI, RateMultiplier: r, LongContextPricingEnabled: i != 1})
	}
	svc := newPlazaServiceWithBilling([]Channel{ch}, groups, platforms, newStubPricingServiceFromMap(map[string]*LiteLLMModelPricing{}))
	out, err := svc.ListGroups(context.Background())
	if err != nil || len(out) != len(groups) {
		t.Fatalf("unexpected groups: %d, %v", len(out), err)
	}
	for _, g := range out {
		if g.RateMultiplier != rates[g.ID-1] || len(g.Models) != len(models) {
			t.Fatalf("group changed: %d", g.ID)
		}
		for _, m := range g.Models {
			if m.Pricing == nil || m.Pricing.InputPrice == nil || *m.Pricing.InputPrice != 7e-6 {
				t.Fatalf("paid price changed for %s", m.Name)
			}
			if !reflect.DeepEqual(m.OfficialPricing, qikePlazaReference(m.Name)) || m.OfficialPricing == nil {
				t.Fatalf("missing or scaled reference price for %s", m.Name)
			}
		}
	}
}
