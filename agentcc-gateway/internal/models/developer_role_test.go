package models

import (
	"encoding/json"
	"testing"
)

// Only the chat completions API knows the role developer. Elsewhere it is the
// system message that it replaced, or the provider refuses the request.
func TestMessagesForReadsDeveloperAsSystem(t *testing.T) {
	req := &ChatCompletionRequest{Model: "m", Messages: []Message{
		{Role: "developer", Content: json.RawMessage(`"Be terse"`)},
		{Role: "user", Content: json.RawMessage(`"hi"`)},
	}}
	for route, want := range map[ChatRoute]string{
		RouteChat: "developer", RouteMessages: "system", RouteBedrock: "system", RouteGemini: "system", RouteCohere: "system", RouteResponses: "developer",
	} {
		got := MessagesFor(route, req)
		if len(got) != 2 || got[0].Role != want || got[1].Role != "user" {
			t.Errorf("route %v: messages = %+v, want the first as %s", route, got, want)
		}
	}
	if req.Messages[0].Role != "developer" {
		t.Error("the caller's request was changed")
	}
}
