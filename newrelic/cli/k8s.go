package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	k8sNamespace      = "opentelemetry-demo"
	licenseSecretName = "newrelic-license-key"
	otelDemoRelease   = "otel-demo"
	nrK8sRelease      = "nr-k8s-otel-collector"
)

var helmRepos = [][2]string{
	{"newrelic", "https://helm-charts.newrelic.com"},
	{"open-telemetry", "https://open-telemetry.github.io/opentelemetry-helm-charts"},
}

// openShift resolves --openshift, then IS_OPENSHIFT_CLUSTER, and otherwise
// detects OpenShift from the cluster's API groups.
func openShift(s *session) bool {
	if f := s.cmd.Flags().Lookup("openshift"); f != nil && f.Changed {
		return parseBool(f.Value.String())
	}
	if v := os.Getenv("IS_OPENSHIFT_CLUSTER"); v != "" {
		return parseBool(v)
	}
	out, ok := s.run.Probe("kubectl", []string{"api-versions"}, nil)
	detected := ok && strings.Contains(out, "security.openshift.io")
	if detected {
		fmt.Println("OpenShift detected.")
	}
	return detected
}

// checkCluster fails early when kubectl can't reach a cluster, before the
// CLI changes anything in New Relic or reports a release as missing.
func checkCluster(s *session) error {
	if err := checkTools("kubectl", "helm"); err != nil {
		return err
	}
	if s.run.DryRun {
		return nil
	}
	context, ok := s.run.Probe("kubectl", []string{"config", "current-context"}, nil)
	if !ok || context == "" {
		return fmt.Errorf("kubectl has no current context: start a cluster or pick one with kubectl config use-context, then re-run")
	}
	if _, ok := s.run.Probe("kubectl", []string{"version", "--request-timeout=10s"}, nil); !ok {
		return fmt.Errorf("can't reach the Kubernetes cluster of kubectl context %q: check it's running, or pick another with kubectl config use-context", context)
	}
	return nil
}

func installK8s(s *session) error {
	if err := checkCluster(s); err != nil {
		return err
	}
	licenseKey, err := s.require(licenseKeySetting)
	if err != nil {
		return err
	}
	region, err := s.region()
	if err != nil {
		return err
	}
	versions, err := s.repo.ChartVersions()
	if err != nil {
		return err
	}
	ex, err := prepareExtras(s)
	if err != nil {
		return err
	}
	app := ex.browser
	isOpenShift := openShift(s)

	step("Adding Helm repositories")
	for _, r := range helmRepos {
		if err := s.run.Run("helm", []string{"repo", "add", r[0], r[1], "--force-update"}, nil); err != nil {
			return err
		}
	}
	if err := s.run.Run("helm", []string{"repo", "update", helmRepos[0][0], helmRepos[1][0]}, nil); err != nil {
		return err
	}

	step("Creating the %s namespace and license key secret", k8sNamespace)
	if _, exists := s.run.Probe("kubectl", []string{"get", "namespace", k8sNamespace}, nil); !exists {
		if err := s.run.Run("kubectl", []string{"create", "namespace", k8sNamespace}, nil); err != nil {
			return err
		}
	}
	secret, err := s.run.Output("kubectl", []string{"create", "secret", "generic", licenseSecretName,
		"--from-literal=license-key=" + licenseKey, "-n", k8sNamespace, "--dry-run=client", "-o", "yaml"}, nil, "")
	if err != nil {
		return err
	}
	if err := s.run.RunInput("kubectl", []string{"apply", "-f", "-"}, nil, []byte(secret)); err != nil {
		return err
	}

	step("Installing the New Relic Kubernetes OpenTelemetry collector")
	nrArgs := []string{"upgrade", "--install", nrK8sRelease, "newrelic/nr-k8s-otel-collector",
		"--version", versions.NrK8s, "-n", k8sNamespace,
		"-f", s.repo.Path("k8s", "helm", "nr-k8s-otel-collector.yaml"),
		"--set", "global.region=" + strings.ToLower(region)}
	if isOpenShift {
		nrArgs = append(nrArgs, "--set", "provider=OPEN_SHIFT")
	}
	if err := s.run.Run("helm", nrArgs, nil); err != nil {
		return err
	}

	step("Installing the OpenTelemetry Demo")
	demoArgs := []string{"upgrade", "--install", otelDemoRelease, "open-telemetry/opentelemetry-demo",
		"--version", versions.OtelDemo, "-n", k8sNamespace,
		"-f", s.repo.Path("k8s", "helm", "opentelemetry-demo.yaml")}
	if app != nil {
		demoArgs = append(demoArgs, "-f", s.repo.Path("k8s", "helm", "nr-browser.yaml"))
		for i, k := range browserKeys {
			demoArgs = append(demoArgs,
				"--set-string", fmt.Sprintf("components.frontend.envOverrides[%d].name=%s", i, k),
				"--set-string", fmt.Sprintf("components.frontend.envOverrides[%d].value=%s", i, app[k]))
		}
	}
	if isOpenShift {
		demoArgs = append(demoArgs, "--set", "serviceAccount.create=false", "--set", "serviceAccount.name="+k8sNamespace)
	}
	if err := s.run.Run("helm", demoArgs, nil); err != nil {
		return err
	}

	if err := ex.finish(s); err != nil {
		return err
	}
	step("Done. It can take 2-5 minutes for workloads to start running with data arriving in New Relic.")
	fmt.Printf("Open the store with: kubectl -n %s port-forward svc/frontend-proxy 8080:8080\n", k8sNamespace)
	return nil
}

func uninstallK8s(s *session) error {
	c := &cleanup{}
	clusterErr := checkCluster(s)
	removals := planRemovals(s, c)
	if c.check("remove the demo from Kubernetes", clusterErr) {
		for _, release := range []string{otelDemoRelease, nrK8sRelease} {
			if _, exists := s.run.Probe("helm", []string{"status", release, "-n", k8sNamespace}, nil); !exists {
				fmt.Printf("Helm release %s not found, skipping.\n", release)
				continue
			}
			c.check("uninstall the Helm release "+release, s.run.Run("helm", []string{"uninstall", release, "-n", k8sNamespace}, nil))
		}
		if _, exists := s.run.Probe("kubectl", []string{"get", "namespace", k8sNamespace}, nil); exists {
			c.check("delete the "+k8sNamespace+" namespace", s.run.Run("kubectl", []string{"delete", "namespace", k8sNamespace}, nil))
		}
	}
	afterUninstall(s, removals, c)
	return c.err()
}

func waitK8s(s *session) error {
	if err := checkCluster(s); err != nil {
		return err
	}
	step("Waiting up to 5 minutes for all pods to be running")
	return s.run.Run("kubectl", []string{"wait", "--for=jsonpath={.status.phase}=Running", "pod", "--all",
		"-n", k8sNamespace, "--timeout=300s"}, nil)
}
