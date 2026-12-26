package anthropic_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/futureagi/agentcc-gateway/internal/models"
	"github.com/futureagi/agentcc-gateway/internal/translation/anthropic"
)

// The upstream refuses a name over 64 characters in the history as in the
// definitions, and matches a call to its tool by it.
func TestLongToolNamesAreTheSameInHistoryAndDefinitions(t *testing.T) {
	prefix := "mcp__" + strings.Repeat("a", 65)
	first, second, gone := prefix+"_read", prefix+"_write", prefix+"_removed"
	use := func(id, name string) map[string]any {
		return map[string]any{"type": "tool_use", "id": id, "name": name, "input": map[string]any{}}
	}
	body, _ := json.Marshal(map[string]any{
		"model": "claude", "max_tokens": 10,
		"tools": []any{
			map[string]any{"name": first, "input_schema": map[string]any{"type": "object"}},
			map[string]any{"name": second, "input_schema": map[string]any{"type": "object"}},
			map[string]any{"name": "short", "input_schema": map[string]any{"type": "object"}},
		},
		"messages": []any{
			map[string]any{"role": "user", "content": "go"},
			map[string]any{"role": "assistant", "content": []any{use("1", first), use("2", second), use("3", "short"), use("4", gone)}},
		},
	})
	req, _, err := tr.RequestToCanonical(body)
	if err != nil {
		t.Fatal(err)
	}
	calls := req.Messages[1].ToolCalls
	for i, tool := range req.Tools {
		if calls[i].Function.Name != tool.Function.Name {
			t.Errorf("call %d names %q, its tool is %q", i, calls[i].Function.Name, tool.Function.Name)
		}
	}
	if req.Tools[0].Function.Name == req.Tools[1].Function.Name {
		t.Errorf("two tools are both sent as %q", req.Tools[0].Function.Name)
	}
	if n := len(calls[3].Function.Name); n > 64 {
		t.Errorf("a call of a tool that is no longer listed has a name of %d characters", n)
	}
	var mapping map[string]string
	if err := json.Unmarshal(req.Extra["tool_name_mapping"], &mapping); err != nil {
		t.Fatal(err)
	}
	if mapping[req.Tools[0].Function.Name] != first || mapping[req.Tools[1].Function.Name] != second {
		t.Errorf("mapping = %v", mapping)
	}
}

// A model that reaches its token limit in a tool call leaves half of the
// arguments. The answer still goes out, and says why it stopped.
func TestResponseWithCutToolArguments(t *testing.T) {
	for args, want := range map[string]string{
		`{"city":"Lon`:      `{}`,
		`{"city":"London"}`: `{"city":"London"}`,
		``:                  `{}`,
	} {
		resp := &models.ChatCompletionResponse{ID: "r", Model: "m", Choices: []models.Choice{{
			FinishReason: "length",
			Message:      models.Message{Role: "assistant", ToolCalls: []models.ToolCall{{ID: "c", Type: "function", Function: models.FunctionCall{Name: "f", Arguments: args}}}},
		}}}
		plain, err := tr.ResponseFromCanonical(resp)
		if err != nil {
			t.Errorf("arguments %q: %v", args, err)
			continue
		}
		mapped, err := tr.ResponseFromCanonicalWithMapping(resp, nil)
		if err != nil {
			t.Errorf("arguments %q, with a mapping: %v", args, err)
			continue
		}
		for _, raw := range [][]byte{plain, mapped} {
			var got anthropic.MessagesResponse
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			if got.StopReason != "max_tokens" || len(got.Content) != 1 || string(got.Content[0].Input) != want {
				t.Errorf("arguments %q: answer %s, want input %s and stop_reason max_tokens", args, raw, want)
			}
		}
	}
}
