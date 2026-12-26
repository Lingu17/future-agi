package batch

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// sendsScriptsTwice does what the Redis client does when the connection drops
// before a script's answer: it sends the script again and reports that answer.
type sendsScriptsTwice struct{}

func (sendsScriptsTwice) DialHook(next redis.DialHook) redis.DialHook { return next }
func (sendsScriptsTwice) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}
func (sendsScriptsTwice) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		if strings.HasPrefix(cmd.Name(), "eval") {
			if err := next(ctx, cmd); err != nil {
				return err
			}
		}
		return next(ctx, cmd)
	}
}

// The second run has to give the first one's answer: a "no" would skip an item
// that nobody sends, in a batch that then ends as completed.
func TestMarkStartedAnswersAResentScriptAsTheFirstTime(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR not set")
	}
	store, runner := newRedisTestStore(t, addr)
	ctx := context.Background()
	m := Meta{ID: "batch-repeat", Owner: testOwner, Status: "processing", Total: 1, MaxConc: 1, CreatedAt: time.Now(), CallerKind: callerKindInternal}
	if err := store.Create(ctx, m, namedRequests(1), time.Hour); err != nil {
		t.Fatal(err)
	}
	if err := store.Register(ctx, m.ID, time.Hour); err != nil {
		t.Fatal(err)
	}
	if err := store.Confirm(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	lease, err := store.Claim(ctx, m.ID, "replica-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	runner.rdb.AddHook(sendsScriptsTwice{})
	if ok, err := store.MarkStarted(ctx, lease, 0, time.Hour); err != nil || !ok {
		t.Fatalf("MarkStarted = %t, %v, want true: this call started the item", ok, err)
	}
	// Only a resent script is the same call. A new one must not send the item again.
	if ok, err := store.MarkStarted(ctx, lease, 0, time.Hour); err != nil || ok {
		t.Errorf("a second MarkStarted = %t, %v, want false", ok, err)
	}
	if started, err := store.Started(ctx, m.ID); err != nil || len(started) != 1 || !started[0] {
		t.Errorf("Started = %v, %v, want item 0", started, err)
	}
}
