package main

import (
	"fmt"
	"strings"
)

const moduleResources = "nr_resources"

func installResources(s *session) error {
	if err := checkTools("terraform"); err != nil {
		return err
	}
	if err := s.confirmTerraform(); err != nil {
		return err
	}
	vars, err := terraformVars(s)
	if err != nil {
		return err
	}
	tf, err := s.terraform(moduleResources, vars)
	if err != nil {
		return err
	}
	if err := tf.init(); err != nil {
		return err
	}
	step("Creating the alerts and SLOs")
	printed, err := tf.apply()
	if err != nil {
		if missingEntities(printed) {
			return fmt.Errorf("%w\nThe SLOs look up the demo's services in New Relic, so the demo has to be reporting data first: run validate, and then install resources again", err)
		}
		return err
	}
	step("Alerts and SLOs created.")
	return nil
}

func uninstallResources(s *session) error {
	if err := checkTools("terraform"); err != nil {
		return err
	}
	vars, err := terraformVars(s)
	if err != nil {
		return err
	}
	tf, err := s.terraform(moduleResources, vars)
	if err != nil {
		return err
	}
	if !tf.hasState() {
		fmt.Println("No Terraform state found for the alerts and SLOs, nothing to uninstall.")
		return nil
	}
	if err := s.confirmTerraform(); err != nil {
		return err
	}
	if err := tf.init(); err != nil {
		return err
	}
	return tf.destroy()
}

func missingEntities(printed string) bool {
	return strings.Contains(strings.ToLower(printed), "entit")
}
