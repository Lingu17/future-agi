package middleware

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/futureagi/agentcc-gateway/internal/auth"
	"github.com/futureagi/agentcc-gateway/internal/config"
)

// Run with -race: an admin may change a key's allowed_ips while it is in use.
func TestKeyGateDoesNotRaceAKeyUpdate(t *testing.T) {
	ks := auth.NewKeyStore(config.AuthConfig{Enabled: true})
	key, raw := ks.Create("k", "o", nil, nil, nil)
	h := KeyAuth(ks, true, nil, "/v1/files")(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	done := make(chan struct{})
	var writer, readers sync.WaitGroup
	writer.Add(1)
	go func() {
		defer writer.Done()
		for {
			select {
			case <-done:
				return
			default:
			}
			if _, err := ks.SetAllowedIPs(key.ID, []string{"192.0.2.0/24"}); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	for range 4 {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for range 500 {
				r := httptest.NewRequest(http.MethodGet, "/v1/files", nil)
				r.Header.Set("Authorization", "Bearer "+raw)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if w.Code != http.StatusOK && w.Code != http.StatusForbidden {
					t.Errorf("status = %d: %s", w.Code, w.Body.String())
					return
				}
			}
		}()
	}
	readers.Wait()
	close(done)
	writer.Wait()
}
