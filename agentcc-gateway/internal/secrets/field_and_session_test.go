package secrets

import (
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"testing"
)

func answers(body string, seen *http.Request) *http.Client {
	return &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if seen != nil {
			*seen = *r
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})}
}

// The part after # names a field of a JSON secret, whichever the store.
func TestFieldSelectorWorksForEveryCloud(t *testing.T) {
	resolvers := func(secret string) map[string]interface{ Resolve(string) (string, error) } {
		quoted := strings.ReplaceAll(secret, `"`, `\"`)
		return map[string]interface{ Resolve(string) (string, error) }{
			"aws-sm":   &AWSBackend{region: "us-east-1", client: answers(`{"SecretString":"`+quoted+`"}`, nil)},
			"azure-kv": &AzureBackend{defaultVaultURL: "https://v.example", client: answers(`{"value":"`+quoted+`"}`, nil)},
			"gcp-sm":   &GCPBackend{project: "p", client: answers(`{"payload":{"data":"`+base64.StdEncoding.EncodeToString([]byte(secret))+`"}}`, nil)},
		}
	}
	const document = `{"one":"first","two":"second"}`
	for scheme, r := range resolvers(document) {
		if got, err := r.Resolve(scheme + "://name#two"); err != nil || got != "second" {
			t.Errorf("%s with a field = %q, %v, want second", scheme, got, err)
		}
		if got, err := r.Resolve(scheme + "://name"); err != nil || got != document {
			t.Errorf("%s without a field = %q, %v, want the whole secret", scheme, got, err)
		}
		if got, err := r.Resolve(scheme + "://name#three"); err == nil {
			t.Errorf("%s with an unknown field = %q, want an error", scheme, got)
		}
	}
	for scheme, r := range resolvers("plain") {
		if _, err := r.Resolve(scheme + "://name#two"); err == nil || strings.Contains(err.Error(), "plain") {
			t.Errorf("%s with a field of a plain secret = %v, want an error that does not quote it", scheme, err)
		}
	}
}

// AWS refuses temporary credentials without their session token.
func TestAWSSendsTheSessionTokenOfItsCredentials(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test-id")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test-value")
	t.Setenv("AWS_SESSION_TOKEN", "test-session")
	for name, tc := range map[string]struct {
		cfg  AWSConfig
		want string
	}{
		"from the environment":         {AWSConfig{}, "test-session"},
		"the config's own, unaffected": {AWSConfig{AccessKeyID: "other-id", SecretAccessKey: "other-value"}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			b, err := NewAWSBackend(tc.cfg)
			if err != nil {
				t.Fatal(err)
			}
			var sent http.Request
			b.client = answers(`{"SecretString":"s"}`, &sent)
			if _, err := b.Resolve("aws-sm://name"); err != nil {
				t.Fatal(err)
			}
			if got := sent.Header.Get("X-Amz-Security-Token"); got != tc.want {
				t.Errorf("session token = %q, want %q", got, tc.want)
			}
			if signed := strings.Contains(sent.Header.Get("Authorization"), "x-amz-security-token"); signed != (tc.want != "") {
				t.Errorf("the token is signed: %v", signed)
			}
		})
	}
}
