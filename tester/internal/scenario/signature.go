package scenario

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"paytest-go/tester/internal/webhook"
)

// signature checks that forged and altered events are refused and have no effect.
func signature(ctx context.Context, client *webhook.Client, secret []byte) Outcome {
	forgeries := []struct {
		name string
		// forge returns the body to send and the signature to send with it.
		forge func(event webhook.Event, body []byte) ([]byte, string, error)
	}{
		{"wrong secret", func(_ webhook.Event, body []byte) ([]byte, string, error) {
			return body, webhook.Sign(append(slices.Clone(secret), "-wrong"...), body), nil
		}},
		{"no signature", func(_ webhook.Event, body []byte) ([]byte, string, error) {
			return body, "", nil
		}},
		{"changed body", func(event webhook.Event, body []byte) ([]byte, string, error) {
			signed := webhook.Sign(secret, body)
			event.Amount *= 10
			changed, err := json.Marshal(event)
			return changed, signed, err
		}},
	}

	var expected, actual []string
	for _, forgery := range forgeries {
		event := newEvent(webhook.NewPaymentID(), webhook.StatusPaid)
		expected = append(expected, forgery.name+": status 401, no payment")

		body, err := json.Marshal(event)
		var signed string
		if err == nil {
			body, signed, err = forgery.forge(event, body)
		}
		var status int
		if err == nil {
			status, err = client.Send(ctx, body, signed)
		}
		answer := fmt.Sprintf("status %d", status)
		if err != nil {
			answer = err.Error()
		}
		actual = append(actual, fmt.Sprintf("%s: %s, %s", forgery.name, answer, describeAbsence(ctx, client, event.PaymentID)))
	}
	return outcome(strings.Join(expected, "; "), strings.Join(actual, "; "))
}

// describeAbsence says whether a payment exists, which it must not after a forgery.
func describeAbsence(ctx context.Context, client *webhook.Client, paymentID string) string {
	state, status, err := client.Payment(ctx, paymentID)
	switch {
	case err != nil:
		return "state read failed: " + err.Error()
	case status == http.StatusNotFound:
		return "no payment"
	case status != http.StatusOK:
		return fmt.Sprintf("state read got status %d", status)
	default:
		return fmt.Sprintf("payment %s, total_credited %d", state.Status, state.TotalCredited)
	}
}
