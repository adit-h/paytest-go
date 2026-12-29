// Package scenario holds the delivery faults the tester checks a receiver for.
package scenario

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"paytest-go/tester/internal/webhook"
)

// Outcome is what a scenario found. Expected and Actual are equal when it passes.
type Outcome struct {
	Passed   bool
	Expected string
	Actual   string
}

// Scenario is one named check.
type Scenario struct {
	Name string
	Run  func(ctx context.Context, client *webhook.Client, secret []byte) Outcome
}

// All lists the scenarios in the order they run.
var All = []Scenario{
	{Name: "duplicate", Run: duplicate},
	{Name: "signature", Run: signature},
	{Name: "out-of-order", Run: outOfOrder},
	{Name: "burst", Run: burst},
}

const amount = 1500

func newEvent(paymentID string, status webhook.Status) webhook.Event {
	return webhook.Event{
		EventID:    webhook.NewEventID(),
		PaymentID:  paymentID,
		Status:     status,
		Amount:     amount,
		Currency:   "USD",
		OccurredAt: time.Now().UTC().Truncate(time.Second),
	}
}

// delivery is the answer to one send.
type delivery struct {
	status int
	err    error
}

// Deliver signs event with secret and sends it once.
func Deliver(ctx context.Context, client *webhook.Client, secret []byte, event webhook.Event) (int, error) {
	body, err := json.Marshal(event)
	if err != nil {
		return 0, err
	}
	return client.Send(ctx, body, webhook.Sign(secret, body))
}

func deliver(ctx context.Context, client *webhook.Client, secret []byte, event webhook.Event) delivery {
	status, err := Deliver(ctx, client, secret, event)
	return delivery{status, err}
}

// sendTogether delivers the events at once: every goroutine waits at a gate that
// opens when all have started, so that the requests overlap.
func sendTogether(ctx context.Context, client *webhook.Client, secret []byte, events []webhook.Event) []delivery {
	deliveries := make([]delivery, len(events))
	gate := make(chan struct{})
	var wg sync.WaitGroup
	for i, event := range events {
		wg.Go(func() {
			<-gate
			deliveries[i] = deliver(ctx, client, secret, event)
		})
	}
	close(gate)
	wg.Wait()
	return deliveries
}

// describeDeliveries says what answers came back, in the words of the expected result.
func describeDeliveries(deliveries []delivery) string {
	var problems []string
	counts := map[string]int{}
	for _, d := range deliveries {
		var problem string
		switch {
		case d.err != nil:
			problem = d.err.Error()
		case d.status != http.StatusOK:
			problem = fmt.Sprintf("status %d", d.status)
		default:
			continue
		}
		if counts[problem] == 0 {
			problems = append(problems, problem)
		}
		counts[problem]++
	}
	if len(problems) == 0 {
		return "status 200 for every delivery"
	}
	slices.Sort(problems)
	for i, problem := range problems {
		problems[i] = fmt.Sprintf("%s for %d of %d deliveries", problem, counts[problem], len(deliveries))
	}
	return strings.Join(problems, ", ")
}

// describeState reads a payment and says what it holds. The status is named only
// when it differs from want.
func describeState(ctx context.Context, client *webhook.Client, paymentID string, want webhook.Status) string {
	state, status, err := client.Payment(ctx, paymentID)
	switch {
	case err != nil:
		return "state read failed: " + err.Error()
	case status != http.StatusOK:
		return fmt.Sprintf("state read got status %d", status)
	case state.Status != want:
		return fmt.Sprintf("status %s, total_credited %d", state.Status, state.TotalCredited)
	default:
		return fmt.Sprintf("total_credited %d", state.TotalCredited)
	}
}

func outcome(expected, actual string) Outcome {
	return Outcome{Passed: expected == actual, Expected: expected, Actual: actual}
}
