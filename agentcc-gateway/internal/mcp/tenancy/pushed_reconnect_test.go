package tenancy

import (
	"context"
	"net/http"
	"sync"
	"testing"

	"github.com/futureagi/agentcc-gateway/internal/mcp"
)

// pushedGrants withdraws grants as the epoch watcher does: also when it could
// only not reach Redis. A revoked grant is refused when it is asked for again.
type pushedGrants struct {
	mu      sync.Mutex
	cancel  context.CancelFunc
	revoked bool
	asked   int
}

func (g *pushedGrants) SharedAuth(string, string) mcp.HeaderSource { return nil }
func (g *pushedGrants) PushedCredential(_ context.Context, _, server string, _ mcp.PushedGrant) (*mcp.AuthOverride, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.asked++
	if g.revoked {
		return nil, mcp.CredentialRequired(server, "revoked")
	}
	life, cancel := context.WithCancel(context.Background())
	g.cancel = cancel
	return &mcp.AuthOverride{Header: http.Header{"Authorization": {"Bearer test"}}, Lifetime: life}, nil
}

func (g *pushedGrants) withdraw(revoked bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.revoked = revoked
	g.cancel()
}

func (g *pushedGrants) requests() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.asked
}

func TestPushedCredentialReconnectsAfterItsGrantIsWithdrawn(t *testing.T) {
	r, grants := newRig(t, Options{}), &pushedGrants{}
	d := *r.deps.Load()
	d.SharedCredentials = grants
	r.deps.Store(&d)
	r.factory.upstream(urlA, "issues")
	r.push("org-a", 1, credentialConfig("active", "synthetic", ""))
	_, pool := r.resolve("org-a")
	healthy := func() bool {
		c, err := pool.Client("github", "", mcp.AuthOverride{})
		return err == nil && c.Healthy()
	}
	eventually(t, "the first connection", healthy)

	grants.withdraw(false)
	eventually(t, "a new connection with the same credential", func() bool { return r.factory.buildsOf("github") == 2 && healthy() })

	before := grants.requests()
	grants.withdraw(true)
	eventually(t, "a request for a new grant", func() bool { return grants.requests() > before })
	if healthy() || r.factory.buildsOf("github") != 2 {
		t.Error("a revoked credential connected again")
	}
}
