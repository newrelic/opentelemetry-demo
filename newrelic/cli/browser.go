package main

import (
	"encoding/json"
	"fmt"
	"os"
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
	vars, err := accountScopedVars(s)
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
	app, err := browserOutputs(tf)
	if err != nil {
		return nil, err
	}
	for k, v := range app {
		s.remember(k, v)
	}
	return app, nil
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

// ensureBrowserApp returns the Browser application details for a deployment,
// preferring the nr_browser Terraform state, then values from the
// environment or saved config, and creating the application otherwise.
func ensureBrowserApp(s *session) (browserApp, error) {
	if tf := s.terraform(moduleBrowser, nil); tf.hasState() {
		step("Reading the Browser application details from Terraform")
		app, err := browserOutputs(tf)
		if err == nil {
			for k, v := range app {
				s.remember(k, v)
			}
		}
		return app, err
	}

	app := browserApp{}
	for _, k := range browserKeys {
		if v := os.Getenv(k); v != "" {
			app[k] = v
		} else {
			app[k] = s.saved[k]
		}
	}
	if app.complete() {
		step("Using the Browser application details from the environment or saved config")
		s.run.AddSecret(app["NEW_RELIC_BROWSER_LICENSE_KEY"])
		return app, nil
	}

	step("Creating the Browser application (Terraform)")
	return createBrowserApp(s)
}

func uninstallBrowser(s *session) error {
	return destroyModule(s, moduleBrowser, "Browser application", func() { s.forget(browserKeys...) })
}

// afterUninstall removes the Browser application when --remove-browser is
// set. It is kept by default because the Kubernetes and Docker deployments
// can share it.
func afterUninstall(s *session) error {
	if remove, _ := s.cmd.Flags().GetBool("remove-browser"); remove {
		step("Removing the Browser application")
		return uninstallBrowser(s)
	}
	if s.terraform(moduleBrowser, nil).hasState() {
		fmt.Println("The Browser application was left in New Relic. Remove it by adding --remove-browser.")
	}
	return nil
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
