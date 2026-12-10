package main

import "fmt"

// extras are the optional New Relic additions to a deployment: Browser
// monitoring and the alerts and SLOs in the nr_resources module. Both live in
// the account, so the Kubernetes and Docker deployments share them.
type extras struct {
	browser   browserApp
	resources bool
}

// prepareExtras runs before deploying. It creates or reads the Browser
// application, and checks up front that the alerts and SLOs can be created
// later, so a missing value fails before anything is deployed.
func prepareExtras(s *session) (*extras, error) {
	e := &extras{}
	if s.flagBool(enableBrowserSetting) {
		app, err := ensureBrowserApp(s)
		if err != nil {
			return nil, err
		}
		e.browser = app
	}
	if e.resources = s.flagBool(withResourcesSetting); e.resources {
		if err := checkTools("terraform"); err != nil {
			return nil, err
		}
		if err := s.confirmTerraform(); err != nil {
			return nil, err
		}
		if _, err := accountScopedVars(s); err != nil {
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

// afterUninstall removes the alerts and SLOs and the Browser application
// when asked to. They are kept by default because the Kubernetes and Docker
// deployments share them.
func afterUninstall(s *session) error {
	if remove, _ := s.cmd.Flags().GetBool("remove-resources"); remove {
		step("Removing the alerts and SLOs")
		if err := uninstallResources(s); err != nil {
			return err
		}
		s.forget(withResourcesSetting.Env)
	} else if s.terraform(moduleResources, nil).hasState() {
		fmt.Println("The alerts and SLOs were left in New Relic. Remove them by adding --remove-resources.")
	}
	if remove, _ := s.cmd.Flags().GetBool("remove-browser"); remove {
		step("Removing the Browser application")
		if err := uninstallBrowser(s); err != nil {
			return err
		}
		s.forget(enableBrowserSetting.Env)
	} else if s.terraform(moduleBrowser, nil).hasState() {
		fmt.Println("The Browser application was left in New Relic. Remove it by adding --remove-browser.")
	}
	return nil
}
