package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestFindRepo(t *testing.T) {
	dir := t.TempDir()
	if _, err := findRepo(dir, false); err == nil || !strings.Contains(err.Error(), "is not the newrelic/ directory") {
		t.Errorf("findRepo() without chart versions error = %v", err)
	}
	writeChartVersions(t, dir, "otelDemoChartVersion: 1.0.0\nnrK8sChartVersion: 2.0.0\n")
	repo, err := findRepo(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	if repo.Root != dir {
		t.Errorf("repo root = %q, want %q", repo.Root, dir)
	}
}

// gitCheckout makes <top>/newrelic inside a git repo with one commit and
// returns the newrelic/ directory and the commit.
func gitCheckout(t *testing.T) (dir, sha string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	top := t.TempDir()
	dir = filepath.Join(top, "newrelic")
	writeChartVersions(t, dir, "otelDemoChartVersion: 1.0.0\nnrK8sChartVersion: 2.0.0\n")
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "init"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", top}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	out, err := exec.Command("git", "-C", top, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	return dir, strings.TrimSpace(string(out))
}

func setBuild(t *testing.T, v, c string) {
	t.Helper()
	oldVersion, oldCommit := version, commit
	version, commit = v, c
	t.Cleanup(func() { version, commit = oldVersion, oldCommit })
}

func TestFindRepoVersionCheck(t *testing.T) {
	dir, sha := gitCheckout(t)

	setBuild(t, "v0.1.0", sha)
	if _, err := findRepo(dir, false); err != nil {
		t.Errorf("matching checkout: %v", err)
	}

	setBuild(t, "v0.1.0", "0000000000000000000000000000000000000000")
	_, err := findRepo(dir, false)
	if err == nil {
		t.Fatal("mismatched checkout succeeded")
	}
	for _, want := range []string{"v0.1.0", "0000000000000000000000000000000000000000", sha, "--skip-version-check"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q missing %q", err, want)
		}
	}

	if _, err := findRepo(dir, true); err != nil {
		t.Errorf("skip flag: %v", err)
	}

	noGit := t.TempDir()
	writeChartVersions(t, noGit, "otelDemoChartVersion: 1.0.0\nnrK8sChartVersion: 2.0.0\n")
	if _, err := findRepo(noGit, false); err != nil {
		t.Errorf("checkout without .git: %v", err)
	}

	setBuild(t, "dev", "")
	if _, err := findRepo(dir, false); err != nil {
		t.Errorf("dev build: %v", err)
	}
}

func TestFindRepoVersionCheckGitFails(t *testing.T) {
	dir, sha := gitCheckout(t)
	setBuild(t, "v0.1.0", sha)
	t.Setenv("PATH", t.TempDir())

	_, err := findRepo(dir, false)
	if err == nil {
		t.Fatal("findRepo() succeeded when git can't read the checkout")
	}
	if !strings.Contains(err.Error(), "--skip-version-check") {
		t.Errorf("error %q missing --skip-version-check", err)
	}
	if _, err := findRepo(dir, true); err != nil {
		t.Errorf("skip flag: %v", err)
	}
}

func TestNewSessionSkipVersionCheckEnv(t *testing.T) {
	clearNREnv(t)
	dir, _ := gitCheckout(t)
	setBuild(t, "v0.1.0", "0000000000000000000000000000000000000000")
	cmd := &cobra.Command{Use: "test"}
	cmd.Flags().String("working-dir", "", "")
	if err := cmd.Flags().Set("working-dir", dir); err != nil {
		t.Fatal(err)
	}
	if _, err := newSession(cmd); err == nil {
		t.Fatal("newSession() succeeded on a mismatched checkout")
	}
	t.Setenv(skipVersionCheckEnv, "1")
	if _, err := newSession(cmd); err != nil {
		t.Errorf("newSession() with %s=1: %v", skipVersionCheckEnv, err)
	}
}

func TestRepoPaths(t *testing.T) {
	r := &Repo{Root: filepath.Join("clone", "newrelic")}
	if got, want := r.Path("docker", "docker-compose.yml"), filepath.Join("clone", "newrelic", "docker", "docker-compose.yml"); got != want {
		t.Errorf("Path() = %q, want %q", got, want)
	}
	if got, want := r.TopLevel(".env"), filepath.Join("clone", ".env"); got != want {
		t.Errorf("TopLevel() = %q, want %q", got, want)
	}
}

func TestChartVersions(t *testing.T) {
	cases := []struct {
		name    string
		content string
		write   bool
		want    ChartVersions
		wantErr string
	}{
		{"valid", "otelDemoChartVersion: 1.0.0\nnrK8sChartVersion: 2.0.0\n", true, ChartVersions{OtelDemo: "1.0.0", NrK8s: "2.0.0"}, ""},
		{"missing nr-k8s version", "otelDemoChartVersion: 1.0.0\n", true, ChartVersions{}, "must set otelDemoChartVersion and nrK8sChartVersion"},
		{"invalid yaml", "otelDemoChartVersion: [\n", true, ChartVersions{}, "parsing"},
		{"missing file", "", false, ChartVersions{}, "no such file"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.write {
				writeChartVersions(t, dir, tc.content)
			}
			got, err := (&Repo{Root: dir}).ChartVersions()
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("ChartVersions() error = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("ChartVersions() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
