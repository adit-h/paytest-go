package report

import (
	"strings"
	"testing"
	"time"
)

func TestWrite(t *testing.T) {
	var out strings.Builder

	Write(&out, Result{Name: "duplicate", Passed: false, Expected: "total_credited 1500", Actual: "total_credited 3000", Duration: 210 * time.Millisecond})
	Write(&out, Result{Name: "burst", Passed: true, Expected: "e", Actual: "a", Duration: 2 * time.Second})
	Summary(&out, 1, 1)

	want := `FAIL  duplicate  (0.21s)
      expected: total_credited 1500
      actual:   total_credited 3000
PASS  burst  (2.00s)
      expected: e
      actual:   a

1 passed, 1 failed
`
	if out.String() != want {
		t.Errorf("output:\n%s\nwant:\n%s", out.String(), want)
	}
}
