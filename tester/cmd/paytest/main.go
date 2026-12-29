// Command paytest acts as a fake payment provider and reports whether a webhook
// receiver copes with unreliable delivery.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"slices"
	"strings"
	"time"

	"paytest-go/tester/internal/report"
	"paytest-go/tester/internal/scenario"
	"paytest-go/tester/internal/webhook"
)

// The exit codes in the command-line contract.
const (
	exitPassed    = 0
	exitFailed    = 1
	exitCannotRun = 2
)

const secretVariable = "WEBHOOK_SECRET"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// run is the whole program apart from the process: it returns the exit code.
func run(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	cannotRun := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "paytest: "+format+"\n", a...)
		return exitCannotRun
	}

	flags := flag.NewFlagSet("paytest", flag.ContinueOnError)
	flags.SetOutput(stderr)
	target := flags.String("target", "http://127.0.0.1:8080", "base URL of the receiver")
	name := flags.String("scenario", "all", "scenario to run: "+validNames())
	timeout := flags.Duration("timeout", 5*time.Second, "limit for each request")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitPassed
		}
		return exitCannotRun // flags has already said why
	}
	if flags.NArg() > 0 {
		return cannotRun("unexpected argument; all settings are options, see -help")
	}

	selected := scenario.All
	if *name != "all" {
		i := slices.IndexFunc(scenario.All, func(s scenario.Scenario) bool { return s.Name == *name })
		if i < 0 {
			return cannotRun("unknown scenario %q; valid names are %s", *name, validNames())
		}
		selected = scenario.All[i : i+1]
	}

	secret := []byte(getenv(secretVariable))
	if len(secret) == 0 {
		return cannotRun("the environment variable %s is missing or empty", secretVariable)
	}
	if u, err := url.Parse(*target); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return cannotRun("-target must be an http or https URL, such as http://127.0.0.1:8080")
	}
	if *timeout <= 0 {
		return cannotRun("-timeout must be more than zero")
	}

	client := webhook.NewClient(*target, *timeout)
	if err := preCheck(ctx, client, secret); err != nil {
		return cannotRun("%v", err)
	}

	passed, failed := 0, 0
	for _, s := range selected {
		start := time.Now()
		outcome := s.Run(ctx, client, secret)
		if ctx.Err() != nil {
			return cannotRun("interrupted")
		}
		report.Write(stdout, report.Result{
			Name:     s.Name,
			Passed:   outcome.Passed,
			Expected: outcome.Expected,
			Actual:   outcome.Actual,
			Duration: time.Since(start),
		})
		if outcome.Passed {
			passed++
		} else {
			failed++
		}
	}
	report.Summary(stdout, passed, failed)
	if failed > 0 {
		return exitFailed
	}
	return exitPassed
}

// preCheck sends one harmless event, so that a wrong secret or target gives one
// clear message instead of a failure in every scenario.
func preCheck(ctx context.Context, client *webhook.Client, secret []byte) error {
	status, err := scenario.Deliver(ctx, client, secret, webhook.Event{
		EventID:    webhook.NewEventID(),
		PaymentID:  webhook.NewPaymentID(),
		Status:     webhook.StatusPending,
		Amount:     1,
		Currency:   "USD",
		OccurredAt: time.Now().UTC().Truncate(time.Second),
	})
	switch {
	case err != nil:
		return fmt.Errorf("cannot reach the receiver: %w", err)
	case status == http.StatusUnauthorized:
		return fmt.Errorf("the receiver rejected a signed event (401): the shared secret may be wrong; check %s", secretVariable)
	case status != http.StatusOK:
		return fmt.Errorf("the pre-check event got status %d, not 200; check -target and the receiver", status)
	}
	return nil
}

func validNames() string {
	names := []string{"all"}
	for _, s := range scenario.All {
		names = append(names, s.Name)
	}
	return strings.Join(names, ", ")
}
