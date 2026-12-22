package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Repo points at the newrelic/ directory of a clone of the repository, the
// CLI's working directory. Every file the CLI reads or writes is resolved
// from here.
type Repo struct {
	Root string
}

const chartVersionsFile = "k8s/chart-versions.yaml"

const skipVersionCheckEnv = "NR_OTEL_DEMO_SKIP_VERSION_CHECK"

// checkoutHead returns the commit and, when HEAD is on a tag, the tag of the
// clone that contains the newrelic/ directory. found is false when the
// directory is not a git checkout. It returns an error when the directory is
// a git checkout but its commit can't be read.
func checkoutHead(dir string) (sha, tag string, found bool, err error) {
	top := filepath.Dir(dir)
	if _, err := os.Stat(filepath.Join(top, ".git")); err != nil {
		return "", "", false, nil
	}
	out, err := exec.Command("git", "-C", top, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", "", true, fmt.Errorf("reading the commit of %s with git: %w", top, err)
	}
	sha = strings.TrimSpace(string(out))
	if out, err := exec.Command("git", "-C", top, "describe", "--tags", "--exact-match", "HEAD").Output(); err == nil {
		tag = strings.TrimSpace(string(out))
	}
	return sha, tag, true, nil
}

// verifyCheckout fails when the clone is not at the commit this binary was
// built from. Dev builds, which embed no commit, and checkouts without git
// metadata are not checked.
func verifyCheckout(dir string) error {
	if commit == "" {
		return nil
	}
	sha, tag, found, err := checkoutHead(dir)
	if err != nil {
		return fmt.Errorf("can't match the checkout at %s to nr-otel-demo %s: %w; pass --skip-version-check (or set %s=1) to run anyway", dir, versionString(), err, skipVersionCheckEnv)
	}
	if !found {
		fmt.Fprintf(os.Stderr, "Warning: %s has no git metadata, so the checkout can't be matched to nr-otel-demo %s\n", dir, versionString())
		return nil
	}
	if sha == commit {
		return nil
	}
	at := sha
	if tag != "" {
		at = fmt.Sprintf("%s (tag %s)", sha, tag)
	}
	return fmt.Errorf("nr-otel-demo %s doesn't match the checkout at %s, which is at commit %s; check out the release tag nr-otel-demo/%s, or pass --skip-version-check (or set %s=1) to run anyway", versionString(), dir, at, version, skipVersionCheckEnv)
}

// findRepo uses --working-dir, or the current directory when it's not set,
// as the newrelic/ directory of a clone.
func findRepo(workingDir string, skipVersionCheck bool) (*Repo, error) {
	dir := workingDir
	if dir == "" {
		var err error
		if dir, err = os.Getwd(); err != nil {
			return nil, err
		}
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(abs, chartVersionsFile)); err != nil {
		return nil, fmt.Errorf("%s is not the newrelic/ directory of a clone of the New Relic OpenTelemetry Demo repository; run the CLI from that directory or pass --working-dir <clone>/newrelic", abs)
	}
	if !skipVersionCheck {
		if err := verifyCheckout(abs); err != nil {
			return nil, err
		}
	}
	return &Repo{Root: abs}, nil
}

// Path joins elements onto the newrelic/ directory.
func (r *Repo) Path(elem ...string) string {
	return filepath.Join(append([]string{r.Root}, elem...)...)
}

// TopLevel joins elements onto the repository root (the parent of newrelic/).
func (r *Repo) TopLevel(elem ...string) string {
	return filepath.Join(append([]string{filepath.Dir(r.Root)}, elem...)...)
}

type ChartVersions struct {
	OtelDemo string `yaml:"otelDemoChartVersion"`
	NrK8s    string `yaml:"nrK8sChartVersion"`
}

func (r *Repo) ChartVersions() (ChartVersions, error) {
	var v ChartVersions
	data, err := os.ReadFile(r.Path(chartVersionsFile))
	if err != nil {
		return v, err
	}
	if err := yaml.Unmarshal(data, &v); err != nil {
		return v, fmt.Errorf("parsing %s: %w", chartVersionsFile, err)
	}
	if v.OtelDemo == "" || v.NrK8s == "" {
		return v, fmt.Errorf("%s must set otelDemoChartVersion and nrK8sChartVersion", chartVersionsFile)
	}
	return v, nil
}
