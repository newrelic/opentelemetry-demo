package main

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Repo points at the newrelic/ directory of a clone of the repository, the
// CLI's working directory. Every file the CLI reads or writes is resolved
// from here.
type Repo struct {
	Root string
}

const chartVersionsFile = "k8s/chart-versions.yaml"

// findRepo uses --working-dir, or the current directory when it's not set,
// as the newrelic/ directory of a clone.
func findRepo(workingDir string) (*Repo, error) {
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
