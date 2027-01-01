package bedrock

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Claude reads a PDF from a document block. In an image block it is refused.
func TestAPDFBehindALinkIsADocument(t *testing.T) {
	original := sharedDownloadClient
	t.Cleanup(func() { sharedDownloadClient = original })
	sharedDownloadClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		media := map[string]string{"/pdf": "application/pdf; charset=binary", "/upper": "Application/PDF", "/png": "image/png", "/any": "application/octet-stream"}[req.URL.Path]
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {media}}, Body: io.NopCloser(strings.NewReader("abc")), Request: req}, nil
	})}
	for _, tc := range []struct{ file, want string }{
		{`{"file_id":"https://files.example/pdf"}`, `{"type":"document","source":{"type":"base64","media_type":"application/pdf","data":"YWJj"}}`},
		{`{"file_id":"https://files.example/upper"}`, `{"type":"document","source":{"type":"base64","media_type":"application/pdf","data":"YWJj"}}`},
		{`{"file_id":"https://files.example/any","format":"application/pdf"}`, `{"type":"document","source":{"type":"base64","media_type":"application/pdf","data":"YWJj"}}`},
		{`{"file_id":"https://files.example/png"}`, `{"type":"image","source":{"type":"base64","media_type":"image/png","data":"YWJj"}}`},
	} {
		got, _ := json.Marshal(translateVisionContent(json.RawMessage(`[{"type":"file","file":` + tc.file + `}]`)))
		if string(got) != "["+tc.want+"]" {
			t.Errorf("%s: %s, want [%s]", tc.file, got, tc.want)
		}
	}
}
