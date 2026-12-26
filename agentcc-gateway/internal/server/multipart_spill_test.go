package server

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// A form that is too large for memory is written to the temp directory. It has
// to be gone when the request is, whatever the answer was: net/http removes
// only the files of its own Request, and the middleware hands on copies.
func TestAudioUploadLeavesNoTempFiles(t *testing.T) {
	const limit = 25 << 20
	for _, path := range []string{"/v1/audio/transcriptions", "/v1/audio/translations"} {
		for _, tc := range []struct {
			name string
			size int
			want int
		}{
			{"a little over the limit", limit + 1, http.StatusRequestEntityTooLarge},
			{"far over the limit", limit + 12<<20, http.StatusRequestEntityTooLarge},
			{"in the limit, no model", 1 << 10, http.StatusBadRequest},
		} {
			t.Run(path+" "+tc.name, func(t *testing.T) {
				dir := t.TempDir()
				t.Setenv("TMPDIR", dir)
				t.Setenv("TMP", dir)
				mock := startMockOpenAI(t)
				defer mock.Close()
				gateway := httptest.NewServer(createTestServer(t, mock.URL).httpServer.Handler)

				var body bytes.Buffer
				form := multipart.NewWriter(&body)
				part, err := form.CreateFormFile("file", "a.mp3")
				if err != nil {
					t.Fatal(err)
				}
				part.Write(make([]byte, tc.size))
				form.Close()
				resp, err := http.Post(gateway.URL+path, form.FormDataContentType(), &body)
				if err != nil {
					t.Fatal(err)
				}
				answer, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				gateway.Close() // waits for the request to end
				if resp.StatusCode != tc.want {
					t.Errorf("status = %d, want %d: %s", resp.StatusCode, tc.want, answer)
				}
				if tc.want == http.StatusRequestEntityTooLarge && !bytes.Contains(answer, []byte("file_too_large")) {
					t.Errorf("answer = %s, want file_too_large", answer)
				}
				if left, _ := filepath.Glob(filepath.Join(dir, "multipart-*")); len(left) > 0 {
					info, _ := os.Stat(left[0])
					t.Errorf("%d temp files stay on disk, the first with %d bytes", len(left), info.Size())
				}
			})
		}
	}
}
