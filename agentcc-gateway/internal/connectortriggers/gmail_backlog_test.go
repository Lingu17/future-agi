package connectortriggers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// A poll reads a bounded number of pages. The next one has to go on where it
// stopped: Gmail's historyId names the mailbox's newest change, not the page's.
func TestGmailPollGoesOnAfterItsLastPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		answer := `{"historyId":"300"}`
		switch q := r.URL.Query(); q.Get("startHistoryId") + q.Get("pageToken") {
		case "100":
			answer = `{"history":[{"id":"110","messagesAdded":[{"message":{"id":"m1"}}]},{"id":"120","messagesAdded":[{"message":{"id":"m2"}}]}],"nextPageToken":"p2","historyId":"300"}`
		case "120":
			answer = `{"history":[{"id":"200","messagesAdded":[{"message":{"id":"m3"}}]}],"historyId":"300"}`
		}
		_, _ = w.Write([]byte(answer))
	}))
	defer srv.Close()
	a := &GmailPollAdapter{Tokens: staticGmailTokens{token: "test"}, Client: srv.Client(), BaseURL: srv.URL, MaxPages: 1}
	cursor, got := "100", ""
	for range 3 {
		batch, err := a.Poll(context.Background(), PollTarget{Endpoint: Endpoint{Org: "o", ConnectorID: "c"}}, cursor)
		if err != nil {
			t.Fatal(err)
		}
		for _, ev := range batch.Events {
			got += ev.ID + " "
		}
		cursor = batch.NextCursor
	}
	if got != "m1 m2 m3 " || cursor != "300" {
		t.Errorf("messages %q up to %s, want each one once, up to 300", got, cursor)
	}
}
