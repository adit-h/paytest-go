package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"paytest-go/tester/internal/webhook"
)

const secret = "cli-test-secret-value"

// receiver accepts correctly signed events. With creditEveryTime it credits
// duplicates, so the duplicate scenario fails.
func receiver(creditEveryTime bool) http.Handler {
	var mu sync.Mutex
	totals := map[string]int64{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if id, ok := strings.CutPrefix(r.URL.Path, "/payments/"); ok {
			json.NewEncoder(w).Encode(webhook.PaymentState{PaymentID: id, Status: webhook.StatusPaid, TotalCredited: totals[id]})
			return
		}
		body, _ := io.ReadAll(r.Body)
		if r.Header.Get("X-Signature") != webhook.Sign([]byte(secret), body) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var event webhook.Event
		json.Unmarshal(body, &event)
		if event.Status == webhook.StatusPaid && (creditEveryTime || totals[event.PaymentID] == 0) {
			totals[event.PaymentID] += event.Amount
		}
	})
}

func status(code int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) })
}

var signaturePattern = regexp.MustCompile(`[0-9a-f]{64}`)

// paytest runs the command and checks that nothing it printed leaks the secret.
func paytest(t *testing.T, env string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut strings.Builder
	getenv := func(name string) string {
		if name == "WEBHOOK_SECRET" {
			return env
		}
		return ""
	}
	code = run(context.Background(), args, getenv, &out, &errOut)
	all := out.String() + errOut.String()
	if env != "" && strings.Contains(all, env) {
		t.Errorf("output contains the secret:\n%s", all)
	}
	if signaturePattern.MatchString(all) {
		t.Errorf("output contains a signature:\n%s", all)
	}
	return code, out.String(), errOut.String()
}

func serve(t *testing.T, handler http.Handler) string {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server.URL
}

func TestExitZeroWhenScenariosPass(t *testing.T) {
	url := serve(t, receiver(false))

	code, stdout, stderr := paytest(t, secret, "-target", url, "-scenario", "duplicate")

	if code != 0 || !strings.Contains(stdout, "PASS  duplicate") || !strings.Contains(stdout, "1 passed, 0 failed") {
		t.Errorf("exit %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
}

func TestExitOneWhenAScenarioFails(t *testing.T) {
	url := serve(t, receiver(true))

	code, stdout, _ := paytest(t, secret, "-target", url, "-scenario", "duplicate")

	if code != 1 || !strings.Contains(stdout, "FAIL  duplicate") || !strings.Contains(stdout, "0 passed, 1 failed") {
		t.Errorf("exit %d\nstdout: %s", code, stdout)
	}
}

func TestExitTwoWhenItCannotRun(t *testing.T) {
	good := serve(t, receiver(false))
	closed := httptest.NewServer(status(http.StatusOK))
	closed.Close()
	release := make(chan struct{})
	slow := serve(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	t.Cleanup(func() { close(release) })

	tests := []struct {
		name string
		env  string
		args []string
		want string // part of the message on standard error
	}{
		{"bad option", secret, []string{"-nope"}, "-nope"},
		{"secret as an option", secret, []string{"-secret=" + secret}, "-secret"},
		{"extra argument", secret, []string{"-target", good, "extra"}, "unexpected argument"},
		{"unknown scenario", secret, []string{"-scenario", "nope"}, "all, duplicate"},
		{"missing secret", "", []string{"-target", good}, "WEBHOOK_SECRET"},
		{"bad target", secret, []string{"-target", "localhost:8080"}, "-target"},
		{"bad timeout", secret, []string{"-timeout", "0s"}, "-timeout"},
		{"unreachable", secret, []string{"-target", closed.URL}, "cannot reach"},
		{"wrong secret", "another-secret-value", []string{"-target", good}, "secret may be wrong"},
		{"pre-check 404", secret, []string{"-target", serve(t, status(http.StatusNotFound))}, "404"},
		{"pre-check timeout", secret, []string{"-target", slow, "-timeout", "50ms"}, "cannot reach"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := paytest(t, tt.env, tt.args...)

			if code != 2 || !strings.Contains(stderr, tt.want) {
				t.Errorf("exit %d, stderr %q, want exit 2 mentioning %q", code, stderr, tt.want)
			}
			if stdout != "" {
				t.Errorf("a scenario ran: %s", stdout)
			}
		})
	}
}
