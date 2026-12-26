package routing

import (
	"context"
	"testing"

	"github.com/futureagi/agentcc-gateway/internal/config"
)

// An organization's own key for a provider works when the operator's does not,
// so a pinned request may go where an unpinned one may.
func TestPreferredProviderKeepsTheIndependentHealth(t *testing.T) {
	rr, err := NewStrategy("round-robin")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ independent, want string }{
		{"p2", "p2"}, // the pinned one
		{"p1", "p1"}, // only another one
		{"", ""},
	} {
		router := NewTargetRouter(map[string][]RoutingTarget{"m": {{ProviderID: "p1", Weight: 1}, {ProviderID: "p2", Weight: 1}}}, rr, nil)
		fo := NewFailover(config.FailoverConfig{Enabled: true, MaxAttempts: 2}, router, nil, nil).
			WithIndependentHealth(func(id string) bool { return id == tc.independent })
		got := ""
		_, err := fo.Execute(WithPreferredProvider(context.Background(), "p2"), "m", func(_ context.Context, id, _ string) error {
			got = id
			return nil
		})
		if got != tc.want || (err == nil) != (tc.want != "") {
			t.Errorf("own key for %q: sent to %q, %v, want %q", tc.independent, got, err, tc.want)
		}
	}
}
