package scenario

import (
	"context"
	"fmt"
	"slices"

	"paytest-go/tester/internal/webhook"
)

const simultaneous = 10

// duplicate checks that a redelivered event never credits twice, both when it is
// sent again later and when copies arrive together.
func duplicate(ctx context.Context, client *webhook.Client, secret []byte) Outcome {
	again := newEvent(webhook.NewPaymentID(), webhook.StatusPaid)
	deliveries := []delivery{
		deliver(ctx, client, secret, again),
		deliver(ctx, client, secret, again),
	}
	afterRedelivery := describeState(ctx, client, again.PaymentID, webhook.StatusPaid)

	together := newEvent(webhook.NewPaymentID(), webhook.StatusPaid)
	deliveries = append(deliveries, sendTogether(ctx, client, secret, slices.Repeat([]webhook.Event{together}, simultaneous))...)
	afterTogether := describeState(ctx, client, together.PaymentID, webhook.StatusPaid)

	const format = "%s; %s after a redelivery and %s after %d identical sends at once"
	credited := fmt.Sprintf("total_credited %d", amount)
	return outcome(
		fmt.Sprintf(format, "status 200 for every delivery", credited, credited, simultaneous),
		fmt.Sprintf(format, describeDeliveries(deliveries), afterRedelivery, afterTogether, simultaneous),
	)
}
