package cohere

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/futureagi/agentcc-gateway/internal/models"
)

// The space after "data:" is optional in an event stream.
func TestAStreamIsReadWithAndWithoutTheSpace(t *testing.T) {
	for _, field := range []string{"data: ", "data:"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			for _, event := range []string{
				`{"type":"message-start","id":"m"}`,
				`{"type":"content-delta","index":0,"delta":{"message":{"content":{"text":"hello"}}}}`,
				`{"type":"message-end","delta":{"finish_reason":"COMPLETE"}}`,
			} {
				_, _ = io.WriteString(w, field+event+"\n\n")
			}
		}))
		defer srv.Close()
		chunks, errs := newTestProvider(t, srv.URL).StreamChatCompletion(t.Context(), &models.ChatCompletionRequest{
			Model:    "command-r-plus",
			Messages: []models.Message{{Role: "user", Content: json.RawMessage(`"hi"`)}},
		})
		text, finish := "", ""
		for chunk := range chunks {
			for _, c := range chunk.Choices {
				if c.Delta.Content != nil {
					text += *c.Delta.Content
				}
				if c.FinishReason != nil {
					finish = *c.FinishReason
				}
			}
		}
		if err := <-errs; err != nil || text != "hello" || finish != "stop" {
			t.Errorf("%q: text %q, finish %q, error %v, want hello, stop and none", field, text, finish, err)
		}
	}
}
