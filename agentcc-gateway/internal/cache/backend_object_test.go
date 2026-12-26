package cache

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/futureagi/agentcc-gateway/internal/models"
)

// S3 gives an object back with the Content-Encoding it was stored with, and
// Go's transport may already have undone it.
func TestS3BackendReadsWhatItStored(t *testing.T) {
	for name, compress := range map[string]bool{"plain": false, "compressed": true} {
		t.Run(name, func(t *testing.T) {
			var body []byte
			var header http.Header
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPut {
					body, _ = io.ReadAll(r.Body)
					header = r.Header.Clone()
					return
				}
				for _, h := range []string{"Content-Encoding", "X-Amz-Meta-Agentcc-Expires-At"} {
					if v := header.Get(h); v != "" {
						w.Header().Set(h, v)
					}
				}
				w.Write(body)
			}))
			defer srv.Close()
			s := NewS3Backend("b", "", "us-east-1", "test", "test", compress, time.Second)
			s.client.Transport = &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
				DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
					return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
				},
			}
			s.Set("k", &models.ChatCompletionResponse{ID: "answer"}, time.Minute)
			got, ok := s.Get("k")
			if !ok || got.ID != "answer" {
				t.Fatalf("Get = %+v, %v, want the stored answer", got, ok)
			}
		})
	}
}

// Every lookup waits for the token, so asking for it has the same time limit.
func TestGCSBackendTokenHasATimeLimit(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	g := &GCSBackend{client: &http.Client{Timeout: 100 * time.Millisecond}, privateKey: key, tokenURL: srv.URL}
	done := make(chan string, 1)
	go func() { done <- g.getToken() }()
	select {
	case token := <-done:
		if token != "" {
			t.Errorf("token = %q", token)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("still waiting for a token after 3s, with a time limit of 100ms")
	}
}
