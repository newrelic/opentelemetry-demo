package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNerdGraphNRQL(t *testing.T) {
	var gotKey, gotQuery string
	var gotAccounts []any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("API-Key")
		var body struct {
			Variables map[string]any `json:"variables"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotQuery, _ = body.Variables["nrql"].(string)
		gotAccounts, _ = body.Variables["accounts"].([]any)
		_, _ = w.Write([]byte(`{"data":{"actor":{"nrql":{"results":[{"count":3}]}}}}`))
	}))
	defer srv.Close()

	ng := &nerdGraph{url: srv.URL, apiKey: "NRAK-test", accountID: 42, client: srv.Client()}
	results, err := ng.nrql("SELECT 1")
	if err != nil {
		t.Fatal(err)
	}
	if gotKey != "NRAK-test" || gotQuery != "SELECT 1" || len(gotAccounts) != 1 || gotAccounts[0].(float64) != 42 {
		t.Errorf("unexpected request: key=%q query=%q accounts=%v", gotKey, gotQuery, gotAccounts)
	}
	if !countAbove0(results) {
		t.Errorf("expected a positive count in %v", results)
	}
}

func TestNerdGraphErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
		want   string
	}{
		"http status":    {http.StatusForbidden, ``, "HTTP 403"},
		"graphql errors": {http.StatusOK, `{"errors":[{"message":"bad key"},{"message":"bad account"}]}`, "bad key; bad account"},
		"bad json":       {http.StatusOK, `not json`, "decoding"},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			ng := &nerdGraph{url: srv.URL, client: srv.Client()}
			if _, err := ng.nrql("SELECT 1"); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want an error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestChecks(t *testing.T) {
	if countAbove0(nil) || countAbove0([]map[string]any{{"count": 0.0}}) || !countAbove0([]map[string]any{{"count": 2.0}}) {
		t.Error("countAbove0 is wrong")
	}
	services := nrqlChecks[3]
	many := make([]map[string]any, 10)
	for i := range many {
		many[i] = map[string]any{"count": 5.0}
	}
	if !services.pass(many) || services.pass(many[:9]) {
		t.Error("the service check needs 10 services")
	}
	many[4]["count"] = 0.0
	if services.pass(many) {
		t.Error("a service without spans must fail the check")
	}
}

// nrqlServer answers every NRQL query with a passing result, except while
// failFirst is above zero: then the check for GET spans gets no data.
func nrqlServer(t *testing.T, failFirst int32) (url string, requests *atomic.Int32) {
	t.Helper()
	requests = &atomic.Int32{}
	failures := &atomic.Int32{}
	failures.Store(failFirst)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		var body struct {
			Variables map[string]any `json:"variables"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		query, _ := body.Variables["nrql"].(string)
		var results string
		switch {
		case strings.Contains(query, "FACET"):
			results = strings.TrimSuffix(strings.Repeat(`{"count":5},`, 10), ",")
		case strings.Contains(query, "name = 'GET'") && failures.Add(-1) >= 0:
			results = `{"count":0}`
		default:
			results = `{"count":1}`
		}
		_, _ = w.Write([]byte(`{"data":{"actor":{"nrql":{"results":[` + results + `]}}}}`))
	}))
	t.Cleanup(srv.Close)

	original := nerdGraphURLs["US"]
	nerdGraphURLs["US"] = srv.URL
	t.Cleanup(func() { nerdGraphURLs["US"] = original })
	return srv.URL, requests
}

func fastRetries(t *testing.T, attempts int) {
	t.Helper()
	oldAttempts, oldWait := nrqlAttempts, nrqlRetryWait
	nrqlAttempts, nrqlRetryWait = attempts, time.Millisecond
	t.Cleanup(func() { nrqlAttempts, nrqlRetryWait = oldAttempts, oldWait })
}

func validateSession(t *testing.T, dryRun bool) *session {
	t.Helper()
	clearNREnv(t)
	t.Setenv(apiKeySetting.Env, "NRAK-"+strings.Repeat("A", 27))
	t.Setenv(accountIDSetting.Env, "42")
	s := newTestSession(t, newTestCmd(apiKeySetting, accountIDSetting))
	s.run.DryRun = dryRun
	return s
}

func TestValidateNewRelicPasses(t *testing.T) {
	_, requests := nrqlServer(t, 0)
	fastRetries(t, 3)
	if err := validateNewRelic(validateSession(t, false)); err != nil {
		t.Fatal(err)
	}
	if got := requests.Load(); got != int32(len(nrqlChecks)) {
		t.Errorf("made %d requests, want one per check (%d)", got, len(nrqlChecks))
	}
}

func TestValidateNewRelicRetriesUntilDataArrives(t *testing.T) {
	_, requests := nrqlServer(t, 2)
	fastRetries(t, 5)
	if err := validateNewRelic(validateSession(t, false)); err != nil {
		t.Fatal(err)
	}
	if got, want := requests.Load(), int32(len(nrqlChecks)+2); got != want {
		t.Errorf("made %d requests, want %d (every check once, and 2 retries)", got, want)
	}
}

func TestValidateNewRelicFailsAfterTheAttempts(t *testing.T) {
	_, requests := nrqlServer(t, 100)
	fastRetries(t, 3)
	err := validateNewRelic(validateSession(t, false))
	if err == nil || !strings.Contains(err.Error(), "validation failed") || !strings.Contains(err.Error(), "after 3 attempts") {
		t.Fatalf("error = %v, want a validation failure after 3 attempts", err)
	}
	if got := requests.Load(); got != 3 {
		t.Errorf("made %d requests, want 3 (the first check only)", got)
	}
}

func TestValidateNewRelicDryRunMakesNoRequests(t *testing.T) {
	_, requests := nrqlServer(t, 0)
	if err := validateNewRelic(validateSession(t, true)); err != nil {
		t.Fatal(err)
	}
	if got := requests.Load(); got != 0 {
		t.Errorf("made %d requests in a dry run, want none", got)
	}
}

func TestValidateDeployment(t *testing.T) {
	t.Run("asks for the credentials before waiting", func(t *testing.T) {
		clearNREnv(t)
		s := newTestSession(t, newTestCmd(apiKeySetting, accountIDSetting))
		waited := false
		err := validateDeployment(func(*session) error { waited = true; return nil })(s)
		if err == nil || !strings.Contains(err.Error(), "--api-key") {
			t.Errorf("error = %v, want one naming --api-key", err)
		}
		if waited {
			t.Error("waited for the deployment before the credentials were checked")
		}
	})
	t.Run("waits once and then checks New Relic", func(t *testing.T) {
		_, requests := nrqlServer(t, 0)
		waits := 0
		err := validateDeployment(func(*session) error { waits++; return nil })(validateSession(t, true))
		if err != nil {
			t.Fatal(err)
		}
		if waits != 1 {
			t.Errorf("waited %d times, want 1", waits)
		}
		if got := requests.Load(); got != 0 {
			t.Errorf("made %d requests in a dry run, want none", got)
		}
	})
	t.Run("returns the wait error without checking New Relic", func(t *testing.T) {
		_, requests := nrqlServer(t, 0)
		boom := errors.New("pods are not running")
		err := validateDeployment(func(*session) error { return boom })(validateSession(t, false))
		if !errors.Is(err, boom) {
			t.Errorf("error = %v, want %v", err, boom)
		}
		if got := requests.Load(); got != 0 {
			t.Errorf("made %d requests after the wait failed, want none", got)
		}
	})
}
