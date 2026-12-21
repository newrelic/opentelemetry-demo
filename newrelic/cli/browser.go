package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const moduleBrowser = "nr_browser"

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

// browserVars returns the variables the CLI sets for the module, which are
// only those it also uses elsewhere: the region, User API key and account ID,
// when they are set. Every other variable is left to Terraform.
//
// They are defaults, as Terraform gives TF_VAR_ environment variables the
// lowest precedence: one that is already set is left alone. When the CLI has
// a different value, from a flag, an environment variable or the saved
// configuration, it fails as the two answers disagree.
func browserVars(s *session) (map[string]string, error) {
	vars := map[string]string{}
	same := func(a, b string) bool { return a == b }
	region, source := s.lookup(regionSetting)
	if region != "" {
		var err error
		if region, err = s.region(); err != nil {
			return nil, err
		}
		if err := setTerraformDefault(vars, "newrelic_region", region, source, strings.EqualFold); err != nil {
			return nil, err
		}
	}
	if key, source := s.lookup(apiKeySetting); key != "" {
		if err := validateUserAPIKey(key); err != nil {
			return nil, fmt.Errorf("invalid %s: %w", source, err)
		}
		if err := setTerraformDefault(vars, "newrelic_api_key", key, source, same); err != nil {
			return nil, err
		}
	}
	if id, source := s.lookup(accountIDSetting); id != "" {
		if err := validateNumber(id); err != nil {
			return nil, fmt.Errorf("invalid %s: %w", source, err)
		}
		if err := setTerraformDefault(vars, "newrelic_account_id", id, source, same); err != nil {
			return nil, err
		}
	}
	return vars, nil
}

// prepareBrowser returns the Browser application details for a deployment, or
// nil when Browser monitoring is off. Each detail comes from a flag, the
// environment or the saved configuration, or is asked for in a terminal. They
// are created by install browser, or are those of an application the user
// already has.
//
// It runs before the deployment changes anything, so a failure here leaves
// the cluster or the containers as they were.
func prepareBrowser(s *session) (browserApp, error) {
	if !s.enabled(enableBrowserSetting) {
		return nil, nil
	}
	if s.interactive {
		for _, st := range browserSettings {
			if s.get(st) == "" {
				fmt.Println("Some details of the Browser application are not set. Enter them, or run install browser in another terminal to create an application and save them.")
				break
			}
		}
	}
	app := browserApp{}
	for _, st := range browserSettings {
		val, err := s.require(st)
		if err != nil {
			return nil, err
		}
		app[st.Env] = val
	}
	s.run.AddSecret(app[browserSettings[0].Env])
	return app, nil
}

func installBrowser(s *session) error {
	if err := checkTools("terraform", "curl", "jq"); err != nil {
		return err
	}
	if err := s.confirmTerraform(); err != nil {
		return err
	}
	vars, err := browserVars(s)
	if err != nil {
		return err
	}
	tf, err := s.terraform(moduleBrowser, vars)
	if err != nil {
		return err
	}
	if err := tf.init(); err != nil {
		return err
	}
	step("Creating the Browser application")
	if _, err := tf.apply(); err != nil {
		return err
	}
	app, err := browserOutputs(tf)
	if err != nil {
		return err
	}
	for _, st := range browserSettings {
		if os.Getenv(st.Env) != "" {
			fmt.Printf("%sWarning: %s is set in your environment and takes precedence over the new Browser application's value saved by the CLI. Unset it to deploy with the new application.%s\n", colorRed, st.Env, colorReset)
		}
		s.remember(st.Env, app[st.Env])
	}
	step("Browser application %s created. Its details are saved in %s for the next commands. Install with --enable-browser to use it.", app["NEW_RELIC_BROWSER_APPLICATION_ID"], s.savedConfigPath())
	return nil
}

func uninstallBrowser(s *session) error {
	if err := checkTools("terraform", "curl", "jq"); err != nil {
		return err
	}
	vars, err := browserVars(s)
	if err != nil {
		return err
	}
	tf, err := s.terraform(moduleBrowser, vars)
	if err != nil {
		return err
	}
	if !tf.hasState() {
		fmt.Println("No Terraform state found for the Browser application, nothing to uninstall.")
		return nil
	}
	if err := s.confirmTerraform(); err != nil {
		return err
	}
	if err := tf.init(); err != nil {
		return err
	}
	app, outputsErr := browserOutputs(tf)
	if err := tf.destroy(); err != nil {
		return err
	}
	if outputsErr != nil {
		fmt.Printf("%sWarning: couldn't read the Browser application's details (%v), so the values saved in %s were not removed. Remove them if they belong to the application.%s\n",
			colorRed, outputsErr, savedConfigFile, colorReset)
		return nil
	}
	// Remove the values saved for the application we just deleted, but not
	// those of another one.
	if s.saved[browserSettings[0].Env] == app[browserSettings[0].Env] {
		s.forget(browserKeys...)
	}
	return nil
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
