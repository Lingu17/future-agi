package twelvelabs

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/futureagi/agentcc-gateway/internal/models"
)

func TestStreamChatCompletionKeepsTheFinishReason(t *testing.T) {
	for _, want := range []string{"stop", "length"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"id":"a","data":"A cat","finish_reason":"`+want+`","usage":{"output_tokens":2}}`)
		}))
		defer srv.Close()
		chunks, errs := newTestProvider(t, srv.URL).StreamChatCompletion(context.Background(), &models.ChatCompletionRequest{
			Model: "pegasus1.5",
			Messages: []models.Message{userMessage(t, []map[string]any{
				{"type": "text", "text": "Describe."},
				{"type": "video_url", "video_url": map[string]string{"url": "https://e.com/v.mp4"}},
			})},
		})
		got := ""
		for c := range chunks {
			if r := c.Choices[0].FinishReason; r != nil {
				got = *r
			}
		}
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("finish_reason = %q, want %q", got, want)
		}
	}
}
