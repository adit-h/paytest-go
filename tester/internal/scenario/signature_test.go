package scenario

import (
	"strings"
	"testing"
	"time"
)

func TestSignaturePasses(t *testing.T) {
	outcome := runAgainst(t, "signature", newFake(faults{}), time.Second)

	if !outcome.Passed {
		t.Errorf("outcome = %+v", outcome)
	}
}

func TestSignatureFailsWhenBadSignaturesAreAccepted(t *testing.T) {
	outcome := runAgainst(t, "signature", newFake(faults{acceptsBadSignatures: true}), time.Second)

	if outcome.Passed {
		t.Fatalf("outcome = %+v, want FAIL", outcome)
	}
	for _, name := range []string{"wrong secret", "no signature", "changed body"} {
		if !strings.Contains(outcome.Actual, name+": status 200, payment paid") {
			t.Errorf("actual = %q, want %q to be accepted", outcome.Actual, name)
		}
	}
}
