package genaifmt

import (
	"bytes"
	"encoding/json"
)

// Gemini repeats usageMetadata as the response grows and the final chunk
// carries the complete counts, so only the tail is worth keeping.
const maxUsageScanBytes = 16 << 10

// StreamUsageScanner collects token counts from a relayed SSE stream without
// buffering it. Priced at zero, a stream would be logged as if that were its
// real cost — worse than not billing it.
type StreamUsageScanner struct {
	tail  []byte // the latest events, one a line, each reduced to a usageEvent
	line  []byte // a line whose end has not been read
	media bool   // an event had inline data or a file, such as an image
}

// usageEvent is what the scanner reads of an event. The rest can be a whole
// picture, far more than the tail holds.
type usageEvent struct {
	Candidates     []usageCandidate `json:"candidates,omitempty"`
	PromptFeedback json.RawMessage  `json:"promptFeedback,omitempty"`
	ModelVersion   json.RawMessage  `json:"modelVersion,omitempty"`
	UsageMetadata  json.RawMessage  `json:"usageMetadata,omitempty"`
}

type usageCandidate struct {
	FinishReason string `json:"finishReason,omitempty"`
}

// Write feeds a relayed chunk, a whole event, to the scanner.
func (s *StreamUsageScanner) Write(chunk []byte) {
	s.media = s.media || holdsMedia(chunk)
	for {
		end := bytes.IndexByte(chunk, '\n')
		if end < 0 {
			s.line = append(s.line, chunk...)
			return
		}
		s.tail = append(s.tail, reduceLine(append(s.line, chunk[:end]...))...)
		if len(s.tail) > maxUsageScanBytes {
			s.tail = s.tail[len(s.tail)-maxUsageScanBytes:]
		}
		s.line, chunk = s.line[:0], chunk[end+1:]
	}
}

// reduceLine is line as a usageEvent, or empty when it holds no event.
func reduceLine(line []byte) []byte {
	line = bytes.TrimSpace(line)
	if bytes.HasPrefix(line, []byte("data:")) {
		line = bytes.TrimSpace(line[len("data:"):])
	}
	if len(line) == 0 || line[0] != '{' {
		return nil
	}
	var event usageEvent
	if json.Unmarshal(line, &event) != nil {
		return nil
	}
	reduced, err := json.Marshal(event)
	if err != nil {
		return nil
	}
	return append(reduced, '\n')
}

// events are the events held, oldest first. The tail begins mid-stream, so a
// partial first one is expected; the JSON parse drops it. A stream may end
// without a newline.
func (s *StreamUsageScanner) events() [][]byte {
	events := bytes.Split(s.tail, []byte("\n"))
	return append(events[:len(events)-1], bytes.TrimSpace(reduceLine(s.line)))
}

// Usage returns the last counts reported — Gemini revises usageMetadata upward
// as it goes, so the final reading is the billable one.
func (s *StreamUsageScanner) Usage() (promptTokens, completionTokens, cachedTokens int, ok bool) {
	events := s.events()
	for i := len(events) - 1; i >= 0; i-- {
		p, c, _, cached := ExtractUsageMetadata(events[i])
		if p > 0 || c > 0 {
			return p, c, cached, true
		}
	}
	return 0, 0, 0, false
}

// Model returns the model named by the most recent chunk, if any.
func (s *StreamUsageScanner) Model() string {
	events := s.events()
	for i := len(events) - 1; i >= 0; i-- {
		if m := ExtractModelVersion(events[i]); m != "" {
			return m
		}
	}
	return ""
}
