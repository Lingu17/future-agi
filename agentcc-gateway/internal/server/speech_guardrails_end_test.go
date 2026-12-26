package server

import (
	"testing"

	"github.com/gorilla/websocket"
)

// The provider closes right after a final segment that has no speech_final.
func TestSpeechGuardrailsReleaseTheLastTranscript(t *testing.T) {
	final := func(text string) string {
		return `{"type":"Results","is_final":true,"speech_final":false,"channel_index":[0,1],"channel":{"alternatives":[{"transcript":"` + text + `"}]}}`
	}
	for _, tc := range []struct {
		name    string
		replies []string
		code    int
	}{
		{"allowed", []string{final("see you"), final("tomorrow")}, websocket.CloseNormalClosure},
		{"prohibited", []string{final("see you"), final("prohibited")}, websocket.ClosePolicyViolation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSpeechFixture(t, "deepgram", "post", "managed", "block", tc.replies)
			client, _, err := f.dial(t, "/deepgram/v1/listen?encoding=linear16&sample_rate=16000&multichannel=true", nil)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			if err := client.WriteMessage(websocket.BinaryMessage, []byte("audio")); err != nil {
				t.Fatal(err)
			}
			got := 0
			for {
				if _, _, err = client.ReadMessage(); err != nil {
					break
				}
				got++
			}
			want := len(tc.replies)
			if tc.code == websocket.ClosePolicyViolation {
				want = 0
			}
			if got != want || !websocket.IsCloseError(err, tc.code) {
				t.Errorf("%d transcripts, then %v, want %d, then close code %d", got, err, want, tc.code)
			}
		})
	}
}
