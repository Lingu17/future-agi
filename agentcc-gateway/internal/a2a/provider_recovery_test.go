package a2a

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/futureagi/agentcc-gateway/internal/models"
)

func recoveryFixture(t *testing.T) (p *Provider, agent *Agent, down *atomic.Bool, calls *atomic.Int32) {
	t.Helper()
	down, calls = &atomic.Bool{}, &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		if down.Load() {
			conn, _, _ := http.NewResponseController(w).Hijack()
			conn.Close()
			return
		}
		io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":{"id":"t","status":{"state":"completed"},"artifacts":[{"parts":[{"type":"text","text":"ok"}]}]}}`)
	}))
	t.Cleanup(srv.Close)
	reg := NewRegistry(map[string]AgentConfig{"helper": {URL: srv.URL}})
	agent, _ = reg.Get("helper")
	return NewProvider(reg), agent, down, calls
}

func ask(ctx context.Context, p *Provider) error {
	_, err := p.ChatCompletion(ctx, &models.ChatCompletionRequest{
		Model: "a2a/helper", Messages: []models.Message{{Role: "user", Content: json.RawMessage(`"hi"`)}},
	})
	return err
}

// A caller that gives up says nothing about the agent.
func TestACanceledCallLeavesTheAgentInService(t *testing.T) {
	p, agent, _, _ := recoveryFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ask(ctx, p); err == nil {
		t.Fatal("a canceled call answered")
	}
	if !agent.Healthy() {
		t.Error("a caller's cancel marked the agent unhealthy")
	}
	if err := ask(context.Background(), p); err != nil {
		t.Errorf("the next caller got %v", err)
	}
}

// An agent that could not be reached is refused without a call for a while,
// and then tried again.
func TestAnUnreachableAgentIsTriedAgain(t *testing.T) {
	p, agent, down, calls := recoveryFixture(t)
	down.Store(true)
	if err := ask(context.Background(), p); err == nil {
		t.Fatal("a dropped connection answered")
	}
	if agent.Healthy() {
		t.Fatal("the agent is healthy after a dropped connection")
	}
	down.Store(false)
	before := calls.Load()
	if err := ask(context.Background(), p); err == nil || calls.Load() != before {
		t.Fatalf("err = %v after %d more calls, want a refusal without a call", err, calls.Load()-before)
	}
	agent.failedAt.Store(time.Now().Add(-agentRetryAfter).UnixNano())
	if err := ask(context.Background(), p); err != nil {
		t.Fatalf("after the wait: %v", err)
	}
	if !agent.Healthy() {
		t.Error("an agent that answered is not healthy")
	}
}

// A card that did not arrive in time is the agent's failure, not a caller's.
func TestAnAgentWhoseCardIsLateIsOutOfService(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)
	reg := NewRegistry(map[string]AgentConfig{"helper": {URL: srv.URL}})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	reg.FetchCards(ctx)
	agent, _ := reg.Get("helper")
	for deadline := time.Now().Add(5 * time.Second); agent.available(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the agent is still in service")
		}
	}
}
