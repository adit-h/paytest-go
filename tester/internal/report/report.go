// Package report writes scenario results.
package report

import (
	"fmt"
	"io"
	"time"
)

// Result is the outcome of one scenario.
type Result struct {
	Name     string
	Passed   bool
	Expected string
	Actual   string
	Duration time.Duration
}

// Write prints one result.
func Write(w io.Writer, r Result) {
	verdict := "FAIL"
	if r.Passed {
		verdict = "PASS"
	}
	fmt.Fprintf(w, "%s  %s  (%.2fs)\n      expected: %s\n      actual:   %s\n",
		verdict, r.Name, r.Duration.Seconds(), r.Expected, r.Actual)
}

// Summary prints the totals that follow the results.
func Summary(w io.Writer, passed, failed int) {
	fmt.Fprintf(w, "\n%d passed, %d failed\n", passed, failed)
}
