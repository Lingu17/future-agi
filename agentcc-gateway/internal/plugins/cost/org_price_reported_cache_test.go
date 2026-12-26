package cost

import (
	"context"
	"testing"

	"github.com/futureagi/agentcc-gateway/internal/modeldb"
	"github.com/futureagi/agentcc-gateway/internal/tenant"
)

// The org's own price is the same whether or not the vendor also states a cost.
func TestReportedCost_OrgPriceStillDiscountsCachedTokens(t *testing.T) {
	db := modeldb.New(map[string]*modeldb.ModelInfo{"openrouter/openai/gpt-x": {
		ID: "openrouter/openai/gpt-x", Provider: "openrouter", Mode: modeldb.ModeChat,
		Pricing: modeldb.PricingInfo{InputPerToken: 3e-6, OutputPerToken: 15e-6, CachedInputPerToken: 3e-7},
	}}, nil)
	store := tenant.NewStore()
	store.Set("org-1", &tenant.OrgConfig{CostTracking: &tenant.CostTrackingConfig{Enabled: true,
		CustomPricing: map[string]*tenant.CustomPricing{"openai/gpt-x": {InputPerMTok: 10, OutputPerMTok: 20}}}})
	const usage = `"prompt_tokens":1000,"completion_tokens":0,"prompt_tokens_details":{"cached_tokens":800}`
	for name, body := range map[string]string{
		"no stated cost": `{` + usage + `}`,
		"a stated cost":  `{` + usage + `,"cost":0.5}`,
	} {
		rc := reportedRC(t, "openrouter", "openai/gpt-x", body)
		rc.Metadata[tenant.MetadataKeyOrgID] = "org-1"
		reportedPlugin(db, store, nil, "openrouter").ProcessResponse(context.Background(), rc)
		if rc.Metadata["cost"] != "0.002800" || rc.Metadata["cost_source"] != CostSourceOrgCustom {
			t.Errorf("%s: %s from %s, want 0.002800 from %s", name, rc.Metadata["cost"], rc.Metadata["cost_source"], CostSourceOrgCustom)
		}
	}
}

func TestAliasFactorIsThatOfTheLongestPrefix(t *testing.T) {
	p := reportedPlugin(reportedTestDB(nil), nil, map[string]float64{"fast": 0.5, "fast-pro": 2, "fast-pro-max": 3}, "")
	for alias, want := range map[string]float64{"fast-x": 0.5, "fast-pro-x": 2, "fast-pro-max": 3, "slow": 1} {
		for range 50 { // map order differs from one run to the next
			rc := reportedRC(t, "perplexity", "sonar", `{}`)
			rc.Metadata["model_alias"] = alias
			if got := p.aliasFactor(rc); got != want {
				t.Errorf("%s costs %v times the price, want %v", alias, got, want)
				break
			}
		}
	}
}
