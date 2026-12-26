package genaifmt

import (
	"strings"
	"testing"
)

// The event with the counts can also hold a whole picture or a long signature.
func TestStreamUsageScannerReadsAnEventOfAnySize(t *testing.T) {
	event := `data: {"candidates":[{"content":{"parts":[{"inlineData":{"mimeType":"image/png","data":"` + strings.Repeat("A", 40<<10) +
		`"}}]},"finishReason":"STOP"}],"modelVersion":"gemini-2.5-flash-image","usageMetadata":{"promptTokenCount":9,"candidatesTokenCount":1290,"thoughtsTokenCount":10,"totalTokenCount":1309}}` + "\n\n"
	for name, pieces := range map[string][]string{
		"whole":                {event},
		"in pieces":            {event[:100], event[100 : 30<<10], event[30<<10:]},
		"without its last end": {strings.TrimSpace(event)},
		"after another":        {geminiStream + "\n", event},
	} {
		t.Run(name, func(t *testing.T) {
			var s StreamUsageScanner
			for _, p := range pieces {
				s.Write([]byte(p))
			}
			prompt, completion, _, ok := s.Usage()
			if !ok || prompt != 9 || completion != 1300 {
				t.Errorf("Usage = %d, %d, %v, want 9, 1300, true", prompt, completion, ok)
			}
			if got := s.Model(); got != "gemini-2.5-flash-image" {
				t.Errorf("Model = %q", got)
			}
			if u := s.UsageEvidence(); u == nil || u.PromptTokens != 9 || u.CompletionTokens != 1300 || u.Media != nil {
				t.Errorf("UsageEvidence = %+v, want the counts, and media unknown", u)
			}
		})
	}
}
