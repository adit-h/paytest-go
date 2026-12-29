package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client talks to one receiver. It is safe for concurrent use and never retries.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient returns a client whose requests each take at most timeout.
func NewClient(baseURL string, timeout time.Duration) *Client {
	// A new HTTP/1.1 connection for each request, because Go can resend a request
	// by itself on a reused one. One send must be one delivery.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true
	transport.Protocols = new(http.Protocols)
	transport.Protocols.SetHTTP1(true)

	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http: &http.Client{
			Timeout:   timeout,
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Send delivers body once and returns the response status. An empty signature
// sends no X-Signature header.
func (c *Client) Send(ctx context.Context, body []byte, signature string) (int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/webhooks/payment", bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	request.Header.Set("Content-Type", "application/json")
	if signature != "" {
		request.Header.Set("X-Signature", signature)
	}
	response, err := c.http.Do(request)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	return response.StatusCode, nil
}

// Payment reads the state of a payment. The state is filled in only when the
// returned status is 200; other statuses, such as 404, are not errors.
func (c *Client) Payment(ctx context.Context, paymentID string) (PaymentState, int, error) {
	var state PaymentState
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/payments/"+url.PathEscape(paymentID), nil)
	if err != nil {
		return state, 0, err
	}
	response, err := c.http.Do(request)
	if err != nil {
		return state, 0, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return state, response.StatusCode, nil
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&state); err != nil {
		return PaymentState{}, response.StatusCode, fmt.Errorf("unreadable payment state: %w", err)
	}
	return state, response.StatusCode, nil
}
