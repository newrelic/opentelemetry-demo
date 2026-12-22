package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type target struct {
	name  string
	short string
	run   func(*session) error
	flags []setting
	// extra adds flags that aren't settings.
	extra func(*cobra.Command)
}

type action struct {
	name    string
	short   string
	targets []target
}

var (
	validateFlags = []setting{apiKeySetting, accountIDSetting}
	deployFlags   = append([]setting{licenseKeySetting, browserEnabledSetting}, browserSettings...)
	k8sFlags      = append([]setting{openShiftSetting}, deployFlags...)
)

func terraformFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("tf-auto-approve", false, "apply Terraform changes without asking for approval; required without a terminal")
	cmd.Flags().StringArray("var-file", nil, "Terraform variables file, applied after terraform.tfvars and *.auto.tfvars; repeat the flag for several")
}

var actions = []action{
	{name: "install", short: "Install or update the demo, or create a New Relic sub-account, Browser application or alerts and SLOs for it", targets: []target{
		{name: "k8s", short: "Deploy the demo to Kubernetes with Helm, or update an existing deployment", run: installK8s, flags: k8sFlags},
		{name: "docker", short: "Deploy the demo with Docker Compose, or update an existing deployment", run: installDocker, flags: deployFlags},
		{name: "account", short: "Create a New Relic sub-account and license key with Terraform, or update an existing one", run: installAccount, extra: terraformFlags},
		{name: "browser", short: "Create a New Relic Browser application with Terraform, or update an existing one", run: installBrowser, extra: terraformFlags},
		{name: "resources", short: "Create New Relic alerts and SLOs for the demo with Terraform, or update them", run: installResources, extra: terraformFlags},
	}},
	{name: "validate", short: "Check that the demo is running and reporting to New Relic", targets: []target{
		{name: "k8s", short: "Wait for the Kubernetes pods, then check New Relic", run: validateDeployment(waitK8s), flags: validateFlags},
		{name: "docker", short: "Wait for the Docker containers, then check New Relic", run: validateDeployment(waitDocker), flags: validateFlags},
		{name: "newrelic", short: "Only check that the demo's telemetry is in New Relic", run: validateNewRelic, flags: validateFlags},
	}},
	{name: "uninstall", short: "Remove the demo, or delete its New Relic sub-account, Browser application or alerts and SLOs", targets: []target{
		{name: "k8s", short: "Remove the demo from Kubernetes", run: uninstallK8s},
		{name: "docker", short: "Stop and remove the Docker Compose deployment and its volumes", run: uninstallDocker},
		{name: "account", short: "Delete the sub-account created with install account", run: uninstallAccount, extra: terraformFlags},
		{name: "browser", short: "Delete the Browser application created with install browser", run: uninstallBrowser, extra: terraformFlags},
		{name: "resources", short: "Delete the alerts and SLOs created with install resources", run: uninstallResources, extra: terraformFlags},
	}},
}

func execute(cmd *cobra.Command, run func(*session) error) error {
	s, err := newSession(cmd)
	if err != nil {
		return err
	}
	// Save even after a failure, so values entered at a prompt aren't lost.
	err = run(s)
	saveConfig(s)
	return err
}

// saveConfig only warns on failure, as the command itself has already run.
func saveConfig(s *session) {
	if err := s.save(); err != nil {
		fmt.Fprintf(os.Stderr, "%sWarning: couldn't save the configuration to %s: %v%s\n", colorRed, s.savedConfigPath(), err, colorReset)
	}
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "nr-otel-demo",
		Short:         "Deploy the OpenTelemetry Demo with New Relic",
		Long:          "Deploy the OpenTelemetry Demo to Kubernetes or Docker with New Relic.\nIt can also create a New Relic sub-account, a Browser application, and alerts and SLOs for the demo, and validate that it reports data.\nRun without arguments in a terminal for an interactive menu.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       versionString(),
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !isInteractive() {
				return cmd.Help()
			}
			return wizard(cmd)
		},
	}
	pf := root.PersistentFlags()
	pf.String("working-dir", "", "the newrelic/ directory of a clone of the repository (default: the current directory)")
	pf.Bool("skip-version-check", false, fmt.Sprintf("run even when the clone is not at the commit this binary was built from [$%s]", skipVersionCheckEnv))
	pf.Bool("dry-run", false, "print the commands that would run without running them")
	pf.Bool("verbose", false, "show the full output of helm, kubectl, docker and terraform")
	pf.String(regionSetting.Flag, "", fmt.Sprintf("%s [$%s]", regionSetting.Usage, regionSetting.Env))

	for _, a := range actions {
		ac := &cobra.Command{Use: a.name, Short: a.short, Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() }}
		for _, t := range a.targets {
			run := t.run
			tc := &cobra.Command{
				Use:   t.name,
				Short: t.short,
				Args:  cobra.NoArgs,
				RunE:  func(cmd *cobra.Command, _ []string) error { return execute(cmd, run) },
			}
			addFlags(tc, t.flags...)
			if t.extra != nil {
				t.extra(tc)
			}
			ac.AddCommand(tc)
		}
		root.AddCommand(ac)
	}
	return root
}

// wizard is the interactive menu shown when the CLI runs without arguments.
func wizard(root *cobra.Command) error {
	fmt.Println(colorCyan + "=======================================================" + colorReset)
	fmt.Println(colorBold + "New Relic OpenTelemetry Demo - CLI" + colorReset)
	names := make([]string, len(actions))
	for i, a := range actions {
		names[i] = a.short
	}
	for {
		s, err := newSession(root)
		if err != nil {
			return err
		}
		region := s.get(regionSetting)
		if region == "" {
			region = "US"
		}
		fmt.Printf("\nWorking directory: %s\nRegion: %s  License key: %s\n",
			s.repo.Root, region, maskValue(s.get(licenseKeySetting)))

		ai, ok := promptChoice("Choose an action:", names)
		if !ok {
			return nil
		}
		a := actions[ai]
		targets := make([]string, len(a.targets))
		for i, t := range a.targets {
			targets[i] = fmt.Sprintf("%-10s %s", t.name, t.short)
		}
		ti, ok := promptChoice(fmt.Sprintf("%s: choose a target:", a.name), targets)
		if !ok {
			continue
		}
		t := a.targets[ti]
		step("Running: %s %s", a.name, t.name)
		err = t.run(s)
		saveConfig(s)
		if errors.Is(err, errInterrupted) {
			return err
		}
		if err != nil {
			fmt.Printf("%sError: %v%s\n", colorRed, err, colorReset)
		}
	}
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		if errors.Is(err, errInterrupted) {
			os.Exit(130)
		}
		fmt.Fprintf(os.Stderr, "%sError: %v%s\n", colorRed, err, colorReset)
		os.Exit(1)
	}
}
