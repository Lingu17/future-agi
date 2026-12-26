package mcp

import (
	"encoding/json"
	"testing"
)

// The registry answers prompts/list and resources/list of the operator's
// servers, so what an upstream changes after the start has to reach it.
func TestRegisterClientFollowsPromptAndResourceChanges(t *testing.T) {
	f := newFakeUpstream(t, "/mcp", func(f *fakeUpstream) {
		f.prompts = []json.RawMessage{json.RawMessage(`{"name":"old"}`)}
		f.resources = []json.RawMessage{json.RawMessage(`{"uri":"file:///old","name":"old"}`)}
	})
	c := connectFake(t, f, ClientConfig{ServerID: "up"})
	s := NewServer(ServerConfig{})
	t.Cleanup(s.Close)
	s.RegisterClient(c)
	for _, name := range []string{"old", "new", ""} {
		var prompts, resources []json.RawMessage
		if name != "" {
			prompts = []json.RawMessage{json.RawMessage(`{"name":"` + name + `"}`)}
			resources = []json.RawMessage{json.RawMessage(`{"uri":"file:///` + name + `","name":"` + name + `"}`)}
		}
		f.set(func(f *fakeUpstream) { f.prompts, f.resources = prompts, resources })
		c.refreshLists(t.Context(), c.currentTransport())

		gotPrompts, gotResources := s.Registry().ListPrompts(), s.Registry().ListResources()
		if name == "" {
			if len(gotPrompts) != 0 || len(gotResources) != 0 {
				t.Errorf("after the upstream removed them: prompts %v, resources %v", gotPrompts, gotResources)
			}
			continue
		}
		if len(gotPrompts) != 1 || gotPrompts[0].Name != c.ServerID()+"_"+name {
			t.Errorf("prompts = %v, want only %s", gotPrompts, name)
		}
		if len(gotResources) != 1 || gotResources[0].URI != "file:///"+name {
			t.Errorf("resources = %v, want only %s", gotResources, name)
		}
	}
}
