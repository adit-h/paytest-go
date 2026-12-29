package scenario

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"paytest-go/tester/internal/webhook"
)

const testSecret = "test-only-secret"

// faults are the ways the fake receiver can be broken. The zero value is correct.
type faults struct {
	noDuplicateProtection bool
	acceptsBadSignatures  bool
	overwritesFinalStatus bool
	losesAnUpdate         bool
}

// fakeReceiver follows the HTTP contract in memory, apart from its faults.
type fakeReceiver struct {
	faults   faults
	mu       sync.Mutex
	events   map[string]webhook.Event
	payments map[string]webhook.PaymentState
	lost     bool
}

func (f *fakeReceiver) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if id, ok := cutPayment(r); ok {
		state, found := f.payments[id]
		if !found {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(state)
		return
	}

	body, _ := io.ReadAll(r.Body)
	if !f.faults.acceptsBadSignatures && r.Header.Get("X-Signature") != webhook.Sign([]byte(testSecret), body) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var event webhook.Event
	if json.Unmarshal(body, &event) != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	f.apply(event)
}

func (f *fakeReceiver) apply(event webhook.Event) {
	if !f.faults.noDuplicateProtection {
		if _, seen := f.events[event.EventID]; seen {
			return
		}
		f.events[event.EventID] = event
	}

	state, found := f.payments[event.PaymentID]
	creditAgain := f.faults.noDuplicateProtection && state.Status == webhook.StatusPaid && event.Status == webhook.StatusPaid
	if found && state.Status != webhook.StatusPending && !creditAgain && !f.faults.overwritesFinalStatus {
		return
	}
	state.PaymentID, state.Status = event.PaymentID, event.Status
	if event.Status == webhook.StatusPaid {
		state.TotalCredited += event.Amount
	}
	if f.faults.losesAnUpdate && !f.lost {
		f.lost = true // acknowledged but never stored
		return
	}
	f.payments[event.PaymentID] = state
}

func cutPayment(r *http.Request) (string, bool) {
	const prefix = "/payments/"
	if r.Method != http.MethodGet || len(r.URL.Path) <= len(prefix) {
		return "", false
	}
	return r.URL.Path[len(prefix):], true
}

func newFake(f faults) *fakeReceiver {
	return &fakeReceiver{faults: f, events: map[string]webhook.Event{}, payments: map[string]webhook.PaymentState{}}
}

// runAgainst runs the named scenario against handler.
func runAgainst(t *testing.T, name string, handler http.Handler, timeout time.Duration) Outcome {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	for _, s := range All {
		if s.Name == name {
			return s.Run(context.Background(), webhook.NewClient(server.URL, timeout), []byte(testSecret))
		}
	}
	t.Fatalf("no scenario named %q", name)
	return Outcome{}
}
