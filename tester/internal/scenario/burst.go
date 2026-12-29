package scenario

import (
	"context"
	"fmt"
	"net/http"

	"paytest-go/tester/internal/webhook"
)

const burstSize = 50

// burst checks that many different events arriving together are each credited once.
func burst(ctx context.Context, client *webhook.Client, secret []byte) Outcome {
	events := make([]webhook.Event, burstSize)
	for i := range events {
		events[i] = newEvent(webhook.NewPaymentID(), webhook.StatusPaid)
	}
	deliveries := sendTogether(ctx, client, secret, events)

	missing, wrong := 0, 0
	for _, event := range events {
		state, status, err := client.Payment(ctx, event.PaymentID)
		switch {
		case err != nil || status != http.StatusOK:
			missing++
		case state.Status != webhook.StatusPaid || state.TotalCredited != amount:
			wrong++
		}
	}

	const format = "%s; %d missing and %d wrongly credited of %d payments"
	return outcome(
		fmt.Sprintf(format, "status 200 for every delivery", 0, 0, burstSize),
		fmt.Sprintf(format, describeDeliveries(deliveries), missing, wrong, burstSize),
	)
}
