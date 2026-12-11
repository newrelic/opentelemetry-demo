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
	var on, off []addon
	for _, a := range []addon{browserAddon, resourcesAddon} {
		if s.flagBool(a.setting) {
			on = append(on, a)
		} else {
			off = append(off, a)
		}
	}
	for _, a := range off {
		if s.terraform(a.module, nil).hasState() {
			fmt.Printf("%s is off, but the %s created earlier are still in New Relic. Delete them with: %s\n",
				strings.ToUpper(a.label[:1])+a.label[1:], a.what, uninstallHint(s, a))
		}
	}
	e := &extras{}
	if len(on) == 0 {
		return e, nil
	}

	// A Browser application the user provides doesn't need Terraform, so
	// doesn't need the API key or account ID either.
	var own browserApp
	var needKey []addon
	for _, a := range on {
		if a.module == moduleBrowser {
			if own = envBrowserApp(); own != nil {
				continue
			}
		}
		needKey = append(needKey, a)
	}
	if len(needKey) > 0 {
		if !s.interactive && (s.get(apiKeySetting) == "" || s.get(accountIDSetting) == "") {
			labels := make([]string, len(needKey))
			for i, a := range needKey {
				labels[i] = a.label
			}
			return nil, fmt.Errorf("a User API key and account ID are needed for %s (on by default): pass --api-key and --account-id, or set NEW_RELIC_API_KEY and NEW_RELIC_ACCOUNT_ID.\n%s",
				strings.Join(labels, " and "), disableHint(needKey))
		}
		if _, err := accountScopedVars(s, ""); err != nil {
			return nil, err
		}
	}

	for _, a := range on {
		var err error
		switch a.module {
		case moduleBrowser:
			e.browser, err = ensureBrowserApp(s, own)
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
		return fmt.Errorf("%w; if the service entities don't exist in New Relic yet, re-run install in a few minutes", err)
	}
	return nil
}

// cleanup collects the failures of an uninstall, which keeps going after a
// step fails so that it removes as much as it can.
type cleanup struct {
	failures []string
}

func (c *cleanup) check(what string, err error) bool {
	if err == nil {
		return true
	}
	fmt.Printf("%sFailed to %s: %v. Continuing with the rest of the uninstall.%s\n", colorRed, what, err, colorReset)
	c.failures = append(c.failures, fmt.Sprintf("%s: %v", what, err))
	return false
}

func (c *cleanup) err() error {
	if len(c.failures) == 0 {
		return nil
	}
	steps := "1 step"
	if len(c.failures) > 1 {
		steps = fmt.Sprintf("%d steps", len(c.failures))
	}
	return fmt.Errorf("the uninstall finished, but %s failed:\n  - %s", steps, strings.Join(c.failures, "\n  - "))
}

// planRemovals decides, before uninstalling, which add-ons to delete with the
// deployment: those given --remove-*, or, in a terminal, those the user says
// yes to. It maps each of them to whether it can be removed: one that can't,
// for example because its state is in another account, is reported and kept.
func planRemovals(s *session, c *cleanup) map[string]bool {
	removals := map[string]bool{}
	for _, a := range []addon{resourcesAddon, browserAddon} {
		remove, _ := s.cmd.Flags().GetBool(a.remove)
		if s.interactive {
			remove = promptBool(fmt.Sprintf("Also delete the %s from New Relic?", a.what), remove)
		}
		if !remove {
			continue
		}
		tf := s.terraform(a.module, nil)
		if !tf.hasState() {
			removals[a.module] = true
			continue
		}
		removals[a.module] = false
		what := "remove the " + a.what
		if !c.check(what, s.confirmTerraform()) {
			continue
		}
		vars, err := accountScopedVars(s, "")
		if !c.check(what, err) {
			continue
		}
		if other := tf.otherAccount(vars["newrelic_account_id"]); other != "" {
			c.check(what, fmt.Errorf("their Terraform state is in account %s, not %s; re-run with --account-id %s to remove them",
				other, vars["newrelic_account_id"], other))
			continue
		}
		removals[a.module] = true
	}
	return removals
}

// afterUninstall deletes the add-ons chosen by planRemovals. Others are kept,
// because the Kubernetes and Docker deployments share them.
func afterUninstall(s *session, removals map[string]bool, c *cleanup) {
	for _, a := range []addon{resourcesAddon, browserAddon} {
		remove, requested := removals[a.module]
		hasState := s.terraform(a.module, nil).hasState()
		if remove && !hasState {
			fmt.Printf("No %s to delete: terraform/%s has no Terraform state.\n", a.what, a.module)
		} else if remove {
			step("Removing the %s", a.what)
			c.check("remove the "+a.what, destroyModule(s, a, ""))
		} else if !requested && hasState {
			fmt.Printf("The %s were left in New Relic. To delete them, run uninstall again and answer yes, or add --%s.\n", a.what, a.remove)
		}
	}
}
