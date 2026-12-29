// Package webhook builds, signs and sends payment events as a payment provider would.
package webhook

import (
	"crypto/rand"
	"time"
)

// Status is the state of a payment.
type Status string

// The statuses in the HTTP contract.
const (
	StatusPending Status = "pending"
	StatusPaid    Status = "paid"
	StatusFailed  Status = "failed"
)

// Event is one notification from the provider.
type Event struct {
	EventID    string    `json:"event_id"`
	PaymentID  string    `json:"payment_id"`
	Status     Status    `json:"status"`
	Amount     int64     `json:"amount"`
	Currency   string    `json:"currency"`
	OccurredAt time.Time `json:"occurred_at"`
}

// PaymentState is the stored state of one payment, as the receiver reports it.
type PaymentState struct {
	PaymentID     string `json:"payment_id"`
	Status        Status `json:"status"`
	TotalCredited int64  `json:"total_credited"`
}

// NewEventID returns an event ID that no earlier run has used.
func NewEventID() string { return "evt_" + rand.Text() }

// NewPaymentID returns a payment ID that no earlier run has used.
func NewPaymentID() string { return "pay_" + rand.Text() }
