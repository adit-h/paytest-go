package scenario

import (
	"strings"
	"testing"
	"time"
)

func TestBurstPasses(t *testing.T) {
	fake := newFake(faults{})

	outcome := runAgainst(t, "burst", fake, time.Second)

	if !outcome.Passed {
		t.Errorf("outcome = %+v", outcome)
	}
	if len(fake.payments) != 50 {
		t.Errorf("%d payments created, want 50", len(fake.payments))
	}
}

func TestBurstFailsWhenAnUpdateIsLost(t *testing.T) {
	outcome := runAgainst(t, "burst", newFake(faults{losesAnUpdate: true}), time.Second)

	if outcome.Passed || !strings.Contains(outcome.Actual, "1 missing and 0 wrongly credited of 50") {
		t.Errorf("outcome = %+v, want FAIL with one payment missing", outcome)
	}
}
