package logspool

import (
	"context"
	"testing"
	"time"
)

// The Redis client sends a script again when the connection drops before its
// answer. The batch is held once, so its size counts once.
func TestPutOfTheSameBatchCountsItsBytesOnce(t *testing.T) {
	s, rdb := testStore(t, "monthly", DefaultMaxBytes)
	ctx := context.Background()
	b := batch(t, entry("org", "r1", 1, time.Now()))
	for range 3 {
		if _, err := s.Put(ctx, b); err != nil {
			t.Fatal(err)
		}
	}
	held, err := rdb.HVals(ctx, s.bKey()).Result()
	if err != nil || len(held) != 1 {
		t.Fatalf("%d batches held, %v", len(held), err)
	}
	if got, err := rdb.Get(ctx, s.bytesKey()).Int(); err != nil || got != len(held[0]) {
		t.Errorf("the spool counts %d bytes, %v, and holds %d", got, err, len(held[0]))
	}
}
