package budget

import (
	"testing"
	"time"

	"github.com/futureagi/agentcc-gateway/internal/config"
)

// lateLedger places each hold, but its answer comes too late.
type lateLedger struct{ *sharedHoldLedger }

func (l lateLedger) ReserveHold(org, level, key, period, model, holdID string, amount, limit, modelLimit float64, ttl time.Duration, lone bool) (float64, bool, bool) {
	l.sharedHoldLedger.ReserveHold(org, level, key, period, model, holdID, amount, limit, modelLimit, ttl, lone)
	return -1, false, false
}

func TestAHoldWithAnUnknownOutcomeIsGivenBack(t *testing.T) {
	shared := newSharedHoldLedger()
	tr := NewTracker(config.BudgetsConfig{
		Enabled: true, DefaultPeriod: "daily", Org: &config.BudgetLevelConfig{Limit: 1, Hard: boolPtr(true)},
	})
	tr.SetGlobalBudgetBackend(lateLedger{shared})
	res, hold := tr.ReserveBudget("", "alice", "", "gpt-4o", nil, 0.5)
	if !res.StoreUnavailable || len(shared.holdMeta) != 1 {
		t.Fatalf("result = %+v with %d holds, want an unavailable store that has the hold", res, len(shared.holdMeta))
	}
	hold.Release()
	if len(shared.holdMeta) != 0 {
		t.Errorf("%d holds stay in the ledger after the release", len(shared.holdMeta))
	}
}
