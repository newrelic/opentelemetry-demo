package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var nerdGraphURLs = map[string]string{
	"US": "https://api.newrelic.com/graphql",
	"EU": "https://api.eu.newrelic.com/graphql",
	"JP": "https://api.jp.newrelic.com/graphql",
}

const demoSpans = "FROM Span SELECT count(*) WHERE instrumentation.provider = 'opentelemetry' AND service.namespace = 'opentelemetry-demo'"

var (
	nrqlAttempts  = 36
	nrqlRetryWait = 5 * time.Second
)

type nrqlCheck struct {
	name  string
	query string
	pass  func([]map[string]any) bool
}

func countAbove0(results []map[string]any) bool {
	if len(results) != 1 {
		return false
	}
	count, ok := results[0]["count"].(float64)
	return ok && count > 0
}

var nrqlChecks = []nrqlCheck{
	{"GET spans from frontend",
		demoSpans + " AND entity.name = 'frontend' AND name = 'GET' SINCE 3 minutes ago", countAbove0},
	{"AddItem spans from cart",
		demoSpans + " AND entity.name = 'cart' AND name = 'POST /oteldemo.CartService/AddItem' SINCE 3 minutes ago", countAbove0},
	{"GetProduct spans from product-catalog",
		demoSpans + " AND entity.name = 'product-catalog' AND name = 'oteldemo.ProductCatalogService/GetProduct' SINCE 3 minutes ago", countAbove0},
	{"spans from at least 10 services",
		demoSpans + " FACET service.name SINCE 3 minutes ago LIMIT MAX",
		func(results []map[string]any) bool {
			if len(results) < 10 {
				return false
			}
			for _, r := range results {
				if c, ok := r["count"].(float64); !ok || c < 1 {
					return false
				}
			}
			return true
		}},
}

type nerdGraph struct {
	url, apiKey string
	accountID   uint64
	client      *http.Client
}

type transientError struct{ error }

func (e transientError) Unwrap() error { return e.error }

func (n *nerdGraph) nrql(query string) ([]map[string]any, error) {
	body, _ := json.Marshal(map[string]any{
		"query":     "query($nrql: Nrql!, $accounts: [Int!]!) { actor { nrql(query: $nrql, accounts: $accounts) { results } } }",
		"variables": map[string]any{"nrql": query, "accounts": []uint64{n.accountID}},
	})
	req, err := http.NewRequest(http.MethodPost, n.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("API-Key", n.apiKey)
	resp, err := n.client.Do(req)
	if err != nil {
		return nil, transientError{err}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("NerdGraph returned HTTP %d", resp.StatusCode)
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError {
			return nil, transientError{err}
		}
		return nil, err
	}
	var out struct {
		Data struct {
			Actor struct {
				Nrql struct {
					Results []map[string]any `json:"results"`
				} `json:"nrql"`
			} `json:"actor"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decoding the NerdGraph response: %w", err)
	}
	if len(out.Errors) > 0 {
		msgs := make([]string, len(out.Errors))
		for i, e := range out.Errors {
			msgs[i] = e.Message
		}
		return nil, fmt.Errorf("NerdGraph errors: %s", strings.Join(msgs, "; "))
	}
	return out.Data.Actor.Nrql.Results, nil
}

func validateNewRelic(s *session) error {
	region, err := s.region()
	if err != nil {
		return err
	}
	apiKey, err := s.require(apiKeySetting)
	if err != nil {
		return err
	}
	accountID, err := s.require(accountIDSetting)
	if err != nil {
		return err
	}
	id, err := strconv.ParseUint(accountID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid account ID %q: %w", accountID, err)
	}

	if s.run.DryRun {
		step("Would run %d NRQL checks against account %s", len(nrqlChecks), accountID)
		return nil
	}

	ng := &nerdGraph{url: nerdGraphURLs[region], apiKey: apiKey, accountID: id, client: &http.Client{Timeout: 30 * time.Second}}
	attempts := nrqlAttempts
	step("Checking for the demo's telemetry in New Relic account %s", accountID)
	for _, c := range nrqlChecks {
		passed := false
		var lastErr error
		for attempt := 1; attempt <= attempts && !passed; attempt++ {
			results, err := ng.nrql(c.query)
			var transient transientError
			if err != nil && !errors.As(err, &transient) {
				return err
			}
			lastErr = err
			if err == nil {
				passed = c.pass(results)
			}
			if !passed && attempt < attempts {
				reason := "not found yet"
				if err != nil {
					reason = fmt.Sprintf("couldn't query New Relic: %v", err)
				}
				fmt.Printf("  %s: %s (attempt %d of %d), retrying in %s...\n", c.name, reason, attempt, attempts, nrqlRetryWait)
				time.Sleep(nrqlRetryWait)
			}
		}
		if lastErr != nil {
			return fmt.Errorf("validation failed: couldn't check %s in New Relic after %d attempts: %w", c.name, attempts, lastErr)
		}
		if !passed {
			return fmt.Errorf("validation failed: no %s in New Relic after %d attempts", c.name, attempts)
		}
		fmt.Printf("  %s✓%s %s\n", colorGreen, colorReset, c.name)
	}
	step("The OpenTelemetry Demo is reporting to New Relic.")
	return nil
}

func validateDeployment(wait func(*session) error) func(*session) error {
	return func(s *session) error {
		// Ask for the credentials before waiting, not after.
		if _, err := s.require(apiKeySetting); err != nil {
			return err
		}
		if _, err := s.require(accountIDSetting); err != nil {
			return err
		}
		if err := wait(s); err != nil {
			return err
		}
		if !s.run.DryRun {
			fmt.Println("Pausing 30 seconds to let data reach New Relic...")
			time.Sleep(30 * time.Second)
		}
		return validateNewRelic(s)
	}
}
