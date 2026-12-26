package realtime

import (
	"testing"

	"github.com/gorilla/websocket"
)

// Deepgram may end a session after a final segment without speech_final. The
// segment was held for the check of its utterance, which ends here too.
func TestFinalSegmentsAreCheckedAndReleasedAtTheEnd(t *testing.T) {
	final := func(channel, text string) []byte {
		return []byte(`{"type":"Results","is_final":true,"speech_final":false,"channel_index":[` + channel + `,2],"channel":{"alternatives":[{"transcript":"` + text + `"}]}}`)
	}
	g, seen := speechInspector(t, "deepgram", "post")
	for _, f := range [][]byte{final("0", "one"), final("1", "other"), final("0", "two")} {
		if frames, err := g.Provider(websocket.TextMessage, f); err != nil || len(frames) != 0 {
			t.Fatalf("Provider = %d frames, %v, want the segment held", len(frames), err)
		}
	}
	frames, err := g.ProviderEnd()
	if err != nil || len(frames) != 3 || len(*seen) == 0 {
		t.Fatalf("ProviderEnd = %d frames, %v after %d checks, want all three, checked", len(frames), err, len(*seen))
	}
	if string(frames[0].Data) != string(final("0", "one")) || string(frames[1].Data) != string(final("0", "two")) {
		t.Error("the frames of a channel are not in their order")
	}
	if frames, err := g.ProviderEnd(); err != nil || len(frames) != 0 {
		t.Errorf("a second end = %d frames, %v", len(frames), err)
	}

	g, _ = speechInspector(t, "deepgram", "post")
	g.Provider(websocket.TextMessage, final("0", "pro"))
	g.Provider(websocket.TextMessage, final("0", "hibited"))
	if frames, err := g.ProviderEnd(); err == nil || len(frames) != 0 {
		t.Errorf("a refused transcript = %d frames, %v, want none and an error", len(frames), err)
	}
}
