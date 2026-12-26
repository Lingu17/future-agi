package gemini

import (
	"strings"
	"testing"
)

func TestStreamedAudioIsNotText(t *testing.T) {
	event := func(parts string) string {
		return `{"candidates":[{"content":{"role":"model","parts":[` + parts + `]}}]}`
	}
	const pcm = `{"inlineData":{"mimeType":"audio/L16;codec=pcm;rate=24000","data":"AAE="}}`

	chunk, err := newStreamState("gemini-2.5-flash-preview-tts").parseStreamData(event(pcm + `,{"text":"hi"},{"inlineData":{"mimeType":"audio/L16","data":"Aw=="}}`))
	if err != nil {
		t.Fatal(err)
	}
	delta := chunk.Choices[0].Delta
	if delta.Audio == nil || delta.Audio.Data != "AAED" {
		t.Errorf("audio = %+v, want the bytes of both parts", delta.Audio)
	}
	if delta.Content == nil || *delta.Content != "hi" {
		t.Errorf("content = %v, want only the text", delta.Content)
	}

	chunk, err = newStreamState("gemini-2.5-flash-image").parseStreamData(event(`{"inlineData":{"mimeType":"image/png","data":"AAEC"}}`))
	if err != nil {
		t.Fatal(err)
	}
	delta = chunk.Choices[0].Delta
	if delta.Audio != nil || delta.Content == nil || !strings.HasPrefix(*delta.Content, "![image](data:image/png") {
		t.Errorf("an image gives %+v, want it in the content as before", delta)
	}
}
