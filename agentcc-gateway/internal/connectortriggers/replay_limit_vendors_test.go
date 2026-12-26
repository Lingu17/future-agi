package connectortriggers

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// GitHub's and Gmail's keys are kept for good. They must not use up the room of
// the vendors whose keys expire.
func TestKeysKeptForGoodDoNotRefuseOtherVendors(t *testing.T) {
	s, _, _, _, scope := subscriptionFixture()
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	ctx, ep := context.Background(), fixtureEndpoint(scope)
	createSubscription(t, s, scope, "")
	seed := func(n int, sticky bool) {
		t.Helper()
		if err := s.Update(ctx, scope.Org, func(state *State) error {
			if state.StickyReplays == nil {
				state.StickyReplays = map[string]bool{}
			}
			for i := range n {
				k := replayKey("id", ep, fmt.Sprintf("%t-%d", sticky, i))
				state.Replays[k], state.ReplayAt[k] = "d", now
				if sticky {
					state.StickyReplays[k] = true
				}
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	seed(10_001, true)
	if ids, dup, err := s.Accept(ctx, ep, fixtureVerified("slack-1", `{}`)); err != nil || dup || len(ids) != 1 {
		t.Fatalf("an event of another vendor = %v, %t, %v, want it accepted", ids, dup, err)
	}
	seed(4_999, false)
	_, _, err := s.Accept(ctx, ep, fixtureVerified("slack-2", `{}`))
	subscriptionError(t, err, 503, "trigger_queue_full")
}
