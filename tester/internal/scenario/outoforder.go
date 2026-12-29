package scenario

import (
	"context"
	"fmt"
	"strings"
	"time"

	"paytest-go/tester/internal/webhook"
)

// outOfOrder checks that an event arriving late never changes a final status.
func outOfOrder(ctx context.Context, client *webhook.Client, secret []byte) Outcome {
	var expected, actual []string
	for _, late := range []webhook.Status{webhook.StatusPending, webhook.StatusFailed} {
		paid := newEvent(webhook.NewPaymentID(), webhook.StatusPaid)
		after := newEvent(paid.PaymentID, late)
		if late == webhook.StatusPending {
			after.OccurredAt = paid.OccurredAt.Add(-time.Minute)
		}
		deliveries := []delivery{
			deliver(ctx, client, secret, paid),
			deliver(ctx, client, secret, after),
		}
		const format = "late %s: %s, %s"
		expected = append(expected, fmt.Sprintf(format, late, "status 200 for every delivery", fmt.Sprintf("total_credited %d", amount)))
		actual = append(actual, fmt.Sprintf(format, late, describeDeliveries(deliveries), describeState(ctx, client, paid.PaymentID, webhook.StatusPaid)))
	}
	return outcome(strings.Join(expected, "; "), strings.Join(actual, "; "))
}
