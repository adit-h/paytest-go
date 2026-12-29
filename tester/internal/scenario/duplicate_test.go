package scenario

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestDuplicatePasses(t *testing.T) {
	outcome := runAgainst(t, "duplicate", newFake(faults{}), time.Second)

	if !outcome.Passed || outcome.Expected != outcome.Actual {
		t.Errorf("outcome = %+v", outcome)
	}
}

func TestDuplicateFailsWithoutProtection(t *testing.T) {
	outcome := runAgainst(t, "duplicate", newFake(faults{noDuplicateProtection: true}), time.Second)

	if outcome.Passed {
		t.Fatalf("outcome = %+v, want FAIL", outcome)
	}
	// Credited twice after the redelivery and ten times after the concurrent sends.
	for _, total := range []string{"total_credited 3000", "15000"} {
		if !strings.Contains(outcome.Actual, total) {
			t.Errorf("actual = %q, want it to contain %q", outcome.Actual, total)
		}
	}
}

func TestDuplicateFailsOnUnexpectedStatus(t *testing.T) {
	broken := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	outcome := runAgainst(t, "duplicate", broken, time.Second)

	if outcome.Passed || !strings.Contains(outcome.Actual, "500") {
		t.Errorf("outcome = %+v, want FAIL naming status 500", outcome)
	}
}

func TestDuplicateFailsOnTimeout(t *testing.T) {
	// The handler returns by itself: closing the server waits for it.
	slow := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { time.Sleep(200 * time.Millisecond) })

	outcome := runAgainst(t, "duplicate", slow, 50*time.Millisecond)

	if outcome.Passed || !strings.Contains(outcome.Actual, "Timeout") {
		t.Errorf("outcome = %+v, want FAIL naming the timeout", outcome)
	}
}
