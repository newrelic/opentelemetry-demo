package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// browserApp holds the Browser application details, keyed by the
// NEW_RELIC_BROWSER_* environment variable names the frontend reads.
type browserApp map[string]string

func (b browserApp) complete() bool {
	for _, k := range browserKeys {
		if b[k] == "" {
			return false
		}
	}
	return true
}

// createBrowserApp applies the nr_browser module and returns the details of
// the Browser application from its outputs.
func createBrowserApp(s *session) (browserApp, error) {
	if err := checkTools("terraform", "curl", "jq"); err != nil {
		return nil, err
	}
	if err := s.confirmTerraform(); err != nil {
		return nil, err
	}
	vars, err := accountScopedVars(s, "")
	if err != nil {
		return nil, err
	}
	tf := s.terraform(moduleBrowser, vars)
	if err := tf.init(); err != nil {
		return nil, err
	}
	if err := tf.apply(); err != nil {
		return nil, err
	}
	return browserOutputs(tf)
}

func browserOutputs(tf *terraform) (browserApp, error) {
	licenseKey, err := tf.output("browser_license_key")
	if err != nil {
		return nil, err
	}
	tf.s.run.AddSecret(licenseKey)
	app := browserApp{"NEW_RELIC_BROWSER_LICENSE_KEY": licenseKey}
	if tf.s.run.DryRun {
		for _, k := range browserKeys[1:] {
			app[k] = "<" + k + ">"
		}
		return app, nil
	}

	jsConfig, err := tf.output("browser_js_config")
	if err != nil {
		return nil, err
	}
	var cfg struct {
		Info struct {
			AppID any `json:"applicationID"`
		} `json:"info"`
		LoaderConfig struct {
			AccountID any `json:"accountID"`
			TrustKey  any `json:"trustKey"`
			AgentID   any `json:"agentID"`
		} `json:"loader_config"`
	}
	if err := json.Unmarshal([]byte(jsConfig), &cfg); err != nil {
		return nil, fmt.Errorf("parsing the browser_js_config Terraform output: %w", err)
	}
	app["NEW_RELIC_BROWSER_APPLICATION_ID"] = formatID(cfg.Info.AppID)
	app["NEW_RELIC_BROWSER_ACCOUNT_ID"] = formatID(cfg.LoaderConfig.AccountID)
	app["NEW_RELIC_BROWSER_TRUST_KEY"] = formatID(cfg.LoaderConfig.TrustKey)
	app["NEW_RELIC_BROWSER_AGENT_ID"] = formatID(cfg.LoaderConfig.AgentID)
	if !app.complete() {
		return nil, fmt.Errorf("the nr_browser Terraform outputs are missing Browser application details")
	}
	return app, nil
}

// envBrowserApp returns the details of a Browser application the user
// provides with the NEW_RELIC_BROWSER_* environment variables, or nil unless
// all of them are set.
func envBrowserApp() browserApp {
	app := browserApp{}
	var missing []string
	for _, k := range browserKeys {
		if app[k] = os.Getenv(k); app[k] == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) == 0 {
		return app
	}
	if len(missing) < len(browserKeys) {
		fmt.Printf("Not using the Browser application in your environment: %s not set.\n", strings.Join(missing, ", "))
	}
	return nil
}

// ensureBrowserApp returns the Browser application details for a deployment:
// the user's own application from envBrowserApp, if any, or else the one in
// the nr_browser Terraform state, creating it if needed. They are never
// saved, so they can't go stale.
func ensureBrowserApp(s *session, own browserApp) (browserApp, error) {
	tf := s.terraform(moduleBrowser, nil)
	if app := own; app != nil {
		step("Using the Browser application from the NEW_RELIC_BROWSER_* environment variables")
		if tf.hasState() {
			fmt.Println("The Browser application created earlier with Terraform isn't used, and stays in New Relic.")
		}
		s.run.AddSecret(app["NEW_RELIC_BROWSER_LICENSE_KEY"])
		return app, nil
	}

	if tf.hasState() {
		if err := checkAddonAccount(s, browserAddon); err != nil {
			return nil, err
		}
		step("Reading the Browser application details from Terraform")
		app, err := browserOutputs(tf)
		if err != nil {
			// For example, after a destroy that removed the ingest key but
			// not the application. Applying the module puts back what's
			// missing and keeps the existing application.
			step("The nr_browser Terraform state is incomplete, applying it again to repair it")
			return createBrowserApp(s)
		}
		return app, nil
	}

	step("Creating the Browser application (Terraform)")
	return createBrowserApp(s)
}

func formatID(v any) string {
	switch val := v.(type) {
	case float64:
		return fmt.Sprintf("%.0f", val)
	case string:
		return val
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", val)
	}
}
