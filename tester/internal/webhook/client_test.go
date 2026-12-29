package webhook

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestSendPostsBodyAndSignatureOnce(t *testing.T) {
	var hits atomic.Int32
	var gotPath, gotSignature, gotBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		body, _ := io.ReadAll(r.Body)
		gotPath, gotSignature, gotBody = r.Method+" "+r.URL.Path, r.Header.Get("X-Signature"), string(body)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	status, err := NewClient(server.URL+"/", time.Second).Send(context.Background(), []byte(`{"a":1}`), "abc")

	if err != nil || status != http.StatusInternalServerError {
		t.Fatalf("Send() = %d, %v", status, err)
	}
	if hits.Load() != 1 {
		t.Errorf("server hit %d times, want 1", hits.Load())
	}
	if gotPath != "POST /webhooks/payment" || gotSignature != "abc" || gotBody != `{"a":1}` {
		t.Errorf("got %q, signature %q, body %q", gotPath, gotSignature, gotBody)
	}
}

func TestSendWithoutSignatureOmitsHeader(t *testing.T) {
	var present bool
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, present = r.Header["X-Signature"]
	}))
	defer server.Close()

	if _, err := NewClient(server.URL, time.Second).Send(context.Background(), []byte(`{}`), ""); err != nil {
		t.Fatal(err)
	}
	if present {
		t.Error("X-Signature header was sent")
	}
}

func TestSendTimesOut(t *testing.T) {
	release := make(chan struct{})
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		hits.Add(1)
		<-release
	}))
	defer server.Close()
	defer close(release)

	_, err := NewClient(server.URL, 50*time.Millisecond).Send(context.Background(), []byte(`{}`), "")

	if err == nil {
		t.Fatal("Send() succeeded, want a timeout")
	}
	if hits.Load() != 1 {
		t.Errorf("server hit %d times, want 1", hits.Load())
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
	}))
	defer server.Close()

	status, err := NewClient(server.URL, time.Second).Send(context.Background(), []byte(`{}`), "")

	if err != nil || status != http.StatusTemporaryRedirect || hits.Load() != 1 {
		t.Errorf("Send() = %d, %v after %d hits", status, err, hits.Load())
	}
}

func TestPayment(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/payments/pay_1" {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, `{"payment_id":"pay_1","status":"paid","total_credited":1500}`)
	}))
	defer server.Close()
	client := NewClient(server.URL, time.Second)

	state, status, err := client.Payment(context.Background(), "pay_1")
	want := PaymentState{PaymentID: "pay_1", Status: StatusPaid, TotalCredited: 1500}
	if err != nil || status != http.StatusOK || state != want {
		t.Errorf("Payment() = %+v, %d, %v", state, status, err)
	}

	_, status, err = client.Payment(context.Background(), "pay_unknown")
	if err != nil || status != http.StatusNotFound {
		t.Errorf("unknown payment: status %d, %v", status, err)
	}
}
