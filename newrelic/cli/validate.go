package main

import (
	"bytes"
	"encoding/json"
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
	accountID   int
	client      *http.Client
}

func (n *nerdGraph) nrql(query string) ([]map[string]any, error) {
	body, _ := json.Marshal(map[string]any{
		"query":     "query($nrql: Nrql!, $accounts: [Int!]!) { actor { nrql(query: $nrql, accounts: $accounts) { results } } }",
		"variables": map[string]any{"nrql": query, "accounts": []int{n.accountID}},
	})
	req, err := http.NewRequest(http.MethodPost, n.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("API-Key", n.apiKey)
	resp, err := n.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("NerdGraph returned HTTP %d", resp.StatusCode)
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

// validateNewRelic polls NRQL queries until the demo's telemetry shows up in
// New Relic.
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
	id, _ := strconv.Atoi(accountID)

	if s.run.DryRun {
		step("Would run %d NRQL checks against account %s", len(nrqlChecks), accountID)
		return nil
	}

	ng := &nerdGraph{url: nerdGraphURLs[region], apiKey: apiKey, accountID: id, client: &http.Client{Timeout: 30 * time.Second}}
	const attempts = 36
	step("Checking for the demo's telemetry in New Relic account %s", accountID)
	for _, c := range nrqlChecks {
		passed := false
		for attempt := 1; attempt <= attempts && !passed; attempt++ {
			results, err := ng.nrql(c.query)
			if err != nil {
				return err
			}
			if passed = c.pass(results); !passed && attempt < attempts {
				fmt.Printf("  %s: not found yet (attempt %d of %d), retrying in 5 seconds...\n", c.name, attempt, attempts)
				time.Sleep(5 * time.Second)
			}
		}
		if !passed {
			return fmt.Errorf("validation failed: no %s in New Relic after %d attempts", c.name, attempts)
		}
		fmt.Printf("  %s✓%s %s\n", colorGreen, colorReset, c.name)
	}
	step("The OpenTelemetry Demo is reporting to New Relic.")
	return nil
}

// validateDeployment waits for a deployment to come up, gives telemetry time
// to arrive, checks New Relic, and optionally removes the deployment.
func validateDeployment(wait, uninstall func(*session) error) func(*session) error {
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
		if err := validateNewRelic(s); err != nil {
			return err
		}
		if cleanup, _ := s.cmd.Flags().GetBool("cleanup"); cleanup {
			step("Validation succeeded, cleaning up")
			return uninstall(s)
		}
		return nil
	}
}
