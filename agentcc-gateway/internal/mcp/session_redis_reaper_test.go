package mcp

import (
	"testing"
	"time"
)

// Redis expires a session that its client left behind; the copy this process
// keeps has to go too, or the map grows for as long as the process lives.
func TestRedisSessionManagerDropsIdleLocalSessions(t *testing.T) {
	sm := NewRedisSessionManager(nil, "test:", 100*time.Millisecond)
	defer sm.Close()
	idle := &Session{ID: "idle", hash: "idle"}
	idle.Touch()
	sm.sessions.Store(idle.ID, idle)
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if _, ok := sm.sessions.Load(idle.ID); !ok {
			return
		}
	}
	t.Fatal("an idle session is still held")
}
