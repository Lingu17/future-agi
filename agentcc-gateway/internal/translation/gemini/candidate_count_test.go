package gemini_test

import (
	"slices"
	"strconv"
	"testing"
)

// The translated answer has one candidate, so more must not be asked, and paid, for.
func TestCandidateCountAsksForOneAnswer(t *testing.T) {
	for count, dropped := range map[int]bool{1: false, 2: true, 8: true} {
		body := `{"contents":[{"role":"user","parts":[{"text":"hi"}]}],"generationConfig":{"candidateCount":` + strconv.Itoa(count) + `}}`
		req, drops, err := translator().RequestToCanonical([]byte(body))
		if err != nil {
			t.Fatal(err)
		}
		if req.N != nil && *req.N > 1 {
			t.Errorf("candidateCount %d: n = %d", count, *req.N)
		}
		if slices.Contains(drops, "candidate_count_unsupported") != dropped {
			t.Errorf("candidateCount %d: drops = %v", count, drops)
		}
	}
}
