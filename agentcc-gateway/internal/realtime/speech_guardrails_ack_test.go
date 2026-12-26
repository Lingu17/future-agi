package realtime

import (
	"testing"

	"github.com/gorilla/websocket"
)

func TestCartesiaAcknowledgementsPassThrough(t *testing.T) {
	g, _ := speechInspector(t, "cartesia", "post")
	for data, passes := range map[string]bool{
		`{"type":"flush_done","request_id":"r"}`:       true,
		`{"type":"done","request_id":"r"}`:             true,
		`{"type":"done","text":"prohibited"}`:          false,
		`{"type":"something_new","request_id":"r"}`:    false,
		`{"type":"turn.end","transcript":"unchecked"}`: false,
	} {
		frames, err := g.Provider(websocket.TextMessage, []byte(data))
		if passes != (err == nil && len(frames) == 1) {
			t.Errorf("%s = %d frames, %v, want it to pass: %v", data, len(frames), err, passes)
		}
	}
}
