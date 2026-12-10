package main

import (
	"errors"
	"fmt"
	"strings"
)

// addon is an optional New Relic addition to a deployment, managed with its
// own Terraform module. Add-ons live in the account, so the Kubernetes and
// Docker deployments share them.
type addon struct {
	module string
	// label names the feature, and what names the New Relic objects it creates.
	label   string
	what    string
	setting setting
	remove  string
}

var (
	browserAddon = addon{module: moduleBrowser, label: "Browser monitoring", what: "Browser application and its ingest key",
		setting: enableBrowserSetting, remove: "remove-browser"}
	resourcesAddon = addon{module: moduleResources, label: "alerts and SLOs", what: "alerts and SLOs",
		setting: withResourcesSetting, remove: "remove-resources"}
)

type extras struct {
	browser   browserApp
	resources bool
}

// disableHint tells users how to deploy without the given add-ons.
func disableHint(addons []addon) string {
	flags := make([]string, len(addons))
	for i, a := range addons {
		flags[i] = "--" + a.setting.Flag + "=false"
	}
	return "The demo can run without them: add " + strings.Join(flags, " ") + "."
}

func uninstallHint(s *session, a addon) string {
	target := s.cmd.Name()
	if target != "k8s" && target != "docker" {
		target = "k8s|docker"
	}
	return fmt.Sprintf("uninstall %s --%s", target, a.remove)
}

// checkAddonAccount fails when an add-on's Terraform state belongs to another
// account than the one this run deploys to, instead of reusing or changing
// resources in the wrong account.
func checkAddonAccount(s *session, a addon) error {
	accountID, err := s.require(accountIDSetting)
	if err != nil {
		return err
	}
	if other := s.terraform(a.module, nil).otherAccount(accountID); other != "" {
		return fmt.Errorf("the %s in terraform/%s were created in account %s, but this run uses account %s.\n"+
			"Remove them from account %s first (%s --account-id %s), or deploy without them with --%s=false",
			a.what, a.module, other, accountID, other, uninstallHint(s, a), other, a.setting.Flag)
	}
	return nil
}

// prepareExtras runs before deploying, so that a missing value or approval
// fails before anything changes. It creates or reads the Browser
// application, and checks that the alerts and SLOs can be created later.
func prepareExtras(s *session) (*extras, error) {
	var on []addon
	for _, a := range []addon{browserAddon, resourcesAddon} {
		if s.flagBool(a.setting) {
			on = append(on, a)
		} else if s.terraform(a.module, nil).hasState() {
			fmt.Printf("--%s is false, but the %s created earlier are still in New Relic. Delete them with: %s\n",
				a.setting.Flag, a.what, uninstallHint(s, a))
		}
	}
	e := &extras{}
	if len(on) == 0 {
		return e, nil
	}

	if !s.interactive && (s.get(apiKeySetting) == "" || s.get(accountIDSetting) == "") {
		labels := make([]string, len(on))
		for i, a := range on {
			labels[i] = a.label
		}
		return nil, fmt.Errorf("a User API key and account ID are needed for %s (on by default): pass --api-key and --account-id, or set NEW_RELIC_API_KEY and NEW_RELIC_ACCOUNT_ID.\n%s",
			strings.Join(labels, " and "), disableHint(on))
	}
	if _, err := accountScopedVars(s, ""); err != nil {
		return nil, err
	}

	for _, a := range on {
		var err error
		switch a.module {
		case moduleBrowser:
			e.browser, err = ensureBrowserApp(s)
		case moduleResources:
			e.resources = true
			if err = checkTools("terraform"); err == nil {
				if err = s.confirmTerraform(); err == nil {
					err = checkAddonAccount(s, a)
				}
			}
		}
		if errors.Is(err, errTerraformApproval) {
			return nil, fmt.Errorf("%w.\n%s", err, disableHint(on))
		}
		if err != nil {
			return nil, err
		}
	}
	return e, nil
}

// finish runs after deploying. The SLOs look up the demo's service entities,
// which only exist once the services report, so it waits for their data
// before creating the alerts and SLOs.
func (e *extras) finish(s *session) error {
	if !e.resources {
		return nil
	}
	step("Waiting for the demo's data before creating alerts and SLOs")
	if err := validateNewRelic(s); err != nil {
		return err
	}
	step("Creating alerts and SLOs (Terraform)")
	if err := installResources(s); err != nil {
		return fmt.Errorf("%w; if the service entities don't exist in New Relic yet, re-run with upgrade in a few minutes", err)
	}
	return nil
}

// checkRemovals runs before uninstalling, so that an add-on that can't be
// removed stops the uninstall before the deployment is gone.
func checkRemovals(s *session) error {
	for _, a := range []addon{resourcesAddon, browserAddon} {
		remove, _ := s.cmd.Flags().GetBool(a.remove)
		tf := s.terraform(a.module, nil)
		if !remove || !tf.hasState() {
			continue
		}
		if err := s.confirmTerraform(); err != nil {
			return err
		}
		vars, err := accountScopedVars(s, "")
		if err != nil {
			return err
		}
		if other := tf.otherAccount(vars["newrelic_account_id"]); other != "" {
			return fmt.Errorf("the Terraform state for the %s is in account %s, not %s; re-run with --account-id %s to remove them",
				a.what, other, vars["newrelic_account_id"], other)
		}
	}
	return nil
}

// afterUninstall removes the add-ons when asked to. They are kept by default
// because the Kubernetes and Docker deployments share them.
func afterUninstall(s *session) error {
	for _, a := range []addon{resourcesAddon, browserAddon} {
		if remove, _ := s.cmd.Flags().GetBool(a.remove); remove {
			step("Removing the %s", a.what)
			if err := destroyModule(s, a, ""); err != nil {
				return err
			}
		} else if s.terraform(a.module, nil).hasState() {
			fmt.Printf("The %s were left in New Relic. Remove them by adding --%s.\n", a.what, a.remove)
		}
	}
	return nil
}
