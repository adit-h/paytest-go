package scenario

import (
	"strings"
	"testing"
	"time"
)

func TestOutOfOrderPasses(t *testing.T) {
	outcome := runAgainst(t, "out-of-order", newFake(faults{}), time.Second)

	if !outcome.Passed {
		t.Errorf("outcome = %+v", outcome)
	}
}

func TestOutOfOrderFailsWhenFinalStatusIsOverwritten(t *testing.T) {
	outcome := runAgainst(t, "out-of-order", newFake(faults{overwritesFinalStatus: true}), time.Second)

	if outcome.Passed {
		t.Fatalf("outcome = %+v, want FAIL", outcome)
	}
	for _, want := range []string{"status pending", "status failed"} {
		if !strings.Contains(outcome.Actual, want) {
			t.Errorf("actual = %q, want it to contain %q", outcome.Actual, want)
		}
	}
}
