package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// browserPlaceholders are the tokens of k8s/helm/nr-browser.yaml.tmpl and the
// Browser application detail each one stands for.
var browserPlaceholders = [][2]string{
	{"{{ .LicenseKey }}", "NEW_RELIC_BROWSER_LICENSE_KEY"},
	{"{{ .AppID }}", "NEW_RELIC_BROWSER_APPLICATION_ID"},
	{"{{ .AccountID }}", "NEW_RELIC_BROWSER_ACCOUNT_ID"},
	{"{{ .TrustKey }}", "NEW_RELIC_BROWSER_TRUST_KEY"},
	{"{{ .AgentID }}", "NEW_RELIC_BROWSER_AGENT_ID"},
}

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
		if err := validateAccountID(id); err != nil {
			return nil, fmt.Errorf("invalid %s: %w", source, err)
		}
		if err := setTerraformDefault(vars, "newrelic_account_id", id, source, same); err != nil {
			return nil, err
		}
	}
	return vars, nil
}

// prepareBrowser returns the Browser application details for a deployment, or
// nil when Browser monitoring is off. They come from the user's own
// application in the NEW_RELIC_BROWSER_* environment variables, if all are
// set, or else from the nr_browser Terraform state, creating the application
// if there is none. They aren't saved, so they can't go stale.
//
// It runs before the deployment changes anything, so a failure here leaves
// the cluster or the containers as they were.
func prepareBrowser(s *session) (browserApp, error) {
	if !s.enabled(enableBrowserSetting) {
		return nil, nil
	}
	tf, err := s.terraform(moduleBrowser, nil)
	if err != nil {
		return nil, err
	}
	if app := envBrowserApp(); app != nil {
		step("Using the Browser application from the NEW_RELIC_BROWSER_* environment variables")
		s.run.AddSecret(app["NEW_RELIC_BROWSER_LICENSE_KEY"])
		if tf.hasState() {
			fmt.Println("The Browser application created earlier with Terraform isn't used, and stays in New Relic.")
		}
		return app, nil
	}
	if tf.hasState() {
		step("Reading the Browser application details from Terraform")
		if app, err := browserOutputs(tf); err == nil {
			return app, nil
		}
		// For example, after a destroy that removed the ingest key but not
		// the application. Applying the module puts back what's missing and
		// keeps the existing application.
		step("The nr_browser Terraform state is incomplete, applying it again to repair it")
	} else {
		step("Creating the Browser application with Terraform")
	}
	return createBrowserApp(s)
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
	vars, err := browserVars(s)
	if err != nil {
		return nil, err
	}
	tf, err := s.terraform(moduleBrowser, vars)
	if err != nil {
		return nil, err
	}
	if err := tf.init(); err != nil {
		return nil, err
	}
	if _, err := tf.apply(); err != nil {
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

// renderBrowserValues fills in the Helm values template of the Browser agent
// with the application's details. It writes them to a temporary file, as they
// are credentials, and returns its path and a function that removes it.
func renderBrowserValues(s *session, app browserApp) (string, func(), error) {
	template, err := os.ReadFile(s.repo.Path("k8s", "helm", "nr-browser.yaml.tmpl"))
	if err != nil {
		return "", nil, err
	}
	pairs := make([]string, 0, 2*len(browserPlaceholders))
	for _, p := range browserPlaceholders {
		pairs = append(pairs, p[0], app[p[1]])
	}
	values := strings.NewReplacer(pairs...).Replace(string(template))
	if i := strings.Index(values, "{{ ."); i >= 0 {
		return "", nil, fmt.Errorf("nr-browser.yaml.tmpl has an unknown placeholder: %.20s", values[i:])
	}
	f, err := os.CreateTemp("", "nr-browser-*.yaml")
	if err != nil {
		return "", nil, err
	}
	remove := func() { os.Remove(f.Name()) }
	if _, err := f.WriteString(values); err != nil {
		f.Close()
		remove()
		return "", nil, err
	}
	if err := f.Close(); err != nil {
		remove()
		return "", nil, err
	}
	return f.Name(), remove, nil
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
