package affinity

import (
	"testing"
	"time"
)

func TestExpiredTenantsMakeRoomForNewOnes(t *testing.T) {
	now := time.Now()
	s := NewPromptCacheStore(0, time.Minute, func() time.Time { return now })
	s.maxTenants = 1
	s.Set("a", "m", "k", "p1")
	s.Set("b", "m", "k", "p2")
	if _, ok := s.Get("b", "m", "k"); ok {
		t.Error("b took the place of a, whose pin is still fresh")
	}
	now = now.Add(time.Minute)
	s.Set("b", "m", "k", "p2")
	if got, ok := s.Get("b", "m", "k"); !ok || got != "p2" {
		t.Errorf("Get = %q, %v, want p2: the pin of a has expired", got, ok)
	}
}
